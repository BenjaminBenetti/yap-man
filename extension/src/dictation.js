import {ProgramProcess, yapMan} from './engine/programProcess.js';

/**
 * Keeps track of what is being dictated and how, and passes finished text on.
 *
 *   hold:        prepareHold ─► startHold ─► listening ─► finishHold ─► working ─► onText
 *                            └► giveUpHold
 *   hands-free:  toggleHandsFree ─► listening ─► onText, onText... ─► toggleHandsFree,
 *                which drops what has not become a text yet
 */
export class Dictation {
    /**
     * @param {object} options - where to report to
     * @param {Function} options.getWording - tells how close the text stays to what is said
     * @param {Function} options.onText - called with a text and whether to press Enter
     * @param {Function} options.onDraft - called with the number of something that is being
     *     said, the words so far, and whether nothing more will be said
     * @param {Function} options.onDraftEnd - called with that number when its draft is done with
     * @param {Function} options.onLevel - called with how loud it is, from 0 to 1
     * @param {Function} options.onState - called with the state and whether hands-free is on
     * @param {Function} options.onError - called with a message for the user
     */
    constructor({getWording, onText, onDraft, onDraftEnd, onLevel, onState, onError}) {
        this._getWording = getWording;
        this._onText = onText;
        this._onDraft = onDraft;
        this._onDraftEnd = onDraftEnd;
        this._onLevel = onLevel;
        this._onState = onState;
        this._onError = onError;
        this._state = 'idle';
        this._handsFree = false;
        this._isPrepared = false;
        this._heldBack = [];
        this._isCancelling = false;
        this._lastDropped = 0;
        this._engine = new ProgramProcess(yapMan('engine'), event => this._handle(event));
    }

    /**
     * Starts listening ahead of startHold, so that the first word is not missed.
     * Nothing shows yet. Does nothing in hands-free mode, which already listens.
     */
    prepareHold() {
        if (this._handsFree)
            return;
        this._isPrepared = true;
        this._start('hold');
    }

    /** Forgets what was heard since prepareHold. */
    giveUpHold() {
        if (!this._isPrepared)
            return;
        this._engine.send({command: 'discard'});
        this._isPrepared = false;
        this._heldBack = [];
    }

    /** Listens until finishHold. */
    startHold() {
        if (this._handsFree)
            return;
        if (!this._isPrepared)
            this._start('hold');
        this._isPrepared = false;
        this._heldBack.splice(0).forEach(event => this._handle(event));
    }

    /** Stops listening; the text follows. */
    finishHold() {
        if (!this._handsFree)
            this._engine.send({command: 'stop'});
    }

    /** Turns hands-free mode on or off. */
    toggleHandsFree() {
        this.setHandsFree(!this._handsFree);
    }

    /**
     * @param {boolean} on - whether to listen without a key being held. Turning it off drops
     *     what was being said, in case it was turned on by accident.
     */
    setHandsFree(on) {
        if (on === this._handsFree)
            return;
        this.giveUpHold();
        if (on) {
            this._handsFree = true;
            this._start('hands-free');
        } else {
            this.cancel();
        }
        this._onState(this._state, on);
    }

    /** Stops listening and drops everything that was said and has not become a text yet. */
    cancel() {
        this._engine.send({command: 'cancel'});
        // It reports that it is idle, which may be after the next start.
        this._isCancelling = this._state !== 'idle';
        this._lastDropped = this._lastId ?? 0;
        this._handsFree = false;
        this._isPrepared = false;
        this._heldBack = [];
    }

    /** Stops everything. */
    destroy() {
        this._handsFree = false;
        this._engine.stop();
    }

    /**
     * @param {string} mode - hold or hands-free
     */
    _start(mode) {
        this._engine.send({command: 'start', mode, style: this._getWording()});
    }

    /**
     * @param {object} event - an event from the engine
     */
    _handle(event) {
        // It may turn out that the space bar is not held but typed.
        if (this._isPrepared && this._isAboutHold(event)) {
            this._heldBack.push(event);
            return;
        }
        switch (event.event) {
        case 'state':
            // The engine also reports that it is idle when it starts, right
            // before it carries out the command that it was started for.
            if (event.state === 'idle' && this._state !== 'idle' && !this._isCancelling)
                this._handsFree = false;
            if (event.state === 'idle')
                this._isCancelling = false;
            this._state = event.state;
            this._onState(event.state, this._handsFree);
            break;
        case 'ended':
            this._handsFree = false;
            this._isPrepared = false;
            this._isCancelling = false;
            this._heldBack = [];
            this._state = 'idle';
            this._onState('idle', false);
            break;
        case 'text':
            if (event.id > this._lastDropped)
                this._onText(event.text, Boolean(event.submit));
            this._onDraftEnd(event.id);
            break;
        case 'draft':
            this._lastId = event.id;
            if (event.id > this._lastDropped)
                this._onDraft(event.id, event.text ?? '', Boolean(event.final));
            break;
        case 'dropped':
            this._onDraftEnd(event.id);
            break;
        case 'level':
            this._onLevel(event.level ?? 0);
            break;
        case 'error':
            this._onError(event.message);
            break;
        }
    }

    /**
     * @param {object} event - an event from the engine
     * @returns {boolean} whether it is about the hold that was prepared, and not about earlier ones
     */
    _isAboutHold(event) {
        return ['state', 'level'].includes(event.event) || event.id > (this._lastId ?? 0);
    }
}
