import GLib from 'gi://GLib';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {Agent} from '../agent/agent.js';
import {MouseMonitor} from '../ui/mouseMonitor.js';
import {QuietWatch} from './quietWatch.js';

// How long an answer stays, for it to be read.
const ANSWER_MS = 30000;

// How many words it takes to be noticed while it is out of the way. A noise can sound
// like a word or two at first, so it takes more until a text is finished.
const WORDS_IN_TEXT = 2;
const WORDS_IN_DRAFT = 4;

const IDLE = {state: 'idle'};

/**
 * @param {string} text - what someone said
 * @returns {number} how many words that is
 */
function countWords(text) {
    return text.split(/\s+/).filter(Boolean).length;
}

/**
 * Computer control: while it is on, what is said goes to an agent that uses the
 * computer, and not to the focused app.
 *
 *   turn on ─► listening ─► hear ─► thinking, using... ─► answer ─► listening ─► turn off
 *
 * The agent hands work that takes longer over to another one, the thinker. The sign says
 * below the rest what that one does.
 *
 * The sign makes room for a small mark while there is nothing to show: when nobody is
 * heard, and after a while without a word over a full-screen window. Both are on the
 * monitor with the mouse, and go with it to another one.
 */
export class RemoteControl {
    /**
     * @param {object} options - what it uses, and where to report to
     * @param {Gio.Settings} options.settings - the extension's settings
     * @param {Computer} options.computer - does what the agent asks for
     * @param {Presenter} options.presenter - shows pages that the agent wrote
     * @param {Annotator} options.annotator - shows notes beside things on the screen
     * @param {ControlSign} options.sign - shows what goes on
     * @param {ControlMark} options.mark - shows that it is on, when nothing goes on
     * @param {Function} options.onToggle - called when it was turned on or off
     * @param {Function} options.onNotice - called with something to tell the user while it is off
     * @param {Function} options.onFailure - called when it cannot go on, with a message for
     *     the user and whether the settings can fix it
     */
    constructor({settings, computer, presenter, annotator, sign, mark, onToggle, onNotice, onFailure}) {
        this._computer = computer;
        this._presenter = presenter;
        this._annotator = annotator;
        this._sign = sign;
        this._mark = mark;
        this._onToggle = onToggle;
        this._onNotice = onNotice;
        this._onFailure = onFailure;
        this._isOn = false;
        this._isListening = false;
        this._agentState = IDLE;
        this._thinkerState = IDLE;
        this._answerTimer = 0;
        this._hasAnswer = false;
        this._mouse = new MouseMonitor(() => this._followMouse());
        this._quiet = new QuietWatch(
            () => Main.layoutManager.monitors[this._mouse.index]?.inFullscreen ?? false, () => this._show());
        this._agent = new Agent({
            settings,
            onAct: request => computer.perform(request),
            onPresent: request => {
                // An answer would cover what they are about.
                if (request.panels?.some(({stay}) => !stay))
                    annotator.clear();
                return presenter.present(request);
            },
            onAnnotate: request => annotator.annotate(request),
            onState: state => this._showAgent(state),
            onThinker: state => {
                this._thinkerState = state;
                this._show();
            },
            onSay: text => this._say(text),
            onError: message => this._say(message, true),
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

    /**
     * @returns {boolean} whether it is out of the way until someone clearly talks to it. A
     *     sound may come from what is being watched.
     */
    get isWaitingForWords() {
        return this._isOn && this._isListening && this._isAside();
    }

    /** Turns it on or off. */
    toggle() {
        this.set(!this._isOn);
    }

    /**
     * @param {boolean} on - whether to control the computer. Turning it off stops everything
     *     at once, but the panels that are there to stay do.
     */
    set(on) {
        if (on === this._isOn)
            return;
        this._isOn = on;
        this._dropAnswer();
        this._agentState = IDLE;
        this._thinkerState = IDLE;
        this._isListening = false;
        this._screens = null;
        if (on) {
            this._agent.start();
            this._sign.say('');
            this._sign.setMuted(false);
            this._sign.showBackground(IDLE);
            this._mouse.start();
            this._sign.moveTo(this._mouse.index);
            this._sign.showState('starting');
            this._quiet.start();
        } else {
            this._quiet.stop();
            this._mouse.stop();
            this._agent.stop();
            this._computer.stop();
            this._annotator.stop();
            this._presenter.rest();
            this._sign.dismiss();
            this._mark.dismiss();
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
     * Follows what is being said. Looks at the screens as soon as someone is done talking,
     * because it takes a while until the text is there.
     *
     * @param {string} words - what they said so far
     * @param {boolean} isDone - whether they are done, or go on talking
     */
    follow(words, isDone) {
        if (!this._isOn)
            return;
        if (countWords(words) >= WORDS_IN_DRAFT)
            this._comeBack();
        if (!isDone)
            this._screens = null;
        else
            this._screens ??= this._look();
    }

    /**
     * @param {string} text - what the user said
     */
    async hear(text) {
        if (this.isWaitingForWords && countWords(text) < WORDS_IN_TEXT)
            return;
        this._dropAnswer();
        this._quiet.touch();
        this._show();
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
        if (!this._isOn || isListening === this._isListening)
            return;
        this._isListening = isListening;
        this._quiet.touch();
        // Someone who mutes it wants less to look at. The next answer shows again.
        if (!isListening && this._agentState.state === 'idle')
            this._dropAnswer();
        this._show();
    }

    /** Stops everything. */
    destroy() {
        this._stopTimer();
        this._quiet.stop();
        this._mouse.stop();
        this._isOn = false;
        this._agent.stop();
    }

    /**
     * @returns {Promise<object|undefined>} what is on the screens; nothing if that did not work, as
     *     the agent can still look for itself
     */
    async _look() {
        try {
            const {text, pictures} = await this._computer.lookAround();
            return {text: [text, this._presenter.describe()].filter(Boolean).join('\n'), pictures};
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
        this._quiet.touch();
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
     * @param {boolean} [isError] - whether it is about something that went wrong
     */
    _say(text, isError = false) {
        this._sign.say(text, isError);
        this._hasAnswer = text !== '';
        // It can also say something while it does nothing.
        if (this._agentState.state === 'idle') {
            this._startTimer();
            this._show();
        }
    }

    /** Has the answer go the next time that something is shown, or fade away with the sign. */
    _dropAnswer() {
        this._stopTimer();
        this._hasAnswer = false;
    }

    /**
     * @returns {boolean} whether there is nothing to show but that it is on. Work in the
     *     background is something to show, but not worth being in the way of a video
     */
    _isAside() {
        if (this._agentState.state !== 'idle' || this._hasAnswer)
            return false;
        return this._quiet.isQuiet || !this._isListening && this._thinkerState.state === 'idle';
    }

    /** Shows the whole sign for a while longer, or again, as someone talks to it. */
    _comeBack() {
        const wasQuiet = this._quiet.isQuiet;
        this._quiet.touch();
        if (wasQuiet)
            this._show();
    }

    /** Has what is shown go to the monitor with the mouse. */
    _followMouse() {
        this._sign.moveTo(this._mouse.index);
        this._mark.moveTo(this._mouse.index);
        this._quiet.follow();
    }

    /** Shows what the agent does, or if it does nothing, whether it listens. */
    _show() {
        if (this._isAside()) {
            this._sign.dismiss(true);
            this._mark.appear(this._mouse.index, !this._isListening);
            return;
        }
        this._mark.dismiss();
        if (!this._hasAnswer)
            this._sign.say('');
        const {state, tool, label} = this._agentState;
        this._sign.setMuted(!this._isListening);
        this._sign.showBackground(this._thinkerState);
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
            this._dropAnswer();
            this._show();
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
