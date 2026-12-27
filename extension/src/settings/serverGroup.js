import Adw from 'gi://Adw';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

import {Connection} from './connection.js';

const ICONS = {success: 'object-select-symbolic', error: 'dialog-warning-symbolic'};

/** The part of the settings window about the server: its address, its key, and whether they work. */
export const ServerGroup = GObject.registerClass(
class YapManServerGroup extends Adw.PreferencesGroup {
    /** Creates it with what is saved. */
    _init() {
        super._init({
            title: 'Server',
            description: 'Your yap-man server turns what you say into text and cleans it up. ' +
                'Use an https:// address if it is not on your own network.',
        });
        this._connection = new Connection();
        const {server, key} = this._connection.load();
        this._server = new Adw.EntryRow({title: 'Address', text: server});
        this._key = new Adw.PasswordEntryRow({title: 'API key', text: key});
        this._button = new Gtk.Button({label: 'Save and test', valign: Gtk.Align.CENTER});
        this._button.add_css_class('suggested-action');
        this._icon = new Gtk.Image();
        // Messages can hold characters that mean something in markup.
        this._result = new Adw.ActionRow({use_markup: false, title: server ? 'Saved' : 'Not connected yet'});
        this._result.add_suffix(this._button);
        for (const row of [this._server, this._key, this._result])
            this.add(row);

        this._button.connect('clicked', () => this._saveAndTest());
        for (const row of [this._server, this._key]) {
            row.connect('entry-activated', () => this._saveAndTest());
            row.connect('changed', () => this._show('Not saved yet'));
        }
    }

    /** Saves the address and the key, and shows whether the server lets us in. */
    async _saveAndTest() {
        if (!this._button.sensitive)
            return;
        this._button.sensitive = false;
        this._show('Connecting…');
        try {
            await this._connection.save(this._server.text, this._key.text);
            await this._connection.check();
            this._show('Connected', 'success');
        } catch (error) {
            this._show(error.message, 'error');
        }
        this._button.sensitive = true;
    }

    /**
     * @param {string} text - how it went
     * @param {string} [outcome] - success or error, once it is known
     */
    _show(text, outcome) {
        this._result.title = text.charAt(0).toUpperCase() + text.slice(1);
        if (this._icon.parent)
            this._result.remove(this._icon);
        if (outcome) {
            this._icon.set({icon_name: ICONS[outcome], css_classes: [outcome]});
            this._result.add_prefix(this._icon);
        }
    }
});
