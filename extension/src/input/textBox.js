import Clutter from 'gi://Clutter';

import {Waits} from './waits.js';

// Apps get the text to the clipboard some time after they see the keys.
const COPY_MS = 700;

// Apps read the clipboard some time after they see the keys.
const BEFORE_PASTE_MS = 40;
const BEFORE_RESTORE_MS = 600;

// Our keys would be pressed together with those that are still held down.
const MODIFIERS = Clutter.ModifierType.SHIFT_MASK | Clutter.ModifierType.CONTROL_MASK |
    Clutter.ModifierType.MOD1_MASK | Clutter.ModifierType.MOD4_MASK | Clutter.ModifierType.SUPER_MASK;
const LOOK_MS = 15;

// Apps tell where the text cursor went some time after they see the key.
const MOVE_MS = 60;
const HELD_MS = 3000;

/**
 * All of the text in the box that has keyboard focus, which is taken and put back
 * with the keys that every app knows:
 *
 *   take:     Ctrl+A  Ctrl+C  Right
 *   replace:  Ctrl+A  Ctrl+C ─ still the same? ─ yes ─► Ctrl+V
 *                                              └ no ──► Right
 *
 * The text stays in the box meanwhile, but not selected: a key that is pressed by
 * accident would replace all of it.
 */
export class TextBox {
    /**
     * @param {VirtualKeyboard} keyboard - presses the keys
     * @param {Clipboard} clipboard - passes the text on, and has its old content afterwards
     */
    constructor(keyboard, clipboard) {
        this._keyboard = keyboard;
        this._clipboard = clipboard;
        this._waits = new Waits();
        this._change = null;
        this._window = null;
    }

    /**
     * @returns {Promise<string>} all of the text, or an empty one if there is none. The text
     *     cursor is at its end then
     */
    async take() {
        this._window = global.display.focus_window;
        const restore = await this._clipboard.remember();
        try {
            const text = await this._copy();
            if (text) {
                await this._press(Clutter.KEY_Right);
                await this._waits.wait(MOVE_MS);
            }
            return text;
        } finally {
            restore();
        }
    }

    /**
     * Puts another text in place of the one that was taken, unless the box is no
     * longer in focus or has something else in it by now.
     *
     * @param {string} old - the text that was taken
     * @param {string} text - the new one
     * @param {Function} onReady - called right before, and may return a promise to wait for
     * @returns {Promise<boolean>} whether it did
     */
    async replace(old, text, onReady) {
        if (this._window === null || global.display.focus_window !== this._window)
            return false;
        const restore = await this._clipboard.remember();
        try {
            if (await this._copy() !== old) {
                await this._press(Clutter.KEY_Right);
                return false;
            }
            this._clipboard.write(text);
            await Promise.all([this._waits.wait(BEFORE_PASTE_MS), onReady()]);
            await this._press(Clutter.KEY_Control_L, Clutter.KEY_v);
            await this._waits.wait(BEFORE_RESTORE_MS);
            return true;
        } finally {
            restore();
        }
    }

    /** Drops what is not done yet. */
    destroy() {
        this._waits.destroy();
        this._change?.stop();
    }

    /**
     * Selects all of the text and copies it.
     *
     * @returns {Promise<string>} the text
     */
    async _copy() {
        await this._press(Clutter.KEY_Control_L, Clutter.KEY_a);
        this._change = this._clipboard.change(COPY_MS);
        this._keyboard.press(Clutter.KEY_Control_L, Clutter.KEY_c);
        const isCopied = await this._change.done;
        this._change = null;
        if (!isCopied || !this._clipboard.hasText)
            return '';
        return await this._clipboard.read() ?? '';
    }

    /**
     * Presses keys once Shift, Ctrl, Alt and Super are let go: Super and Right would
     * move the window.
     *
     * @param {...number} keyvals - Clutter.KEY_* values
     */
    async _press(...keyvals) {
        for (let ms = 0; global.get_pointer()[2] & MODIFIERS; ms += LOOK_MS) {
            if (ms >= HELD_MS)
                throw new Error('a key is held down');
            await this._waits.wait(LOOK_MS);
        }
        this._keyboard.press(...keyvals);
    }
}
