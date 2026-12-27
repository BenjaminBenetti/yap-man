import Adw from 'gi://Adw';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

import {Account} from './account.js';
import {ModelRows} from './modelRows.js';

/** The part of the settings window about computer control: the account, and the model that talks to you. */
export const ControlGroup = GObject.registerClass(
class YapManControlGroup extends Adw.PreferencesGroup {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     * @param {Function} onModels - called with the models of the account when they are known, and
     *     with none when there is no account
     */
    _init(settings, onModels) {
        super._init({
            title: 'Computer control',
            description: 'Shift+Super+Space turns it on and off. While it is on, an agent does what you say: it sees ' +
                'the screen and uses the mouse and the keyboard. A fast model works best here.',
        });
        this._onModels = onModels;
        this._account = new Account();
        // Messages can hold characters that mean something in markup.
        this._status = new Adw.ActionRow({title: 'ChatGPT account', use_markup: false, subtitle: 'Checking…'});
        this._button = new Gtk.Button({valign: Gtk.Align.CENTER, visible: false});
        this._status.add_suffix(this._button);
        this._rows = new ModelRows(settings, 'agent');
        for (const row of [this._status, ...this._rows.all])
            this.add(row);
        this._button.connect('clicked', () => this._press());
        this.connect('unrealize', () => this._account.cancel());
        this._load();
    }

    /** Shows the models of the account, or that there is none. */
    async _load() {
        let models = [];
        try {
            models = await this._account.loadModels();
            this._show('Signed in', 'Sign out', () => this._signOut());
        } catch (error) {
            const isKnown = error.message.startsWith('sign in');
            this._show(isKnown ? 'Not signed in' : error.message, 'Sign in', () => this._signIn());
        }
        this._rows.offer(models);
        this._onModels(models);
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
