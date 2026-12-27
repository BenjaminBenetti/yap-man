import Clutter from 'gi://Clutter';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

// Wayland messages are at most 4096 bytes. A letter is up to 4 bytes.
const LONGEST = 900;

/**
 * Puts text into the focused app the way input methods do, as for Chinese: first
 * as a draft that the app shows but does not count as typed, then for good.
 *
 * Not every app can do this. The others have no input focus here.
 */
export class AppText {
    /**
     * @returns {boolean} whether the focused app takes text like this
     */
    get isAvailable() {
        return Main.inputMethod.currentFocus !== null;
    }

    /**
     * @returns {object|null} where the text cursor is on the stage: x, y, width and height
     */
    get cursor() {
        const place = Main.inputMethod._cursorRect;
        return this.isAvailable && place?.height > 0 ? place : null;
    }

    /**
     * @returns {string|null} what is before the text cursor, or null if the app does not tell
     */
    get textBefore() {
        const [text, cursor] = Main.inputMethod.getSurroundingText();
        if (!this.isAvailable || text === null || text === undefined)
            return null;
        return [...text].slice(0, cursor).join('');
    }

    /**
     * Makes the app tell where its text cursor is and what is before it. Some
     * apps are one key behind after an Enter, until they get a message like this.
     */
    refresh() {
        if (this.isAvailable && !this._hasDraft)
            Main.inputMethod.set_preedit_text('', 0, 0, Clutter.PreeditResetMode.CLEAR);
    }

    /**
     * Shows a draft in place of the one before.
     *
     * @param {string} text - the draft; an empty one shows nothing
     */
    showDraft(text) {
        if (!this.isAvailable || (!text && !this._hasDraft))
            return;
        const visible = [...text].slice(-LONGEST);
        Main.inputMethod.set_preedit_text(visible.join('') || null, visible.length, visible.length,
            Clutter.PreeditResetMode.CLEAR);
        this._hasDraft = visible.length > 0;
    }

    /**
     * Types text for good, in place of the draft.
     *
     * @param {string} text - what to type
     */
    type(text) {
        this.showDraft('');
        const letters = [...text];
        for (let at = 0; at < letters.length; at += LONGEST)
            Main.inputMethod.commit(letters.slice(at, at + LONGEST).join(''));
    }
}
