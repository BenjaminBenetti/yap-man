import Adw from 'gi://Adw';
import GObject from 'gi://GObject';

import {SHORTCUTS} from '../shortcuts/catalog.js';
import {ShortcutRow} from './shortcutRow.js';

/** The part of the settings window about shortcuts. */
export const ShortcutGroup = GObject.registerClass(
class YapManShortcutGroup extends Adw.PreferencesGroup {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     */
    _init(settings) {
        super._init({title: 'Shortcuts', description: 'Click one to give it other keys.'});
        for (const shortcut of SHORTCUTS)
            this.add(new ShortcutRow(settings, shortcut));
    }
});
