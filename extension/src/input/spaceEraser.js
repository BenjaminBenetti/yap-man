import Clutter from 'gi://Clutter';
import GLib from 'gi://GLib';

// How long an app takes to erase one, and then to tell what its text is.
const ERASE_MS = 40;
const TELL_MS = 40;

/**
 * Erases the spaces that holding the space bar typed, and no other text.
 *
 * Apps repeat a held key by themselves, so how many there are is only known for
 * sure from the app's text. Not every app tells. Then it is the number GNOME
 * counted, less one: a space too many is better than a lost letter.
 */
export class SpaceEraser {
    /** How long erasing takes at most, in ms. */
    static get DURATION_MS() {
        return (ERASE_MS + TELL_MS) * 2;
    }

    /**
     * @param {VirtualKeyboard} keyboard - presses the keys
     * @param {AppText} appText - tells what is before the text cursor
     */
    constructor(keyboard, appText) {
        this._keyboard = keyboard;
        this._appText = appText;
        this._timer = 0;
    }

    /** Remembers the text as it is before the first space. */
    remember() {
        this._before = this._appText.textBefore;
    }

    /**
     * Erases the spaces since remember.
     *
     * @param {number} counted - how many there are, as far as GNOME knows
     */
    erase(counted) {
        // The first one also stops the app from repeating the space: it repeats
        // the last key that was pressed.
        this._keyboard.press(Clutter.KEY_BackSpace);
        this.stop();
        this._after(ERASE_MS, () => {
            this._appText.refresh();
            this._after(TELL_MS, () => this._eraseRest(counted));
        });
    }

    /**
     * Erases all but the first one.
     *
     * @param {number} counted - how many there were, as far as GNOME knows
     */
    _eraseRest(counted) {
        const left = this._spacesLeft() ?? Math.max(counted - 2, 0);
        for (let n = 0; n < Math.min(left, counted + 1); n++)
            this._keyboard.press(Clutter.KEY_BackSpace);
    }

    /**
     * @param {number} ms - how long to wait
     * @param {Function} then - what to do after that, unless it is stopped
     */
    _after(ms, then) {
        this._timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => {
            this._timer = 0;
            then();
            return GLib.SOURCE_REMOVE;
        });
    }

    /** Forgets what is left to erase. */
    stop() {
        if (this._timer)
            GLib.source_remove(this._timer);
        this._timer = 0;
    }

    /**
     * @returns {number|null} how many are still to be erased, or null if the app does not tell
     */
    _spacesLeft() {
        const now = this._appText.textBefore;
        if (this._before === null || now === null || !now.startsWith(this._before))
            return null;
        // Some apps tell late, so there can be more in it, such as a new line.
        const typed = now.slice(this._before.length);
        if (typed.trim() !== '')
            return null;
        const spaces = typed.match(/ *$/)[0].length;
        // One stays after a word, so that the next word does not stick to it.
        const keep = /\S$/.test(now.slice(0, now.length - spaces)) ? 1 : 0;
        return Math.max(spaces - keep, 0);
    }
}
