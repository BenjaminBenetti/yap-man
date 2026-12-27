import Adw from 'gi://Adw';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

import {BUS_INTERFACE, BUS_NAME, BUS_PATH} from '../shortcuts/bus.js';

/** A row with the keys of a shortcut. A click on it asks for others. */
export const ShortcutRow = GObject.registerClass(
class YapManShortcutRow extends Adw.ActionRow {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     * @param {object} shortcut - one from the catalog: name, title and subtitle
     */
    _init(settings, {name, title, subtitle}) {
        super._init({title, subtitle, activatable: true});
        this._settings = settings;
        this._name = name;
        this._reset = new Gtk.Button({
            icon_name: 'edit-undo-symbolic', tooltip_text: 'Back to the usual keys',
            valign: Gtk.Align.CENTER, css_classes: ['flat'],
        });
        this._reset.connect('clicked', () => settings.reset(name));
        this._keys = new Adw.ShortcutLabel({disabled_text: 'Off', valign: Gtk.Align.CENTER});
        this.add_suffix(this._reset);
        this.add_suffix(this._keys);
        this.connect('activated', () => this._change());
        const changed = settings.connect(`changed::${name}`, () => this._show());
        this.connect('destroy', () => settings.disconnect(changed));
        this._show();
    }

    /** Shows the keys that it has now. */
    _show() {
        this._keys.accelerator = this._settings.get_strv(this._name)[0] ?? '';
        this._reset.visible = this._settings.get_user_value(this._name) !== null;
    }

    /** Has the extension ask for new keys. */
    _change() {
        Gio.DBus.session.call(BUS_NAME, BUS_PATH, BUS_INTERFACE, 'Change',
            new GLib.Variant('(s)', [this._name]), null, Gio.DBusCallFlags.NONE, -1, null, (bus, result) => {
                try {
                    bus.call_finish(result);
                } catch (error) {
                    // There is nobody to ask while the extension is off.
                    console.warn(`yap-man: ${error.message}`);
                    this.get_root()?.add_toast?.(new Adw.Toast({title: 'Turn Yap Man on first.'}));
                }
            });
    }
});
