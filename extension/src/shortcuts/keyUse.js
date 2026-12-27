import Gio from 'gi://Gio';
import Meta from 'gi://Meta';

import {titleOf} from './catalog.js';
import {areSameKeys} from './keys.js';

const WINDOW_KEYS = 'org.gnome.desktop.wm.keybindings';
const SWITCH_LAYOUT = ['switch-input-source', 'switch-input-source-backward'];

const MEDIA_KEYS = 'org.gnome.settings-daemon.plugins.media-keys';

/** Where GNOME has its shortcuts. */
const GNOME_KEYS = [
    WINDOW_KEYS,
    'org.gnome.shell.keybindings',
    'org.gnome.mutter.keybindings',
    'org.gnome.mutter.wayland.keybindings',
    MEDIA_KEYS,
];

/**
 * Takes keys away from GNOME's shortcuts for switching keyboard layouts, which are
 * Super+Space and Shift+Super+Space by default. Only one of the two can have them.
 *
 * @param {string[]} keys - the keys that Yap Man needs
 */
export function takeFromLayouts(keys) {
    const settings = new Gio.Settings({schema_id: WINDOW_KEYS});
    for (const name of SWITCH_LAYOUT) {
        const before = settings.get_strv(name);
        const after = before.filter(key => !keys.some(needed => areSameKeys(key, needed)));
        if (after.length < before.length)
            settings.set_strv(name, after);
    }
}

/**
 * Finds out what keys do already.
 *
 * @param {object} keys - the keys, from readKeys
 * @param {Gio.Settings} settings - Yap Man's settings
 * @param {string} except - the shortcut that they are for: that it has them does not count
 * @returns {string|null} what they do, or null if they are free
 */
export function findUse({accelerator, code, state}, settings, except) {
    const own = shortcutsWith(accelerator, settings);
    if (own.includes(except))
        return null;
    if (own.length > 0)
        return titleOf(own[0]) ?? own[0];
    const use = findInGnome(accelerator);
    if (use)
        return use;
    // Other extensions and programs have shortcuts too, without a name that people know.
    return global.display.get_keybinding_action(code, state) === Meta.KeyBindingAction.NONE ? null : 'something else';
}

/**
 * @param {string} accelerator - the keys
 * @returns {string|null} what GNOME uses them for, if it does
 */
function findInGnome(accelerator) {
    for (const id of GNOME_KEYS) {
        const schema = Gio.SettingsSchemaSource.get_default().lookup(id, true);
        if (!schema)
            continue;
        const [name] = shortcutsWith(accelerator, new Gio.Settings({settings_schema: schema}));
        if (name)
            return schema.get_key(name).get_summary() || name;
    }
    return findInCustom(accelerator);
}

/**
 * @param {string} accelerator - the keys
 * @returns {string|null} the name of the shortcut that someone made for them, if any
 */
function findInCustom(accelerator) {
    const source = Gio.SettingsSchemaSource.get_default();
    const custom = source.lookup(`${MEDIA_KEYS}.custom-keybinding`, true);
    if (!source.lookup(MEDIA_KEYS, true)?.has_key('custom-keybindings') || !custom)
        return null;
    for (const path of new Gio.Settings({schema_id: MEDIA_KEYS}).get_strv('custom-keybindings')) {
        const settings = new Gio.Settings({settings_schema: custom, path});
        if (areSameKeys(settings.get_string('binding'), accelerator))
            return settings.get_string('name');
    }
    return null;
}

/**
 * @param {string} accelerator - the keys
 * @param {Gio.Settings} settings - settings with shortcuts among them
 * @returns {string[]} the names of those that have these keys
 */
function shortcutsWith(accelerator, settings) {
    return settings.settings_schema.list_keys().filter(name => {
        const value = settings.get_value(name);
        return value.get_type_string() === 'as' && value.deepUnpack().some(keys => areSameKeys(keys, accelerator));
    });
}
