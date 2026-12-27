import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';

/**
 * Makes GNOME start on the desktop instead of in the overview, and hides its
 * button to stop sharing the screen: that would stop the web page.
 */
export default class TestDesktopExtension extends Extension {
    /** Hides the button, and leaves the overview out of a startup that is going on. */
    enable() {
        Main.panel.statusArea.screenSharing?.container.hide();
        this._hadOverview = Main.sessionMode.hasOverview;
        if (!Main.layoutManager._startingUp) {
            Main.overview.hide();
            return;
        }
        Main.sessionMode.hasOverview = false;
        this._startedId = Main.layoutManager.connect('startup-complete', () => this._restoreOverview());
    }

    /** Puts everything back. */
    disable() {
        Main.panel.statusArea.screenSharing?.container.show();
        this._restoreOverview();
    }

    /** Lets the overview work as usual once GNOME is up. */
    _restoreOverview() {
        if (!this._startedId)
            return;
        Main.layoutManager.disconnect(this._startedId);
        this._startedId = 0;
        Main.sessionMode.hasOverview = this._hadOverview;
        // The animation that opens it may have begun before this extension ran.
        Main.overview.hide();
    }
}
