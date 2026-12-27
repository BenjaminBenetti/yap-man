import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';

/** Makes GNOME start on the desktop instead of in the overview. */
export default class NoOverviewExtension extends Extension {
    /** Leaves the overview out of the startup that is going on. */
    enable() {
        this._hadOverview = Main.sessionMode.hasOverview;
        if (!Main.layoutManager._startingUp)
            return;
        Main.sessionMode.hasOverview = false;
        this._startedId = Main.layoutManager.connect('startup-complete', () => this._restore());
    }

    /** Puts everything back. */
    disable() {
        this._restore();
    }

    /** Lets the overview work as usual once GNOME is up. */
    _restore() {
        if (!this._startedId)
            return;
        Main.layoutManager.disconnect(this._startedId);
        this._startedId = 0;
        Main.sessionMode.hasOverview = this._hadOverview;
    }
}
