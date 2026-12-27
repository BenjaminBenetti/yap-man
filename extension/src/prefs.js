import Adw from 'gi://Adw';

import {ExtensionPreferences} from 'resource:///org/gnome/Shell/Extensions/js/extensions/prefs.js';

import {ControlGroup} from './settings/controlGroup.js';
import {ServerGroup} from './settings/serverGroup.js';
import {SpaceBarGroup} from './settings/spaceBarGroup.js';

/** The settings window. GNOME runs it as a program of its own, apart from the extension. */
export default class YapManPreferences extends ExtensionPreferences {
    /**
     * @param {Adw.PreferencesWindow} window - the empty window
     */
    fillPreferencesWindow(window) {
        const page = new Adw.PreferencesPage();
        page.add(new ServerGroup());
        page.add(new SpaceBarGroup(this.getSettings()));
        page.add(new ControlGroup(this.getSettings()));
        window.set_default_size(600, 860);
        window.add(page);
    }
}
