import Clutter from 'gi://Clutter';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

/**
 * The layer with our own signs, on top of all windows. Pictures of the screen can
 * leave it out as a whole, whatever the signs in it are doing.
 *
 *   overlay ─┬─ bubble, in a frame
 *            ├─ sign of computer control, in a frame
 *            ├─ mark that is left of the sign
 *            └─ ripple
 */
export class Overlay {
    /** Creates it with nothing in it. */
    constructor() {
        this._actor = new Clutter.Actor({reactive: false});
        this._shown = new Set();
        this._isOnTop = false;
        Main.layoutManager.addTopChrome(this._actor);
    }

    /**
     * @returns {Clutter.Actor} the layer; places in it are places on the stage
     */
    get actor() {
        return this._actor;
    }

    /**
     * @param {Clutter.Actor} sign - what to show in it, whenever it is visible
     */
    add(sign) {
        this._actor.add_child(sign);
        sign.connect('notify::visible', () => this._track(sign, sign.visible));
        sign.connect('destroy', () => this._track(sign, false));
        this._track(sign, sign.visible);
    }

    /** Removes it from the screen, with all that is in it. */
    destroy() {
        this._actor.destroy();
    }

    /**
     * @param {Clutter.Actor} sign - one that was added
     * @param {boolean} isShown - whether it is visible
     */
    _track(sign, isShown) {
        if (isShown)
            this._shown.add(sign);
        else
            this._shown.delete(sign);
        this._stayOnTop(this._shown.size > 0);
    }

    /**
     * GNOME sends a window that covers the whole screen straight to the monitor,
     * without anything on top. A maximized window does when the top bar is hidden.
     *
     * @param {boolean} on - whether to be drawn on top of such windows too
     */
    _stayOnTop(on) {
        if (this._isOnTop === on)
            return;
        this._isOnTop = on;
        if (on)
            global.compositor.disable_unredirect();
        else
            global.compositor.enable_unredirect();
    }
}
