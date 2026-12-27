import Meta from 'gi://Meta';
import Shell from 'gi://Shell';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {Presses} from '../ui/presses.js';

const KEY = 'Escape';

/** Notices when someone wants something on top of the apps to go: with Escape, or a click beside it. */
export class Dismissal {
    /**
     * @param {Function} contains - tells whether a place on the stage is on that thing
     * @param {Function} isAgent - tells whether it was the agent that pressed a button, given the
     *     event
     * @param {Function} onDismiss - called when it has to go
     */
    constructor(contains, isAgent, onDismiss) {
        this._onDismiss = onDismiss;
        this._presses = new Presses(event => {
            if (!isAgent(event) && !contains(...event.get_coords()))
                onDismiss();
        });
        this._action = Meta.KeyBindingAction.NONE;
    }

    /** Starts watching. Escape no longer reaches the apps. */
    enable() {
        if (this._action !== Meta.KeyBindingAction.NONE)
            return;
        this._action = global.display.grab_accelerator(KEY, Meta.KeyBindingFlags.NONE);
        if (this._action !== Meta.KeyBindingAction.NONE)
            Main.wm.allowKeybinding(Meta.external_binding_name_for_action(this._action), Shell.ActionMode.ALL);
        global.display.connectObject('accelerator-activated', (_display, action) => {
            if (action === this._action)
                this._onDismiss();
        }, this);
        this._presses.start();
    }

    /** Stops watching. */
    disable() {
        global.display.disconnectObject(this);
        this._presses.stop();
        if (this._action !== Meta.KeyBindingAction.NONE)
            global.display.ungrab_accelerator(this._action);
        this._action = Meta.KeyBindingAction.NONE;
    }
}
