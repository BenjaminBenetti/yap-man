import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Meta from 'gi://Meta';
import Shell from 'gi://Shell';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

const Phase = Object.freeze({IDLE: 0, PRESSED: 1, HOLDING: 2});

// The hold has to be noticed before apps start repeating the key by themselves.
const REPEAT_MARGIN_MS = 60;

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
 * When the key turns out to be held, the one space that was typed is erased.
 *
 *   tap:   press ─► app        release ─► app
 *   hold:  press ─► app  ...delay... erase it, onHold  release ─► app, onRelease
 */
export class HoldKey {
    /**
     * @param {object} options - what to do, and when
     * @param {number} options.delayMs - how long the key has to be held
     * @param {VirtualKeyboard} options.keyboard - used to erase the typed space
     * @param {Function} options.onHold - called when a hold starts
     * @param {Function} options.onRelease - called when a hold ends
     */
    constructor({delayMs, keyboard, onHold, onRelease}) {
        this._delayMs = delayMs;
        this._keyboard = keyboard;
        this._onHold = onHold;
        this._onRelease = onRelease;
        this._phase = Phase.IDLE;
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
        this._clearTimer();
        if (this._phase === Phase.HOLDING)
            this._endHold();
        this._phase = Phase.IDLE;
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
            return this._phase !== Phase.HOLDING;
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
        this._phase = Phase.PRESSED;
        this._pressedAt = GLib.get_monotonic_time();
        this._pointer = global.get_pointer().slice(0, 2).join();
        this._clearTimer();
        this._timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, this._effectiveDelay(), () => {
            this._timer = 0;
            this._heldLongEnough();
            return GLib.SOURCE_REMOVE;
        });
        return true;
    }

    /**
     * @returns {boolean} true: the app saw the press, so it has to see the release
     */
    _released() {
        this._clearTimer();
        if (this._phase === Phase.HOLDING)
            this._endHold();
        this._phase = Phase.IDLE;
        return true;
    }

    /** Turns a long press into a hold, unless something else was typed meanwhile. */
    _heldLongEnough() {
        if (this._otherKeyPressed()) {
            this._phase = Phase.IDLE;
            return;
        }
        this._phase = Phase.HOLDING;
        this._holdGrabs = MODIFIED.map(accelerator => this._grab(accelerator));
        // This also stops the app from repeating the space: it repeats the last
        // key that was pressed.
        this._keyboard.press(Clutter.KEY_BackSpace);
        this._onHold();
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
     * @returns {boolean} whether there was input since the press, other than the mouse
     */
    _otherKeyPressed() {
        const heldMs = (GLib.get_monotonic_time() - this._pressedAt) / 1000;
        const idleMs = global.backend.get_core_idle_monitor().get_idletime();
        const mouseMoved = global.get_pointer().slice(0, 2).join() !== this._pointer;
        return !mouseMoved && idleMs < heldMs - 30;
    }

    /**
     * @returns {number} the delay in ms, short enough to beat the key's own repeat
     */
    _effectiveDelay() {
        const repeats = this._keyboardSettings.get_boolean('repeat');
        const repeatDelay = this._keyboardSettings.get_uint('delay');
        const latest = repeats ? Math.max(repeatDelay - REPEAT_MARGIN_MS, 100) : Infinity;
        return Math.min(this._delayMs, latest);
    }

    /** Forgets the pending hold. */
    _clearTimer() {
        if (this._timer)
            GLib.source_remove(this._timer);
        this._timer = 0;
    }
}
