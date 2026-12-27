import Clutter from 'gi://Clutter';
import Meta from 'gi://Meta';

import {BehindWindow} from '../glass/backdrop.js';
import {Glass} from '../glass/glass.js';

const APPEAR_MS = 240;
const SMALLER = 0.95;

/** A window of the viewer, as a pane of glass on top of everything. It is hidden at first. */
export class Panel {
    /**
     * @param {Meta.Window} window - the window
     * @param {object} look - how the glass looks, see Glass
     * @param {number} [look.above] - how much of the page is above the glass
     * @param {Function} getPlace - returns where to put it, {x, y}, for a {width, height}
     */
    constructor(window, {above = 0, ...look}, getPlace) {
        this._window = window;
        this._above = above;
        this._getPlace = getPlace;
        this._actor = window.get_compositor_private();
        // Neither in the list of windows, nor with the keyboard: that stays with the app in use.
        window.set_type(Meta.WindowType.NOTIFICATION);
        window.hide_from_window_list();
        window.stick();
        // GNOME sorts it in among the other windows once there is something to see.
        this._actor.connectObject('first-frame', () => window.make_above(), this);
        this._actor.set({opacity: 0});
        this._actor.set_pivot_point(0.5, 0.5);
        this._glass = new Glass(new BehindWindow(this._actor), look);
        this._actor.insert_child_at_index(this._glass, 0);
        window.connectObject('size-changed', () => this.place(), this);
    }

    /**
     * @param {boolean} isLight - whether its glass is light
     */
    setLight(isLight) {
        this._glass.setLight(isLight);
    }

    /** Lets people see it. */
    appear() {
        this.place();
        if (this._actor.opacity === 255)
            return;
        this._actor.set({scale_x: SMALLER, scale_y: SMALLER});
        this._actor.ease({
            scale_x: 1, scale_y: 1, opacity: 255,
            duration: APPEAR_MS,
            mode: Clutter.AnimationMode.EASE_OUT_CUBIC,
        });
    }

    /** Puts it where it belongs now. */
    place() {
        const {width, height} = this._window.get_frame_rect();
        const {x, y} = this._getPlace({width, height});
        this._window.move_frame(true, Math.round(x), Math.round(y));
        const frame = this._window.get_frame_rect();
        const buffer = this._window.get_buffer_rect();
        this._glass.fill({
            x: frame.x - buffer.x, y: frame.y - buffer.y + this._above, width, height: height - this._above,
        });
    }

    /**
     * @param {number} x - a place on the stage
     * @param {number} y - see x
     * @returns {boolean} whether it is on the panel
     */
    contains(x, y) {
        const frame = this._window.get_frame_rect();
        return x >= frame.x && y >= frame.y && x < frame.x + frame.width && y < frame.y + frame.height;
    }

    /**
     * @param {Meta.Window} window - any window
     * @returns {boolean} whether it is the one of this panel
     */
    isOf(window) {
        return window === this._window;
    }

    /** Lets go of the window. */
    destroy() {
        this._window.disconnectObject(this);
        this._actor.disconnectObject(this);
        this._glass.destroy();
        this._actor.opacity = 0;
    }
}
