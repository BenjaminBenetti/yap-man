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
    /** Starts with no draft. */
    constructor() {
        this._draft = '';
        this._hasDraft = false;
        this._isHeld = false;
    }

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
     * Shows a draft in place of the one before, or once drafts are no longer held.
     *
     * @param {string} text - the draft; an empty one shows nothing
     */
    showDraft(text) {
        this._draft = text;
        if (!this._isHeld)
            this._show(text);
    }

    /**
     * Shows no draft until releaseDraft, because keys are being pressed: while
     * there is a draft, apps take an Enter to be about the draft, and ignore it.
     */
    holdDraft() {
        this._isHeld = true;
        this._show('');
    }

    /** Shows the last draft that was asked for since holdDraft, if any. */
    releaseDraft() {
        this._isHeld = false;
        this._show(this._draft);
    }

    /**
     * @param {string} text - the draft that the app is to show, or an empty one
     */
    _show(text) {
        if (!this.isAvailable || (!text && !this._hasDraft))
            return;
        const visible = [...text].slice(-LONGEST);
        Main.inputMethod.set_preedit_text(visible.join('') || null, visible.length, visible.length,
            Clutter.PreeditResetMode.CLEAR);
        this._hasDraft = visible.length > 0;
    }

    /**
     * Not any text can be typed. A long one would have to go in parts, and apps lose some
     * of those or take them twice when they come quickly. And some drop the ends of lines.
     *
     * @param {string} text - what to type
     * @returns {boolean} whether the focused app gets all of it from type
     */
    canType(text) {
        return this.isAvailable && !text.includes('\n') && [...text].length <= LONGEST;
    }

    /**
     * Types text for good, in place of the draft.
     *
     * @param {string} text - what to type, which canType agrees to
     */
    type(text) {
        this._show('');
        Main.inputMethod.commit(text);
    }
}
