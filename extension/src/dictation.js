import {EngineProcess} from './engine/engineProcess.js';

/**
 * Keeps track of what is being dictated and how, and passes finished text on.
 *
 *   hold:        prepareHold ─► startHold ─► listening ─► finishHold ─► working ─► onText
 *                            └► giveUpHold
 *   hands-free:  toggleHandsFree ─► listening ─► onText, onText... ─► toggleHandsFree
 */
export class Dictation {
    /**
     * @param {object} options - where to report to
     * @param {Gio.Settings} options.settings - the extension's settings
     * @param {Function} options.onText - called with a text and whether to press Enter
     * @param {Function} options.onDraft - called with the number of something that is being
     *     said, the words so far, and whether nothing more will be said
     * @param {Function} options.onDraftEnd - called with that number when its draft is done with
     * @param {Function} options.onLevel - called with how loud it is, from 0 to 1
     * @param {Function} options.onState - called with the state and whether hands-free is on
     * @param {Function} options.onError - called with a message for the user
     */
    constructor({settings, onText, onDraft, onDraftEnd, onLevel, onState, onError}) {
        this._settings = settings;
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
        this._engine = new EngineProcess(event => this._handle(event));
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
     * @param {boolean} on - whether to listen without a key being held
     */
    setHandsFree(on) {
        if (on === this._handsFree)
            return;
        this.giveUpHold();
        this._handsFree = on;
        if (on)
            this._start('hands-free');
        else
            this._engine.send({command: 'stop'});
        this._onState(this._state, on);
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
        this._engine.send({command: 'start', mode, style: this._settings.get_string('wording')});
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
            if (event.state === 'idle' && this._state !== 'idle')
                this._handsFree = false;
            this._state = event.state;
            this._onState(event.state, this._handsFree);
            break;
        case 'ended':
            this._handsFree = false;
            this._isPrepared = false;
            this._heldBack = [];
            this._state = 'idle';
            this._onState('idle', false);
            break;
        case 'text':
            this._onText(event.text, Boolean(event.submit));
            this._onDraftEnd(event.id);
            break;
        case 'draft':
            this._lastId = event.id;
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
