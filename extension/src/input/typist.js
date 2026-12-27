import Clutter from 'gi://Clutter';

import {isTerminal} from './focusedApp.js';
import {Waits} from './waits.js';

// Apps read the clipboard some time after they see the keys.
const BEFORE_PASTE_MS = 40;
const BEFORE_ENTER_MS = 300;
const AFTER_ENTER_MS = 60;
const BEFORE_RESTORE_MS = 600;

/**
 * Puts text into whatever has keyboard focus, wherever the mouse is.
 *
 * Most apps take text directly. For the others it is pasted, and the clipboard
 * gets its old content back afterwards.
 */
export class Typist {
    /**
     * @param {VirtualKeyboard} keyboard - presses the keys
     * @param {AppText} appText - puts text into apps that take it directly
     * @param {Clipboard} clipboard - passes text to the others
     */
    constructor(keyboard, appText, clipboard) {
        this._keyboard = keyboard;
        this._appText = appText;
        this._clipboard = clipboard;
        this._queue = Promise.resolve();
        this._waits = new Waits();
    }

    /**
     * @returns {Promise} done once everything has been typed that was asked for so far
     */
    get idle() {
        return this._queue;
    }

    /**
     * Types text after everything that was asked for before it.
     *
     * @param {string} text - what to type
     * @param {boolean} pressEnter - whether to press Enter afterwards
     * @returns {Promise} done when the next text can be typed
     */
    type(text, pressEnter) {
        this._queue = this._queue
            .then(() => this._canTakeDirectly(text, pressEnter) ? this._give(text, pressEnter) : this._paste(text, pressEnter))
            .finally(() => this._appText.releaseDraft())
            .catch(error => {
                if (!this._waits.isOver)
                    console.error('yap-man: typing failed', error);
            });
        return this._queue;
    }

    /** Drops what has not been typed yet. */
    destroy() {
        this._waits.destroy();
    }

    /**
     * A terminal passes text on as keys, so that a shell would run each line. And a
     * busy program reads it together with the Enter after it: Claude Code and Codex
     * then drop the Enter. The end of a paste is marked, which prevents both.
     *
     * @param {string} text - what to type
     * @param {boolean} pressEnter - whether Enter comes next
     * @returns {boolean} whether the focused app takes it without the clipboard
     */
    _canTakeDirectly(text, pressEnter) {
        return this._appText.isAvailable && !(isTerminal() && (pressEnter || text.includes('\n')));
    }

    /**
     * @param {string} text - what to type
     * @param {boolean} pressEnter - whether to press Enter afterwards
     */
    async _give(text, pressEnter) {
        this._appText.holdDraft();
        this._appText.type(text);
        if (pressEnter) {
            await this._pressEnter();
            this._appText.refresh();
        }
    }

    /**
     * @param {string} text - what to paste
     * @param {boolean} pressEnter - whether to press Enter afterwards
     */
    async _paste(text, pressEnter) {
        const restore = await this._clipboard.remember();
        this._appText.holdDraft();
        this._clipboard.write(text);
        await this._waits.wait(BEFORE_PASTE_MS);
        if (isTerminal())
            this._keyboard.press(Clutter.KEY_Control_L, Clutter.KEY_Shift_L, Clutter.KEY_v);
        else
            this._keyboard.press(Clutter.KEY_Control_L, Clutter.KEY_v);
        if (pressEnter)
            await this._pressEnter();
        await this._waits.wait(BEFORE_RESTORE_MS);
        restore();
    }

    /** Presses Enter once the app has the text, and gives the app time to act on it. */
    async _pressEnter() {
        await this._waits.wait(BEFORE_ENTER_MS);
        this._keyboard.press(Clutter.KEY_Return);
        await this._waits.wait(AFTER_ENTER_MS);
    }
}
