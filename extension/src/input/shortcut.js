import Gio from 'gi://Gio';

const GNOME_KEYS = 'org.gnome.desktop.wm.keybindings';
const SWITCH_LAYOUT = 'switch-input-source';

/**
 * Takes keys away from GNOME's shortcut for switching keyboard layouts, which is
 * Super+Space by default. Only one of the two can have them.
 *
 * @param {string[]} keys - the keys that Yap Man needs
 */
export function takeFromLayouts(keys) {
    const settings = new Gio.Settings({schema_id: GNOME_KEYS});
    const before = settings.get_strv(SWITCH_LAYOUT);
    const after = before.filter(key => !keys.includes(key));
    if (after.length < before.length)
        settings.set_strv(SWITCH_LAYOUT, after);
}
