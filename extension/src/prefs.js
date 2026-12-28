import Adw from 'gi://Adw';
import GObject from 'gi://GObject';

import {ExtensionPreferences} from 'resource:///org/gnome/Shell/Extensions/js/extensions/prefs.js';

import {Connection} from './settings/connection.js';
import {ControlGroup} from './settings/controlGroup.js';
import {ListeningGroup} from './settings/listeningGroup.js';
import {LocalGroup} from './settings/localGroup.js';
import {LookGroup} from './settings/lookGroup.js';
import {ServerGroup} from './settings/serverGroup.js';
import {ShortcutGroup} from './settings/shortcutGroup.js';
import {SpaceBarGroup} from './settings/spaceBarGroup.js';
import {ThinkerGroup} from './settings/thinkerGroup.js';

/** The settings window. GNOME runs it as a program of its own, apart from the extension. */
export default class YapManPreferences extends ExtensionPreferences {
    /**
     * @param {Adw.PreferencesWindow} window - the empty window
     */
    fillPreferencesWindow(window) {
        const page = new Adw.PreferencesPage();
        const connection = new Connection();
        const local = new LocalGroup(connection.load());
        const server = new ServerGroup(connection);
        // Without a server, there is nothing to say about one.
        local.bind_property('is-on', server, 'visible',
            GObject.BindingFlags.SYNC_CREATE | GObject.BindingFlags.INVERT_BOOLEAN);
        page.add(local);
        page.add(server);
        page.add(new LookGroup(this.getSettings()));
        page.add(new ShortcutGroup(this.getSettings()));
        page.add(new SpaceBarGroup(this.getSettings()));
        page.add(new ListeningGroup(this.getSettings()));
        const thinker = new ThinkerGroup(this.getSettings());
        page.add(new ControlGroup(this.getSettings(), models => thinker.offer(models)));
        page.add(thinker);
        window.set_default_size(600, 860);
        window.add(page);
    }
}
