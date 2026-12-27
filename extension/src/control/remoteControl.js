import GLib from 'gi://GLib';

import {Agent} from '../agent/agent.js';

// How long an answer stays, for it to be read.
const ANSWER_MS = 30000;

/**
 * Computer control: while it is on, what is said goes to an agent that uses the
 * computer, and not to the focused app.
 *
 *   turn on ─► listening ─► hear ─► thinking, using... ─► answer ─► listening ─► turn off
 */
export class RemoteControl {
    /**
     * @param {object} options - what it uses, and where to report to
     * @param {Gio.Settings} options.settings - the extension's settings
     * @param {Computer} options.computer - does what the agent asks for
     * @param {Presenter} options.presenter - shows pages that the agent wrote
     * @param {Annotator} options.annotator - shows notes beside things on the screen
     * @param {ControlSign} options.sign - shows what goes on
     * @param {Function} options.onToggle - called when it was turned on or off
     * @param {Function} options.onNotice - called with something to tell the user while it is off
     * @param {Function} options.onFailure - called when it cannot go on, with a message for
     *     the user and whether the settings can fix it
     */
    constructor({settings, computer, presenter, annotator, sign, onToggle, onNotice, onFailure}) {
        this._computer = computer;
        this._presenter = presenter;
        this._annotator = annotator;
        this._sign = sign;
        this._onToggle = onToggle;
        this._onNotice = onNotice;
        this._onFailure = onFailure;
        this._isOn = false;
        this._isListening = false;
        this._agentState = {state: 'idle'};
        this._answerTimer = 0;
        this._agent = new Agent({
            settings,
            onAct: request => computer.perform(request),
            onPresent: page => {
                // The page would cover what they are about.
                if (page.html)
                    annotator.clear();
                return presenter.present(page);
            },
            onAnnotate: request => annotator.annotate(request),
            onState: state => this._showAgent(state),
            onSay: text => this._say(text),
            onError: message => this._sign.say(message, true),
            onEnd: (message, needsSettings) => {
                this.set(false);
                this._onFailure(message, needsSettings);
            },
        });
    }

    /**
     * @returns {boolean} whether it is on
     */
    get isOn() {
        return this._isOn;
    }

    /** Turns it on or off. */
    toggle() {
        this.set(!this._isOn);
    }

    /**
     * @param {boolean} on - whether to control the computer. Turning it off stops everything
     *     at once.
     */
    set(on) {
        if (on === this._isOn)
            return;
        this._isOn = on;
        this._stopTimer();
        this._agentState = {state: 'idle'};
        this._screens = null;
        if (on) {
            this._agent.start();
            this._sign.say('');
            this._sign.setMuted(false);
            this._sign.showState('starting');
        } else {
            this._agent.stop();
            this._computer.stop();
            this._annotator.stop();
            this._presenter.stop();
            this._sign.dismiss();
        }
        this._onToggle(on);
    }

    /** Begins a new conversation. Otherwise the last one goes on, also after turning it off and on. */
    async startOver() {
        try {
            await this._agent.startOver();
            if (!this._isOn)
                this._onNotice('Computer control starts a new conversation the next time you turn it on.');
        } catch (error) {
            this._onFailure(error.message, false);
        }
    }

    /**
     * Looks at the screens as soon as someone is done talking, because it takes a
     * while until the text is there.
     *
     * @param {boolean} isDone - whether they are, or go on talking
     */
    expect(isDone) {
        if (!this._isOn)
            return;
        if (!isDone)
            this._screens = null;
        else
            this._screens ??= this._look();
    }

    /**
     * @param {string} text - what the user said
     */
    async hear(text) {
        this._stopTimer();
        this._sign.say('');
        const looking = this._screens ?? this._look();
        this._screens = null;
        const screens = await looking;
        if (!this._isOn)
            return;
        // While it works, it may be about to use a place in the picture before.
        if (this._agentState.state === 'idle')
            this._computer.startOver();
        this._agent.prompt(text, screens);
    }

    /**
     * @param {boolean} isListening - whether anything that is said is heard
     */
    setListening(isListening) {
        const isMuting = this._isListening && !isListening;
        this._isListening = isListening;
        if (!this._isOn)
            return;
        // Someone who mutes it wants less to look at. The next answer shows again.
        if (isMuting && this._agentState.state === 'idle') {
            this._stopTimer();
            this._sign.say('');
        }
        this._show();
    }

    /** Stops everything. */
    destroy() {
        this._stopTimer();
        this._isOn = false;
        this._agent.stop();
    }

    /**
     * @returns {Promise<object|undefined>} what is on the screens; nothing if that did not work, as
     *     the agent can still look for itself
     */
    async _look() {
        try {
            return await this._computer.lookAround();
        } catch (error) {
            console.error('yap-man: looking at the screens failed', error);
            return undefined;
        }
    }

    // ===========================================
    // What the agent does
    // ===========================================

    /**
     * @param {object} state - what it is doing: state, tool and label
     */
    _showAgent(state) {
        this._agentState = state;
        this._stopTimer();
        // What was still to do on the screen was for something that is over.
        if (state.state === 'idle') {
            this._computer.stop();
            this._startTimer();
        }
        this._show();
    }

    /**
     * @param {string} text - what the agent says
     */
    _say(text) {
        this._sign.say(text);
        // It can also say something while it does nothing.
        if (this._agentState.state === 'idle')
            this._startTimer();
    }

    /** Shows what the agent does, or if it does nothing, whether it listens. */
    _show() {
        const {state, tool, label} = this._agentState;
        this._sign.setMuted(!this._isListening);
        if (state === 'idle')
            this._sign.showState(this._isListening ? 'listening' : 'muted');
        else
            this._sign.showState(state, tool, label);
    }

    /** Has the answer go after a while. */
    _startTimer() {
        this._stopTimer();
        this._answerTimer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, ANSWER_MS, () => {
            this._answerTimer = 0;
            this._sign.say('');
            return GLib.SOURCE_REMOVE;
        });
    }

    /** Forgets the time until the answer goes. */
    _stopTimer() {
        if (this._answerTimer)
            GLib.source_remove(this._answerTimer);
        this._answerTimer = 0;
    }
}
