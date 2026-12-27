import Gio from 'gi://Gio';

const GNOME_KEYS = 'org.gnome.desktop.wm.keybindings';
const SWITCH_LAYOUT = ['switch-input-source', 'switch-input-source-backward'];

/**
 * Takes keys away from GNOME's shortcuts for switching keyboard layouts, which are
 * Super+Space and Shift+Super+Space by default. Only one of the two can have them.
 *
 * @param {string[]} keys - the keys that Yap Man needs
 */
export function takeFromLayouts(keys) {
    const settings = new Gio.Settings({schema_id: GNOME_KEYS});
    for (const name of SWITCH_LAYOUT) {
        const before = settings.get_strv(name);
        const after = before.filter(key => !keys.includes(key));
        if (after.length < before.length)
            settings.set_strv(name, after);
    }
}
