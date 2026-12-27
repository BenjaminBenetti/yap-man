import Clutter from 'gi://Clutter';

import {isTerminal} from './focusedApp.js';
import {Waits} from './waits.js';

// Apps read the clipboard some time after they see the keys.
const BEFORE_PASTE_MS = 40;
const BEFORE_ENTER_MS = 300;
const AFTER_ENTER_MS = 60;
const BEFORE_RESTORE_MS = 600;

// Some apps mix up texts that they get right after each other.
const AFTER_TEXT_MS = 100;

/**
 * Puts text into whatever has keyboard focus, wherever the mouse is.
 *
 * Most apps take a short text directly. Anything else is pasted, and the clipboard gets
 * its old content back afterwards.
 */
export class Typist {
    /**
     * @param {VirtualKeyboard} keyboard - presses the keys
     * @param {AppText} appText - puts text into apps that take it directly
     * @param {Clipboard} clipboard - passes text to the others
     * @param {Clipboard} selection - the text that was selected last, which some paste instead
     */
    constructor(keyboard, appText, clipboard, selection) {
        this._keyboard = keyboard;
        this._appText = appText;
        this._clipboard = clipboard;
        this._selection = selection;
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
     * A terminal passes text on as keys. A busy program reads it together with the Enter
     * after it: Claude Code and Codex then drop the Enter. The end of a paste is marked,
     * which prevents that.
     *
     * @param {string} text - what to type
     * @param {boolean} pressEnter - whether Enter comes next
     * @returns {boolean} whether the focused app takes it without the clipboard
     */
    _canTakeDirectly(text, pressEnter) {
        return this._appText.canType(text) && !(isTerminal() && pressEnter);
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
        } else {
            await this._waits.wait(AFTER_TEXT_MS);
        }
    }

    /**
     * @param {string} text - what to paste
     * @param {boolean} pressEnter - whether to press Enter afterwards
     */
    async _paste(text, pressEnter) {
        const {keys, sources} = this._howToPaste();
        const restores = await Promise.all(sources.map(source => source.remember()));
        this._appText.holdDraft();
        sources.forEach(source => source.write(text));
        await this._waits.wait(BEFORE_PASTE_MS);
        this._keyboard.press(...keys);
        if (pressEnter)
            await this._pressEnter();
        await this._waits.wait(BEFORE_RESTORE_MS);
        restores.forEach(restore => restore());
    }

    /**
     * Many apps have a terminal somewhere in them, where Ctrl+V means something else, and
     * do not tell. Shift+Insert pastes there as well. Some take the text that was selected
     * last for it.
     *
     * @returns {{keys: number[], sources: Clipboard[]}} the keys that paste in the focused
     *     app, and where it may take the text from
     */
    _howToPaste() {
        if (isTerminal())
            return {keys: [Clutter.KEY_Control_L, Clutter.KEY_Shift_L, Clutter.KEY_v], sources: [this._clipboard]};
        if (this._appText.isAvailable)
            return {keys: [Clutter.KEY_Shift_L, Clutter.KEY_Insert], sources: [this._clipboard, this._selection]};
        return {keys: [Clutter.KEY_Control_L, Clutter.KEY_v], sources: [this._clipboard]};
    }

    /** Presses Enter once the app has the text, and gives the app time to act on it. */
    async _pressEnter() {
        await this._waits.wait(BEFORE_ENTER_MS);
        this._keyboard.press(Clutter.KEY_Return);
        await this._waits.wait(AFTER_ENTER_MS);
    }
}
