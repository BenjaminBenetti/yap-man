// What the bubble says until someone talks.
const QUESTION = 'What should change?';

// The language model reads all of it and writes it again, which takes its time.
const LONGEST = 8000;

/**
 * Changes the text in the focused text box the way someone says.
 *
 *   shortcut ─┬─► listen ─► "make it friendlier" ─┐
 *             └─► take the text ─► to the bubble ─┴─► language model ─► back into the box
 *
 * The shortcut once more, before the new text is there, cancels it. The text stays
 * in the box until there is a new one, so that nothing that goes wrong can lose it.
 */
export class EditMode {
    /**
     * @param {object} options - what it works with
     * @param {Dictation} options.dictation - hears what to change, and has it changed
     * @param {TextBox} options.textBox - the focused text box
     * @param {Clipboard} options.clipboard - gets the new text if the box is gone
     * @param {Typist} options.typist - may still be typing into the box
     * @param {AppText} options.appText - tells where the text cursor is
     * @param {DraftView} options.view - shows what is being said
     * @param {Flight} options.flight - moves the words between the box and the bubble
     * @param {Function} options.isTerminal - tells whether the focused app is a terminal
     * @param {Function} options.onNotice - called with a message for the user
     */
    constructor({dictation, textBox, clipboard, typist, appText, view, flight, isTerminal, onNotice}) {
        this._dictation = dictation;
        this._textBox = textBox;
        this._clipboard = clipboard;
        this._typist = typist;
        this._appText = appText;
        this._view = view;
        this._flight = flight;
        this._isTerminal = isTerminal;
        this._onNotice = onNotice;
        // The text that is being changed, once it was taken; null while there is no edit.
        this._edit = null;
        this._isPuttingBack = false;
        this._isAwaited = false;
        this._resumes = false;
    }

    // ===========================================
    // The user
    // ===========================================

    /** Starts an edit, or cancels the one in progress. */
    toggle() {
        if (this._isPuttingBack)
            return;
        if (this._edit) {
            this._end();
        } else if (this._dictation.isFinishing) {
            // What was just said belongs to the text too.
            this._isAwaited = !this._isAwaited;
        } else {
            this._start();
        }
    }

    /**
     * Cancels the edit in progress because something else begins.
     *
     * @returns {boolean} whether hands-free mode was going to go on after it
     */
    stop() {
        const resumes = this._resumes;
        this._resumes = false;
        this._isAwaited = false;
        if (this._edit)
            this._end();
        return resumes;
    }

    /** Stops for good. */
    destroy() {
        this._edit = null;
        this._isAwaited = false;
        this._isDestroyed = true;
    }

    // ===========================================
    // The dictation
    // ===========================================

    /**
     * @param {string} state - what the dictation is doing: idle, listening or working
     */
    follow(state) {
        if (state !== 'idle' || !this._isAwaited)
            return;
        this._isAwaited = false;
        this._start();
    }

    /** Ends the edit in progress, which did not work out. */
    fail() {
        if (this._edit)
            this._end();
    }

    /**
     * Puts the new text into the box.
     *
     * @param {string} text - the new text
     */
    async finish(text) {
        const old = this._edit?.text;
        if (!old)
            return;
        this._edit = null;
        this._isPuttingBack = true;
        try {
            const bubble = this._view.center;
            if (text === old)
                this._onNotice('That changes nothing in the text.');
            else if (!await this._textBox.replace(old, text, () => this._land(text, bubble)))
                this._keep(text);
        } catch (error) {
            this._report(error);
            this._keep(text);
        } finally {
            this._isPuttingBack = false;
            this._end();
        }
    }

    // ===========================================
    // The steps
    // ===========================================

    /** Listens for what to change, and takes the text meanwhile. */
    async _start() {
        if (this._isTerminal()) {
            this._onNotice('Text in a terminal cannot be edited by voice.');
            return;
        }
        const edit = {text: ''};
        this._edit = edit;
        this._resumes = this._dictation.isHandsFree;
        this._view.ask(QUESTION);
        this._dictation.startEdit();
        try {
            await this._typist.idle;
            const text = await this._textBox.take();
            if (this._edit !== edit)
                return;
            if (!text.trim() || text.length > LONGEST) {
                this._end();
                this._onNotice(text.trim()
                    ? `This text is too long to edit by voice. It can have up to ${LONGEST} characters.`
                    : 'There is no text to edit here. Click into a text box first.');
                return;
            }
            edit.text = text;
            this._dictation.setOriginal(text);
            await this._flight.gather(text, this._appText.cursor, this._view.center);
        } catch (error) {
            this._report(error);
            if (this._edit === edit)
                this._end();
        }
    }

    /**
     * @param {string} text - the new text
     * @param {{x: number, y: number}} bubble - where it comes from
     * @returns {Promise} done when it is where the text box is
     */
    _land(text, bubble) {
        this._view.ask(null);
        return this._flight.scatter(text, this._appText.cursor, bubble);
    }

    /**
     * Keeps the new text for the user, because it cannot go where it belongs.
     *
     * @param {string} text - the new text
     */
    _keep(text) {
        if (this._isDestroyed)
            return;
        this._clipboard.write(text);
        this._onNotice('The text box has changed, so the new text was copied instead. Paste it with Ctrl+V.');
    }

    /** Goes back to how it was before the edit. */
    _end() {
        if (this._isDestroyed)
            return;
        const isOpen = this._edit !== null;
        this._edit = null;
        this._view.ask(null);
        if (isOpen)
            this._dictation.cancel();
        if (this._resumes)
            this._dictation.setHandsFree(true);
        this._resumes = false;
    }

    /**
     * @param {Error} error - what went wrong, unless it is only that everything ends
     */
    _report(error) {
        if (!this._isDestroyed)
            console.error('yap-man: editing failed', error);
    }
}
