import Gio from 'gi://Gio';
import Meta from 'gi://Meta';
import Shell from 'gi://Shell';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {BUS_PATH, BUS_XML} from './bus.js';
import {titleOf} from './catalog.js';
import {findUse, takeFromLayouts} from './keyUse.js';
import {whyNot} from './keys.js';
import {ShortcutDialog} from './shortcutDialog.js';

/** The shortcuts, and how the settings window has their keys changed. */
export class Shortcuts {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     */
    constructor(settings) {
        this._settings = settings;
        this._names = [];
        this._dialog = null;
        this._bus = Gio.DBusExportedObject.wrapJSObject(BUS_XML, {Change: name => this._change(name)});
        this._bus.export(Gio.DBus.session, BUS_PATH);
    }

    /**
     * Adds a shortcut. GNOME itself follows changes of its keys.
     *
     * @param {string} name - the setting with the keys
     * @param {Function} act - what they do
     */
    add(name, act) {
        const take = () => takeFromLayouts(this._settings.get_strv(name));
        take();
        this._settings.connectObject(`changed::${name}`, take, this);
        Main.wm.addKeybinding(name, this._settings, Meta.KeyBindingFlags.IGNORE_AUTOREPEAT,
            Shell.ActionMode.NORMAL, act);
        this._names.push(name);
    }

    /** Removes all of them. */
    destroy() {
        this._bus.unexport();
        this._dialog?.destroy();
        this._settings.disconnectObject(this);
        this._names.splice(0).forEach(name => Main.wm.removeKeybinding(name));
    }

    /**
     * Asks for new keys, unless it does already.
     *
     * @param {string} name - the setting with the keys
     */
    _change(name) {
        if (this._dialog || !this._names.includes(name))
            return;
        this._dialog = new ShortcutDialog({
            title: titleOf(name),
            current: this._settings.get_strv(name),
            refuse: keys => whyNot(keys) ?? this._whoHas(keys, name),
            onChosen: keys => this._settings.set_strv(name, keys),
        });
        this._dialog.connect('destroy', () => (this._dialog = null));
        // It may not get the keyboard, such as while a menu is open.
        if (!this._dialog.open())
            this._dialog.destroy();
    }

    /**
     * @param {object} keys - keys from readKeys
     * @param {string} name - the shortcut that they are for
     * @returns {string|null} that something else has them, or null
     */
    _whoHas(keys, name) {
        const use = findUse(keys, this._settings, name);
        return use && `already used for “${use}”. Press other keys.`;
    }
}
