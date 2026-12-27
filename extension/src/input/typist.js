import Clutter from 'gi://Clutter';
import GLib from 'gi://GLib';
import St from 'gi://St';

import {isTerminal} from './focusedApp.js';

const CLIPBOARD = St.ClipboardType.CLIPBOARD;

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
     */
    constructor(keyboard, appText) {
        this._keyboard = keyboard;
        this._appText = appText;
        this._clipboard = St.Clipboard.get_default();
        this._queue = Promise.resolve();
        this._waits = new Map();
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
                if (!this._destroyed)
                    console.error('yap-man: typing failed', error);
            });
        return this._queue;
    }

    /** Drops what has not been typed yet. */
    destroy() {
        this._destroyed = true;
        for (const [id, stop] of this._waits) {
            GLib.source_remove(id);
            stop(new Error('stopped'));
        }
        this._waits.clear();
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
        const restore = await this._remember();
        this._appText.holdDraft();
        this._clipboard.set_text(CLIPBOARD, text);
        await this._wait(BEFORE_PASTE_MS);
        if (isTerminal())
            this._keyboard.press(Clutter.KEY_Control_L, Clutter.KEY_Shift_L, Clutter.KEY_v);
        else
            this._keyboard.press(Clutter.KEY_Control_L, Clutter.KEY_v);
        if (pressEnter)
            await this._pressEnter();
        await this._wait(BEFORE_RESTORE_MS);
        restore();
    }

    /** Presses Enter once the app has the text, and gives the app time to act on it. */
    async _pressEnter() {
        await this._wait(BEFORE_ENTER_MS);
        this._keyboard.press(Clutter.KEY_Return);
        await this._wait(AFTER_ENTER_MS);
    }

    /**
     * @returns {Promise<Function>} puts back what is on the clipboard now
     */
    _remember() {
        const types = this._clipboard.get_mimetypes(CLIPBOARD);
        if (types.length === 0)
            return Promise.resolve(() => this._clipboard.set_text(CLIPBOARD, ''));
        return new Promise(resolve => {
            if (types.some(type => type.startsWith('text/plain') || type === 'UTF8_STRING')) {
                this._clipboard.get_text(CLIPBOARD, (_clipboard, old) =>
                    resolve(() => this._clipboard.set_text(CLIPBOARD, old ?? '')));
            } else {
                this._clipboard.get_content(CLIPBOARD, types[0], (_clipboard, old) => {
                    // GNOME frees the old content after this call, and crashes if it is used later.
                    const copy = old && GLib.Bytes.new(old.toArray());
                    resolve(() => copy && this._clipboard.set_content(CLIPBOARD, types[0], copy));
                });
            }
        });
    }

    /**
     * @param {number} ms - how long to wait
     * @returns {Promise} done after that time
     */
    _wait(ms) {
        return new Promise((resolve, reject) => {
            if (this._destroyed) {
                reject(new Error('stopped'));
                return;
            }
            const id = GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => {
                this._waits.delete(id);
                resolve();
                return GLib.SOURCE_REMOVE;
            });
            this._waits.set(id, reject);
        });
    }
}
