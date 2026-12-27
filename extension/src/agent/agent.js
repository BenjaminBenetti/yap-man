import {ProgramProcess} from '../engine/programProcess.js';

/**
 * The agent that controls the computer: it is told what to do, and has it done.
 *
 *   prompt ─► agent ─► onAct ─► agent ─► onSay, onState(idle)
 */
export class Agent {
    /**
     * @param {object} options - its settings, and where to report to
     * @param {Gio.Settings} options.settings - the extension's settings
     * @param {Function} options.onAct - called with what to do on the screen; returns a
     *     promise of what came of it
     * @param {Function} options.onState - called with what it is doing: state, tool and label
     * @param {Function} options.onSay - called with all of what it is saying, so far
     * @param {Function} options.onError - called with a message for the user
     * @param {Function} options.onEnd - called when it cannot go on, with a message for the
     *     user and whether the settings can fix it
     */
    constructor({settings, onAct, onState, onSay, onError, onEnd}) {
        this._settings = settings;
        this._onAct = onAct;
        this._onState = onState;
        this._onSay = onSay;
        this._onError = onError;
        this._onEnd = onEnd;
        this._process = new ProgramProcess(['agent', 'run'], event => this._handle(event));
    }

    /** Gets ready, with nothing said yet. */
    start() {
        this._process.start();
    }

    /**
     * @param {string} text - what the user said. It counts at once, also during other work.
     */
    prompt(text) {
        this._process.send({
            command: 'prompt',
            text,
            model: this._settings.get_string('agent-model'),
            effort: this._settings.get_string('agent-effort'),
            speed: this._settings.get_string('agent-speed'),
        });
    }

    /** Ends it, and forgets what was said. */
    stop() {
        this._process.stop();
    }

    /**
     * @param {object} event - an event from the agent
     */
    _handle(event) {
        switch (event.event) {
        case 'state':
            this._onState(event);
            break;
        case 'say':
            this._onSay(event.text);
            break;
        case 'act':
            this._act(event);
            break;
        case 'error':
            // An error to do with the setup is the last thing it says.
            this._failure = event;
            this._onError(event.message);
            break;
        case 'ended':
            this._onEnd(this._failure?.message ?? 'Computer control ended by itself.', Boolean(this._failure?.setUp));
            this._failure = null;
            break;
        }
    }

    /**
     * Does something on the screen, and tells the agent what came of it.
     *
     * @param {object} event - the act event
     */
    async _act({id, request}) {
        let result;
        try {
            result = await this._onAct(request);
        } catch (error) {
            console.error('yap-man: controlling the computer failed', error);
            result = {error: error.message};
        }
        // Nothing to tell if it was stopped meanwhile.
        if (result)
            this._process.send({command: 'done', id, result});
    }
}
