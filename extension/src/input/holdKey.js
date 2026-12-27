import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Meta from 'gi://Meta';
import Shell from 'gi://Shell';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

const Phase = Object.freeze({IDLE: 0, PRESSED: 1, HOLDING: 2});

// When a hold starts if the keyboard does not repeat keys.
const WITHOUT_REPEAT_MS = 600;

// When to get ready for a hold. Taps are shorter than this.
const PREPARE_MS = 250;

// How far apart two sources can put the time of the same key, in ms.
const TOLERANCE_MS = 30;

// GNOME matches a key together with its modifiers. These are watched during a
// hold, so that letting go is noticed with a modifier down as well.
const MODIFIED = ['<Shift>space', '<Control>space', '<Control><Shift>space'];

/**
 * Tells holding the space bar apart from tapping it, without getting in the way
 * of typing.
 *
 * GNOME asks a filter about every press of a grabbed key before acting on it,
 * and a press the filter turns down goes to the app as if there were no grab.
 * So every space reaches the app at once and in order, and is seen here too.
 * Holding the key types a few spaces, as always. When there are enough of them
 * they are erased, and the hold starts.
 *
 *   tap:   press ─► app   release ─► app
 *   hold:  press ─► app   onPrepare   repeats ─► app   erase, onHold   release: onRelease
 *   short: press ─► app   onPrepare   release ─► app, onGiveUp
 */
export class HoldKey {
    /**
     * @param {object} options - what to do, and when
     * @param {number} options.spaces - how many spaces a hold types before it starts
     * @param {SpaceEraser} options.eraser - erases them
     * @param {Function} options.onPrepare - called when this may become a hold
     * @param {Function} options.onGiveUp - called when it did not
     * @param {Function} options.onHold - called when a hold starts
     * @param {Function} options.onRelease - called when a hold ends
     */
    constructor({spaces, eraser, onPrepare, onGiveUp, onHold, onRelease}) {
        this._spaces = spaces;
        this._eraser = eraser;
        this._onPrepare = onPrepare;
        this._onGiveUp = onGiveUp;
        this._onHold = onHold;
        this._onRelease = onRelease;
        this._phase = Phase.IDLE;
        this._typed = 0;
        this._isPrepared = false;
        this._prepareTimer = 0;
        this._holdTimer = 0;
        this._grabs = new Map();
        this._keyboardSettings = new Gio.Settings({
            schema_id: 'org.gnome.desktop.peripherals.keyboard',
        });
    }

    /** Starts watching the space bar. */
    enable() {
        this._grab('space');
        this._filterId = global.window_manager.connect('filter-keybinding',
            (_wm, binding) => this._filter(binding));
    }

    /** Stops watching; a hold in progress ends. */
    disable() {
        if (this._filterId)
            global.window_manager.disconnect(this._filterId);
        this._filterId = 0;
        this._giveUp();
        if (this._phase === Phase.HOLDING)
            this._endHold();
        this._phase = Phase.IDLE;
        this._eraser.stop();
        [...this._grabs.keys()].forEach(name => this._ungrab(name));
    }

    /**
     * @param {string} accelerator - the key combination to be asked about
     * @returns {string|null} the name of its binding, or null if it is taken
     */
    _grab(accelerator) {
        const action = global.display.grab_accelerator(accelerator, Meta.KeyBindingFlags.NONE);
        if (action === Meta.KeyBindingAction.NONE) {
            console.warn(`yap-man: ${accelerator} is already used by something else`);
            return null;
        }
        const name = Meta.external_binding_name_for_action(action);
        Main.wm.allowKeybinding(name, Shell.ActionMode.NORMAL);
        this._grabs.set(name, action);
        return name;
    }

    /**
     * @param {string|null} name - a binding returned by _grab
     */
    _ungrab(name) {
        const action = this._grabs.get(name);
        if (action === undefined)
            return;
        this._grabs.delete(name);
        global.display.ungrab_accelerator(action);
    }

