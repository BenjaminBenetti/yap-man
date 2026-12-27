import Clutter from 'gi://Clutter';
import Meta from 'gi://Meta';

import {BehindWindow} from '../glass/backdrop.js';
import {Glass} from '../glass/glass.js';

const APPEAR_MS = 240;
const SMALLER = 0.95;

const GLIDE_MS = 260;

// How far the glass of one that is all of the monitor reaches beyond it: its frame is not to be seen.
const BEYOND = 12;

/** A window of the viewer, as a pane of glass on top of everything. It is hidden at first. */
export class Panel {
    /**
     * @param {Meta.Window} window - the window
     * @param {object} look - how the glass looks, see Glass
     * @param {number} [look.above] - how much of the page is above the glass
     * @param {object} report - what to call
     * @param {Function} report.getPlace - returns where to put it, {x, y}; with isFull if it is
     *     all of the monitor there, also of the top bar
     * @param {Function} [report.onResize] - called with its width and height when they change
     */
    constructor(window, {above = 0, ...look}, {getPlace, onResize}) {
        this._window = window;
        this._above = above;
        this._getPlace = getPlace;
        this._actor = window.get_compositor_private();
        // Neither in the list of windows, nor with the keyboard: that stays with the app in use.
        window.set_type(Meta.WindowType.NOTIFICATION);
        window.hide_from_window_list();
        window.stick();
        // GNOME sorts it in among the other windows once there is something to see.
        this._isSortedIn = false;
        this._actor.connectObject('first-frame', () => {
            this._isSortedIn = true;
            window.make_above();
            this.place();
        }, this);
        this._actor.set({opacity: 0});
        this._actor.set_pivot_point(0.5, 0.5);
        this._glass = new Glass(new BehindWindow(this._actor), look);
        this._actor.insert_child_at_index(this._glass, 0);
        window.connectObject('size-changed', () => {
            onResize?.(this.area);
            this.place();
        }, this);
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
        const before = this._window.get_frame_rect();
        const {x, y, isFull = false} = this._getPlace();
        if (!isFull && this._window.is_fullscreen())
            this._window.unmake_fullscreen();
        this._window.move_frame(true, Math.round(x), Math.round(y));
        if (isFull && this._isSortedIn && !this._window.is_fullscreen())
            this._window.make_fullscreen();
        const frame = this._window.get_frame_rect();
        const buffer = this._window.get_buffer_rect();
        const [above, beyond] = isFull ? [0, BEYOND] : [this._above, 0];
        this._glass.fill({
            x: frame.x - buffer.x - beyond, y: frame.y - buffer.y + above - beyond,
            width: frame.width + 2 * beyond, height: frame.height - above + 2 * beyond,
        });
        this._glide(before.x - frame.x, before.y - frame.y);
    }

    /**
     * Has it move to its place, and not jump, if anybody sees it.
     *
     * @param {number} right - how far to the right of it the panel was
     * @param {number} down - how far below it the panel was
     */
    _glide(right, down) {
        if (!this._actor.opacity || !right && !down)
            return;
        this._actor.translation_x += right;
        this._actor.translation_y += down;
        this._actor.ease({
            translation_x: 0, translation_y: 0,
            duration: GLIDE_MS,
            mode: Clutter.AnimationMode.EASE_OUT_CUBIC,
        });
    }

    /**
     * @returns {{x: number, y: number, width: number, height: number}} where it is on the stage
     */
    get area() {
        const {x, y, width, height} = this._window.get_frame_rect();
        return {x, y, width, height};
    }

    /**
     * @param {number} x - a place on the stage
     * @param {number} y - see x
     * @returns {boolean} whether it is on the panel
     */
    contains(x, y) {
        const {area} = this;
        return x >= area.x && y >= area.y && x < area.x + area.width && y < area.y + area.height;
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
