import {ProgramProcess, yapMan} from '../engine/programProcess.js';
import {runProgram} from '../engine/runProgram.js';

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
     * @param {Function} options.onPresent - called with a page to show, or none to close it; returns a
     *     promise of what came of it
     * @param {Function} options.onAnnotate - like onPresent, for notes beside things on the screen
     * @param {Function} options.onState - called with what it is doing: state, tool and label
     * @param {Function} options.onSay - called with all of what it is saying, so far
     * @param {Function} options.onError - called with a message for the user
     * @param {Function} options.onEnd - called when it cannot go on, with a message for the
     *     user and whether the settings can fix it
     */
    constructor({settings, onAct, onPresent, onAnnotate, onState, onSay, onError, onEnd}) {
        this._settings = settings;
        this._onAct = onAct;
        this._onPresent = onPresent;
        this._onAnnotate = onAnnotate;
        this._onState = onState;
        this._onSay = onSay;
        this._onError = onError;
        this._onEnd = onEnd;
        this._process = new ProgramProcess(yapMan('agent', 'run'), event => this._handle(event));
    }

    /** Gets ready, and goes on with the last conversation. */
    start() {
        this._process.start();
    }

    /**
     * @param {string} text - what the user said. It counts at once, also during other work.
     * @param {object} [screens] - what was on the monitors then: text and pictures
     */
    prompt(text, screens) {
        this._process.send({
            command: 'prompt',
            text,
            screens,
            model: this._settings.get_string('agent-model'),
            effort: this._settings.get_string('agent-effort'),
            speed: this._settings.get_string('agent-speed'),
            shell: this._settings.get_boolean('agent-shell') ? 'on' : 'off',
        });
    }

    /**
     * Drops what it is doing, and begins a new conversation. If it is not running, it does
     * so the next time.
     */
    async startOver() {
        if (this._process.isRunning)
            this._process.send({command: 'new'});
        else
            await runProgram(['agent', 'new']);
    }

    /** Ends it. The next time, it still knows what was said. */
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
            this._do(event, this._onAct);
            break;
        case 'present':
            this._do(event, this._onPresent);
            break;
        case 'annotate':
            this._do(event, this._onAnnotate);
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
     * Has something done on the screen, and tells the agent what came of it.
     *
     * @param {object} event - the event that asks for it
     * @param {Function} act - does it
     */
    async _do({id, request}, act) {
        let result;
        try {
            result = await act(request);
        } catch (error) {
            console.error('yap-man: what the agent asked for failed', error);
            result = {error: error.message};
        }
        // Nothing to tell if it was stopped meanwhile.
        if (result)
            this._process.send({command: 'done', id, result});
    }
}
