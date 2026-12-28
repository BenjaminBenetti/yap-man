import GLib from 'gi://GLib';

import {Bubble} from './bubble.js';
import {Meter} from './meter.js';

const SPIN_MS = 90;

// How many letters of a draft an app shows at most. Terminals show a draft on one line, and
// some that are web pages scroll sideways for it, away from everything else. Apps do not
// tell that they have a terminal in them, and the bubble has room for more anyway.
const LONGEST_IN_APP = 60;

/**
 * Shows what is being said while it is said: the words so far, and behind them a
 * block that moves with the voice, or a spinner once the text is being finished.
 *
 *   listening:  so I think we should▅
 *   finishing:  so I think we should do that ⠹
 *
 * A bubble at the bottom of the monitor shows it, with room for more of it than most
 * places to type have. Apps that can also show the end of it at the text cursor.
 */
export class DraftView {
    /**
     * @param {AppText} appText - the focused app
     * @param {Overlay} overlay - where to show the bubble
     */
    constructor(appText, overlay) {
        this._appText = appText;
        this._meter = new Meter();
        this._bubble = new Bubble(overlay);
        this._drafts = new Map();
        this._waiting = false;
        this._question = null;
        this._spinId = 0;
        this._pauseId = 0;
    }

    // ===========================================
    // What there is to show
    // ===========================================

    /**
     * @param {string|null} question - what the bubble asks for until someone talks. What is
     *     said is the answer, and not for the focused app; null if that is over
     */
    ask(question) {
        this._question = question;
        this._appText.showDraft('');
        this._render();
    }

    /**
     * @returns {{x: number, y: number}} the middle of the bubble
     */
    get center() {
        const {x, y, width, height} = this._bubble;
        return {x: x + width / 2, y: y + height / 2};
    }

    /**
     * @param {number} id - which thing that is said
     * @param {string} text - the words so far
     * @param {boolean} isFinal - whether nothing more will be said
     * @param {boolean} isPrivate - whether it is not for the focused app, so that only the
     *     bubble shows it
     */
    setDraft(id, text, isFinal, isPrivate) {
        this._drafts.set(id, {text, isFinal, isPrivate});
        this._render();
    }

    /**
     * @param {number} id - the thing whose draft is no longer needed
     */
    removeDraft(id) {
        if (this._drafts.delete(id))
            this._render();
    }

    /**
     * @param {boolean} waiting - whether hands-free mode is waiting for someone to talk to
     *     the focused app
     */
    setWaiting(waiting) {
        this._waiting = waiting;
        this._render();
    }

    /**
     * @param {number} level - how loud it is, from 0 to 1
     */
    hear(level) {
        const before = this._meter.block;
        this._meter.hear(level);
        // At the text cursor it has to follow the cursor too.
        if (this._meter.block !== before || this._drafts.size === 0)
            this._render();
    }

    /** Shows nothing any more. */
    clear() {
        this._drafts.clear();
        this._waiting = false;
        this._render();
    }

    /**
     * Shows nothing for a while, because keys are being pressed.
     *
     * @param {number} ms - how long
     */
    pause(ms) {
        this._stopPause();
        this._pauseId = GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => {
            this._pauseId = 0;
            this._render();
            return GLib.SOURCE_REMOVE;
        });
    }

    /** Removes it from the screen. */
    destroy() {
        this.clear();
        this._stopPause();
        this._spin(false);
        this._bubble.destroy();
    }

    // ===========================================
    // Showing it
    // ===========================================

    /** Shows everything as it is now. */
    _render() {
        if (this._pauseId)
            return;
        const drafts = this._draftsToShow();
        const isWorking = drafts.length > 0 && drafts.every(draft => draft.isFinal);
        this._spin(isWorking);
        if (drafts.length === 0) {
            this._showInApp('');
            this._renderWaiting();
            return;
        }
        const text = drafts.map(draft => draft.text).filter(Boolean).join(' ');
        const sign = isWorking ? this._meter.spinner : this._meter.block;
        this._showInApp(drafts[0].isPrivate ? '' : `${this._fit(text)}${text ? ' ' : ''}${sign}`);
        this._bubble.showDraft(text, sign, isWorking ? 'working' : 'listening', this._appText.cursor);
    }

    /**
     * @returns {object[]} the drafts for the focused app; the private ones if there are none,
     *     as those are for someone else and do not belong in the same sentence
     */
    _draftsToShow() {
        const drafts = [...this._drafts.values()];
        const open = drafts.filter(({isPrivate}) => !isPrivate);
        return open.length > 0 ? open : drafts;
    }

    /**
     * @param {string} draft - what to show at the text cursor
     */
    _showInApp(draft) {
        if (this._question === null)
            this._appText.showDraft(draft);
    }

    /** Shows the question or that hands-free mode listens, or nothing. */
    _renderWaiting() {
        if (this._question !== null || this._waiting)
            this._bubble.showDraft('', this._meter.block, 'listening', this._appText.cursor, this._question ?? undefined);
        else
            this._bubble.dismiss();
    }

    /**
     * @param {string} text - a draft
     * @returns {string} as much of its end as the focused app is to show
     */
    _fit(text) {
        const letters = [...text];
        return letters.length > LONGEST_IN_APP ? `…${letters.slice(-LONGEST_IN_APP).join('')}` : text;
    }

    /**
     * @param {boolean} on - whether the spinner turns
     */
    _spin(on) {
        if (on === (this._spinId !== 0))
            return;
        if (!on) {
            GLib.source_remove(this._spinId);
            this._spinId = 0;
            return;
        }
        this._spinId = GLib.timeout_add(GLib.PRIORITY_DEFAULT, SPIN_MS, () => {
            this._meter.spin();
            this._render();
            return this._spinId ? GLib.SOURCE_CONTINUE : GLib.SOURCE_REMOVE;
        });
    }

    /** Ends a pause. */
    _stopPause() {
        if (this._pauseId)
            GLib.source_remove(this._pauseId);
        this._pauseId = 0;
    }
}
