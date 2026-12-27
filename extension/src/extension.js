import Meta from 'gi://Meta';
import Shell from 'gi://Shell';

import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {Dictation} from './dictation.js';
import {AppText} from './input/appText.js';
import {isTerminal} from './input/focusedApp.js';
import {HoldKey} from './input/holdKey.js';
import {takeFromLayouts} from './input/shortcut.js';
import {SpaceEraser} from './input/spaceEraser.js';
import {Typist} from './input/typist.js';
import {VirtualKeyboard} from './input/virtualKeyboard.js';
import {DraftView} from './ui/draftView.js';
import {Indicator} from './ui/indicator.js';

const SHORTCUT = 'hands-free-shortcut';

/** Connects the keys, the engine, the text and the top bar. */
export default class YapManExtension extends Extension {
    /** Turns Yap Man on: at login, and when the screen is unlocked. */
    enable() {
        this._settings = this.getSettings();
        this._keyboard = new VirtualKeyboard();
        this._appText = new AppText();
        this._typist = new Typist(this._keyboard, this._appText);
        this._view = new DraftView(this._appText, isTerminal);
        this._indicator = new Indicator(this._settings, `${this.path}/icons/yap-man-symbolic.svg`);
        this._dictation = new Dictation({
            settings: this._settings,
            onText: (text, submit) => this._type(text, submit),
            onDraft: (id, text, isFinal) => this._view.setDraft(id, text, isFinal),
            onDraftEnd: id => this._view.removeDraft(id),
            onLevel: level => this._view.hear(level),
            onState: (state, handsFree) => this._showState(state, handsFree),
            onError: message => Main.notifyError('Yap Man', message),
        });
        this._indicator.connect('hands-free-toggled', (_indicator, on) => this._dictation.setHandsFree(on));
        this._indicator.connect('settings-requested', () => this.openPreferences());
        Main.panel.addToStatusArea(this.uuid, this._indicator);

        takeFromLayouts(this._settings.get_strv(SHORTCUT));
        Main.wm.addKeybinding(SHORTCUT, this._settings, Meta.KeyBindingFlags.IGNORE_AUTOREPEAT,
            Shell.ActionMode.NORMAL, () => this._dictation.toggleHandsFree());
        this._settings.connectObject(
            'changed::hold-to-talk', () => this._watchSpaceBar(),
            'changed::hold-spaces', () => this._watchSpaceBar(), this);
        this._watchSpaceBar();
    }

    /** Turns Yap Man off: at logout, and when the screen locks. */
    disable() {
        this._settings.disconnectObject(this);
        Main.wm.removeKeybinding(SHORTCUT);
        this._holdKey?.disable();
        this._holdKey = null;
        this._dictation.destroy();
        this._dictation = null;
        this._typist.destroy();
        this._typist = null;
        this._view.destroy();
        this._view = null;
        this._appText = null;
        this._keyboard.destroy();
        this._keyboard = null;
        this._indicator.destroy();
        this._indicator = null;
        this._settings = null;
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
        this._view.setWaiting(handsFree && state === 'listening');
    }

    /**
     * @param {string} text - the finished text
     * @param {boolean} submit - whether it was said in hands-free mode
     */
    _type(text, submit) {
        const pressEnter = submit && this._settings.get_boolean('press-enter');
        // The space keeps the next text from sticking to this one.
        this._typist.type(pressEnter ? text : `${text} `, pressEnter);
    }
}
