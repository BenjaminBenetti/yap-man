import St from 'gi://St';

import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {Annotator} from './annotate/annotator.js';
import {Computer} from './computer/computer.js';
import {Screen} from './computer/screen.js';
import {RemoteControl} from './control/remoteControl.js';
import {Dictation} from './dictation.js';
import {EditMode} from './edit/editMode.js';
import {AppText} from './input/appText.js';
import {Clipboard} from './input/clipboard.js';
import {isTerminal} from './input/focusedApp.js';
import {HoldKey} from './input/holdKey.js';
import {SpaceEraser} from './input/spaceEraser.js';
import {TextBox} from './input/textBox.js';
import {Typist} from './input/typist.js';
import {VirtualKeyboard} from './input/virtualKeyboard.js';
import {Presenter} from './present/presenter.js';
import {Shortcuts} from './shortcuts/shortcuts.js';
import {SoundOutput} from './sound/soundOutput.js';
import {ShellStyle} from './theme/shellStyle.js';
import {theme} from './theme/theme.js';
import {ControlMark} from './ui/controlMark.js';
import {ControlSign} from './ui/controlSign.js';
import {DraftView} from './ui/draftView.js';
import {Flight} from './ui/flight.js';
import {Indicator} from './ui/indicator.js';
import {Overlay} from './ui/overlay.js';
import {Ripple} from './ui/ripple.js';

/** Connects the keys, the engine, the text and the top bar. */
export default class YapManExtension extends Extension {
    /** Turns Yap Man on: at login, and when the screen is unlocked. */
    enable() {
        this._settings = this.getSettings();
        theme.follow(this._settings);
        this._style = new ShellStyle();
        this._keyboard = new VirtualKeyboard();
        this._appText = new AppText();
        this._clipboard = new Clipboard();
        const selection = new Clipboard(St.ClipboardType.PRIMARY);
        this._typist = new Typist(this._keyboard, this._appText, this._clipboard, selection);
        this._overlay = new Overlay();
        this._view = new DraftView(this._appText, this._overlay);
        this._indicator = new Indicator(this._settings, `${this.path}/icons/yap-man-symbolic.svg`);
        this._soundOutput = new SoundOutput(() => this._dictation.followCancelEcho());
        this._dictation = new Dictation({
            // The agent needs no clean text, and has it sooner without.
            getWording: handsFree => this._isForAgent(handsFree) ? 'as-said' : this._settings.get_string('wording'),
            getPace: () => this._settings.get_double('pace'),
            getCancelEcho: handsFree => !this._soundOutput.isHeadphones &&
                this._settings.get_boolean(handsFree ? 'cancel-echo' : 'cancel-echo-hold'),
            onText: (text, handsFree) => this._take(text, handsFree),
            onDraft: (id, text, isFinal, handsFree) => this._showDraft(id, text, isFinal, handsFree),
            onDraftEnd: id => this._view.removeDraft(id),
            onEdited: text => this._editMode.finish(text),
            onEditFailed: () => this._editMode.fail(),
            onLevel: level => this._view.hear(level),
            onState: (state, handsFree) => this._showState(state, handsFree),
            onError: message => Main.notifyError('Yap Man', message),
        });
        this._enableEditing();
        this._enableControl();
        this._indicator.connect('hands-free-toggled', (_indicator, on) => {
            // It also says so when showState turned the switch.
            if (on === this._dictation.isHandsFree)
                return;
            this._editMode.stop();
            this._dictation.setHandsFree(on);
        });
        this._indicator.connect('control-toggled', (_indicator, on) => this._control.set(on));
        this._indicator.connect('conversation-requested', () => this._control.startOver());
        this._indicator.connect('settings-requested', () => this.openPreferences());
        Main.panel.addToStatusArea(this.uuid, this._indicator);

        this._shortcuts = new Shortcuts(this._settings);
        this._shortcuts.add('hands-free-shortcut', () => this._toggleHandsFree());
        this._shortcuts.add('control-shortcut', () => this._control.toggle());
        this._shortcuts.add('edit-shortcut', () => this._toggleEdit());
        this._settings.connectObject(
            'changed::pace', () => this._dictation.followPace(),
            'changed::cancel-echo', () => this._dictation.followCancelEcho(),
            'changed::hold-to-talk', () => this._watchSpaceBar(),
            'changed::hold-spaces', () => this._watchSpaceBar(), this);
        this._watchSpaceBar();
    }

    /** Turns Yap Man off: at logout, and when the screen locks. */
    disable() {
        this._settings.disconnectObject(this);
        this._shortcuts.destroy();
        this._shortcuts = null;
        this._holdKey?.disable();
        this._holdKey = null;
        this._control.destroy();
        this._control = null;
        this._annotator.destroy();
        this._annotator = null;
        this._presenter.destroy();
        this._presenter = null;
        this._computer.destroy();
        this._computer = null;
        this._ripple.destroy();
        this._ripple = null;
        this._sign.destroy();
        this._sign = null;
        this._mark.destroy();
        this._mark = null;
        this._editMode.destroy();
        this._editMode = null;
        this._textBox.destroy();
        this._textBox = null;
        this._flight.destroy();
        this._flight = null;
        this._soundOutput.destroy();
        this._soundOutput = null;
        this._dictation.destroy();
        this._dictation = null;
        this._typist.destroy();
        this._typist = null;
        this._view.destroy();
        this._view = null;
        this._overlay.destroy();
        this._overlay = null;
        this._appText = null;
        this._clipboard = null;
        this._keyboard.destroy();
        this._keyboard = null;
        this._indicator.destroy();
        this._indicator = null;
        this._style.destroy();
        this._style = null;
        theme.unfollow(this._settings);
        this._settings = null;
    }

