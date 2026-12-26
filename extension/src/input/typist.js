import Clutter from 'gi://Clutter';
import GLib from 'gi://GLib';
import Shell from 'gi://Shell';
import St from 'gi://St';

const CLIPBOARD = St.ClipboardType.CLIPBOARD;

// Apps read the clipboard some time after they see the keys.
const BEFORE_PASTE_MS = 40;
const BEFORE_ENTER_MS = 150;
const BEFORE_RESTORE_MS = 600;

/**
 * Puts text into whatever has keyboard focus, wherever the mouse is.
 *
 * The text is pasted, because that works in every app and at any length. The
 * clipboard gets its old content back afterwards.
 */
export class Typist {
    /**
     * @param {VirtualKeyboard} keyboard - presses the keys
     */
    constructor(keyboard) {
        this._keyboard = keyboard;
        this._clipboard = St.Clipboard.get_default();
        this._queue = Promise.resolve();
        this._waits = new Map();
    }

    /**
     * Types text after everything that was asked for before it.
     *
     * @param {string} text - what to type
     * @param {boolean} pressEnter - whether to press Enter afterwards
     * @returns {Promise} done when the clipboard is back to what it was
     */
    type(text, pressEnter) {
        this._queue = this._queue
            .then(() => this._paste(text, pressEnter))
            .catch(error => {
                if (!this._destroyed)
                    console.error('yap-man: pasting failed', error);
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
     * @param {string} text - what to paste
     * @param {boolean} pressEnter - whether to press Enter afterwards
     */
    async _paste(text, pressEnter) {
        const restore = await this._remember();
        this._clipboard.set_text(CLIPBOARD, text);
        await this._wait(BEFORE_PASTE_MS);
        if (this._inTerminal())
            this._keyboard.press(Clutter.KEY_Control_L, Clutter.KEY_Shift_L, Clutter.KEY_v);
        else
            this._keyboard.press(Clutter.KEY_Control_L, Clutter.KEY_v);
        if (pressEnter) {
            await this._wait(BEFORE_ENTER_MS);
            this._keyboard.press(Clutter.KEY_Return);
        }
        await this._wait(BEFORE_RESTORE_MS);
        restore();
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
                this._clipboard.get_content(CLIPBOARD, types[0], (_clipboard, old) =>
                    resolve(() => old && this._clipboard.set_content(CLIPBOARD, types[0], old)));
            }
        });
    }

    /**
     * @returns {boolean} whether the focused app is a terminal, where Ctrl+V means something else
     */
    _inTerminal() {
        const app = Shell.WindowTracker.get_default().focus_app;
        const categories = app?.get_app_info()?.get_categories() ?? '';
        return categories.split(';').includes('TerminalEmulator');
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
