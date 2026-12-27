import Adw from 'gi://Adw';
import Gio from 'gi://Gio';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

import {Account} from './account.js';
import {ChoiceRow} from './choiceRow.js';

/** The part of the settings window about computer control: the account, the model and what it may use. */
export const ControlGroup = GObject.registerClass(
class YapManControlGroup extends Adw.PreferencesGroup {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     */
    _init(settings) {
        super._init({
            title: 'Computer control',
            description: 'Shift+Super+Space turns it on and off. While it is on, an agent does what you say: it sees ' +
                'the screen, uses the mouse and the keyboard, and reads and writes files.',
        });
        this._account = new Account();
        // Messages can hold characters that mean something in markup.
        this._status = new Adw.ActionRow({title: 'ChatGPT account', use_markup: false, subtitle: 'Checking…'});
        this._button = new Gtk.Button({valign: Gtk.Align.CENTER, visible: false});
        this._status.add_suffix(this._button);
        this._model = new ChoiceRow(settings, 'agent-model', {title: 'Model'});
        this._effort = new ChoiceRow(settings, 'agent-effort', {
            title: 'Effort', subtitle: 'How hard it thinks. Less is faster.',
        });
        this._speed = new ChoiceRow(settings, 'agent-speed', {
            title: 'Speed', subtitle: 'Faster uses up more of what your plan has. Not every model has every speed.',
        });
        this._shell = new Adw.SwitchRow({
            title: 'Shell', subtitle: 'It can run commands. Counts from the next thing you say.',
        });
        settings.bind('agent-shell', this._shell, 'active', Gio.SettingsBindFlags.DEFAULT);
        for (const row of [this._status, this._model, this._effort, this._speed, this._shell])
            this.add(row);
        this._model.connect('notify::selected', () => this._offerForModel());
        this._button.connect('clicked', () => this._press());
        this.connect('unrealize', () => this._account.cancel());
        this._load();
    }

    /** Shows the models of the account, or that there is none. */
    async _load() {
        try {
            this._models = await this._account.loadModels();
            this._show('Signed in', 'Sign out', () => this._signOut());
        } catch (error) {
            this._models = [];
            const isKnown = error.message.startsWith('sign in');
            this._show(isKnown ? 'Not signed in' : error.message, 'Sign in', () => this._signIn());
        }
        this._model.offer(this._models);
        this._offerForModel();
    }

    /** Offers what the chosen model can do. */
    _offerForModel() {
        const model = this._models[this._model.selected];
        this._effort.offer(model?.efforts ?? [], model?.effort);
        this._speed.offer(model?.speeds ?? []);
    }

    /** Has the user sign in, and shows what they can choose from then. */
    async _signIn() {
        this._show('Sign in with ChatGPT in your browser. The first time, this starts with a download.',
            'Cancel', () => this._account.cancel());
        try {
            await this._account.signIn();
        } catch (error) {
            this._show(error.message, 'Sign in', () => this._signIn());
            return;
        }
        this._status.subtitle = 'Signed in. Loading the models…';
        await this._load();
    }

    /** Forgets the account. */
    async _signOut() {
        try {
            await this._account.signOut();
        } catch (error) {
            this._status.subtitle = error.message;
            return;
        }
        await this._load();
    }

    /**
     * @param {string} status - how things are
     * @param {string} label - what the button says
     * @param {Function} press - what the button does
     */
    _show(status, label, press) {
        this._status.subtitle = status.charAt(0).toUpperCase() + status.slice(1);
        this._button.label = label;
        this._button.visible = true;
        this._press = press;
    }
});