    /** Prepares editing texts by voice. */
    _enableEditing() {
        this._flight = new Flight(this._overlay);
        this._textBox = new TextBox(this._keyboard, this._clipboard);
        this._editMode = new EditMode({
            dictation: this._dictation,
            textBox: this._textBox,
            clipboard: this._clipboard,
            typist: this._typist,
            appText: this._appText,
            view: this._view,
            flight: this._flight,
            isTerminal,
            onNotice: message => Main.notify('Yap Man', message),
        });
    }

    /** Prepares computer control, which stays off for now. */
    _enableControl() {
        const logos = ['yap-man-symbolic', 'yap-man-muted-symbolic'].map(name => `${this.path}/icons/${name}.svg`);
        this._sign = new ControlSign(this._overlay, ...logos);
        this._mark = new ControlMark(this._overlay, ...logos);
        this._ripple = new Ripple(this._overlay);
        const screen = new Screen(this._overlay.actor);
        this._computer = new Computer({
            keyboard: this._keyboard,
            typist: this._typist,
            screen,
            onPress: place => this._ripple.show(place),
        });
        const viewer = `${this.path}/present/viewer.js`;
        this._presenter = new Presenter(viewer, {
            isAgent: event => this._computer.isMine(event),
            mayRun: () => this._settings.get_boolean('agent-shell'),
        });
        this._annotator = new Annotator(viewer, (thing, monitor) => screen.toArea(thing, monitor));
        this._control = new RemoteControl({
            settings: this._settings,
            computer: this._computer,
            presenter: this._presenter,
            annotator: this._annotator,
            sign: this._sign,
            mark: this._mark,
            onToggle: on => {
                // What was being said was for whoever listened before.
                this._editMode.stop();
                this._dictation.cancel();
                this._dictation.setHandsFree(on);
                this._indicator.showControl(on);
            },
            onNotice: message => Main.notify('Yap Man', message),
            onFailure: (message, needsSettings) => {
                Main.notifyError('Yap Man', message);
                if (needsSettings)
                    this.openPreferences();
            },
        });
    }

    /** Turns hands-free mode on or off. During an edit it is only suspended. */
    _toggleHandsFree() {
        const wasOn = this._editMode.stop() || this._dictation.isHandsFree;
        this._dictation.setHandsFree(!wasOn);
    }

    /** Starts or cancels an edit. The agent edits texts itself. */
    _toggleEdit() {
        if (this._control.isOn)
            Main.notify('Yap Man', 'Tell the computer what to change, or turn computer control off first.');
        else
            this._editMode.toggle();
    }

    /** Watches the space bar, or stops watching it, as the settings say. */
    _watchSpaceBar() {
        this._holdKey?.disable();
        this._holdKey = null;
        if (!this._settings.get_boolean('hold-to-talk'))
            return;
        this._holdKey = new HoldKey({
            spaces: this._settings.get_uint('hold-spaces'),
            eraser: new SpaceEraser(this._keyboard, this._appText),
            onPrepare: () => this._dictation.prepareHold(),
            onGiveUp: () => this._dictation.giveUpHold(),
            onHold: () => {
                this._view.pause(SpaceEraser.DURATION_MS);
                this._dictation.startHold();
            },
            onRelease: () => this._dictation.finishHold(),
        });
        this._holdKey.enable();
    }

    /**
     * @param {string} state - idle, listening or working
     * @param {boolean} handsFree - whether hands-free mode is on
     */
    _showState(state, handsFree) {
        this._indicator.showState(state, handsFree);
        if (state === 'idle')
            this._view.clear();
        this._view.setWaiting(handsFree && state === 'listening' && !this._isForAgent(handsFree));
        this._control.setListening(handsFree);
        this._editMode.follow(state);
    }

    /**
     * What is said with the space bar held always goes into the focused app.
     *
     * @param {boolean} handsFree - whether something is said in hands-free mode
     * @returns {boolean} whether it is for the agent, and not for the focused app
     */
    _isForAgent(handsFree) {
        return handsFree && this._control.isOn;
    }

    /**
     * @param {number} id - which thing that is said
     * @param {string} text - the words so far
     * @param {boolean} isFinal - whether nothing more will be said
     * @param {boolean} handsFree - whether it is said in hands-free mode
     */
    _showDraft(id, text, isFinal, handsFree) {
        const isForAgent = this._isForAgent(handsFree);
        if (isForAgent) {
            this._control.follow(text, isFinal);
            if (this._control.isWaitingForWords)
                return;
        }
        this._view.setDraft(id, text, isFinal, isForAgent);
    }

    /**
     * Hands a text to whom it is for: the agent, or the focused app.
     *
     * @param {string} text - the finished text
     * @param {boolean} handsFree - whether it was said in hands-free mode
     */
    _take(text, handsFree) {
        if (this._isForAgent(handsFree))
            this._control.hear(text);
        else
            this._type(text, handsFree);
    }

    /**
     * @param {string} text - the finished text
     * @param {boolean} handsFree - whether it was said in hands-free mode
     */
    _type(text, handsFree) {
        const pressEnter = handsFree && this._settings.get_boolean('press-enter');
        // The space keeps the next text from sticking to this one.
        this._typist.type(pressEnter ? text : `${text} `, pressEnter);
    }
}
