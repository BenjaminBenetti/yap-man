import {EngineProcess} from './engine/engineProcess.js';

/**
 * Keeps track of what is being dictated and how, and passes finished text on.
 *
 *   hold:        startHold ─► listening ─► finishHold ─► working ─► onText
 *   hands-free:  toggleHandsFree ─► listening ─► onText, onText... ─► toggleHandsFree
 */
export class Dictation {
    /**
     * @param {object} options - where to report to
     * @param {Gio.Settings} options.settings - the extension's settings
     * @param {Function} options.onText - called with a text and whether to press Enter
     * @param {Function} options.onState - called with the state and whether hands-free is on
     * @param {Function} options.onError - called with a message for the user
     */
    constructor({settings, onText, onState, onError}) {
        this._settings = settings;
        this._onText = onText;
        this._onState = onState;
        this._onError = onError;
        this._handsFree = false;
        this._engine = new EngineProcess(event => this._handle(event));
    }

    /** Starts listening until finishHold. Does nothing in hands-free mode, which already listens. */
    startHold() {
        if (!this._handsFree)
            this._start('hold');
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
        this._handsFree = on;
        if (on)
            this._start('hands-free');
        else
            this._engine.send({command: 'stop'});
        this._onState(this._state ?? 'idle', on);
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
        this._engine.send({command: 'start', mode, raw: !this._settings.get_boolean('tidy')});
    }

    /**
     * @param {object} event - an event from the engine
     */
    _handle(event) {
        switch (event.event) {
        case 'state':
            this._state = event.state;
            if (event.state === 'idle')
                this._handsFree = false;
            this._onState(event.state, this._handsFree);
            break;
        case 'text':
            this._onText(event.text, Boolean(event.submit));
            break;
        case 'error':
            this._onError(event.message);
            break;
        }
    }
}