    /**
     * @param {Meta.KeyBinding} binding - the binding GNOME is about to act on
     * @returns {boolean} true to send the key on to the app
     */
    _filter(binding) {
        if (!this._grabs.has(binding.get_name()))
            return false;
        const event = Clutter.get_current_event();
        if (!event)
            return true;
        if (event.type() === Clutter.EventType.KEY_RELEASE)
            return this._released();
        if (event.get_flags() & Clutter.EventFlags.FLAG_REPEATED)
            return this._repeated();
        return this._pressed();
    }

    /**
     * @returns {boolean} true to send the key on to the app
     */
    _pressed() {
        // A second press means the release of a hold was missed.
        if (this._phase === Phase.HOLDING) {
            this._endHold();
            return false;
        }
        this._giveUp();
        this._phase = Phase.PRESSED;
        this._typed = 1;
        this._spaceAt = GLib.get_monotonic_time();
        this._pointer = global.get_pointer().slice(0, 2).join();
        this._eraser.remember();
        this._prepareTimer = this._after(PREPARE_MS, () => {
            this._prepareTimer = 0;
            this._isPrepared = true;
            this._onPrepare();
        });
        if (!this._keyboardSettings.get_boolean('repeat'))
            this._holdAfter(WITHOUT_REPEAT_MS);
        return true;
    }

    /**
     * @returns {boolean} true to send the key on to the app
     */
    _repeated() {
        if (this._phase === Phase.HOLDING)
            return false;
        if (this._phase !== Phase.PRESSED || this._holdTimer)
            return true;
        // Only the last key that was pressed repeats, so nothing else was typed.
        this._typed++;
        this._spaceAt = GLib.get_monotonic_time();
        // Halfway to the next one, so that the app has typed as many as counted here.
        if (this._typed >= this._spaces)
            this._holdAfter(this._keyboardSettings.get_uint('repeat-interval') / 2);
        return true;
    }

    /**
     * @returns {boolean} true: the app saw the press, so it has to see the release
     */
    _released() {
        this._giveUp();
        if (this._phase === Phase.HOLDING)
            this._endHold();
        this._phase = Phase.IDLE;
        return true;
    }

    /**
     * Turns the press into a hold, unless something else is typed meanwhile.
     *
     * @param {number} ms - how long from now
     */
    _holdAfter(ms) {
        this._holdTimer = this._after(ms, () => {
            this._holdTimer = 0;
            if (this._otherKeyPressed()) {
                this._giveUp();
                this._phase = Phase.IDLE;
                return;
            }
            this._phase = Phase.HOLDING;
            this._isPrepared = false;
            this._holdGrabs = MODIFIED.map(accelerator => this._grab(accelerator));
            this._eraser.erase(this._typed);
            this._onHold();
        });
    }

    /** Ends the hold in progress. */
    _endHold() {
        this._phase = Phase.IDLE;
        // Not right now: GNOME may be in the middle of handling one of these.
        const names = this._holdGrabs;
        GLib.idle_add(GLib.PRIORITY_DEFAULT, () => {
            names.forEach(name => this._ungrab(name));
            return GLib.SOURCE_REMOVE;
        });
        this._onRelease();
    }

    /**
     * Fast typists press the next key before letting go of the space bar. Those
     * keys are not seen here, but they do reset GNOME's idle time.
     *
     * @returns {boolean} whether there was input since the last space, other than the mouse
     */
    _otherKeyPressed() {
        const sinceSpaceMs = (GLib.get_monotonic_time() - this._spaceAt) / 1000;
        const idleMs = global.backend.get_core_idle_monitor().get_idletime();
        const mouseMoved = global.get_pointer().slice(0, 2).join() !== this._pointer;
        return !mouseMoved && idleMs < sinceSpaceMs - TOLERANCE_MS;
    }

    /** Forgets a hold that has not started. */
    _giveUp() {
        for (const timer of [this._prepareTimer, this._holdTimer]) {
            if (timer)
                GLib.source_remove(timer);
        }
        this._prepareTimer = 0;
        this._holdTimer = 0;
        if (this._isPrepared) {
            this._isPrepared = false;
            this._onGiveUp();
        }
    }

    /**
     * @param {number} ms - how long to wait
     * @param {Function} act - what to do then
     * @returns {number} the timer
     */
    _after(ms, act) {
        return GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => {
            act();
            return GLib.SOURCE_REMOVE;
        });
    }
}
