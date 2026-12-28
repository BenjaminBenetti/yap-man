import Clutter from 'gi://Clutter';
import GLib from 'gi://GLib';
import Meta from 'gi://Meta';

import {lastWindow} from '../ui/lastWindow.js';
import {Plate} from './plate.js';

const APPEAR_MS = 240;
const SMALLER = 0.95;

const GLIDE_MS = 260;

/** A window of the viewer, on a plate on top of everything. It is hidden at first. */
export class Panel {
    /**
     * @param {Meta.Window} window - the window
     * @param {object} look - how it looks
     * @param {number} [look.above] - how much of the page is above the plate
     * @param {object} report - what to call
     * @param {Function} report.getPlace - returns where to put it, {x, y}; with isFull if it is
     *     all of the monitor there, also of the top bar
     * @param {Function} [report.onResize] - called with its width and height when they change
     * @param {Function} [report.onDrop] - called when someone dragged it, with its monitor, from 0,
     *     and where it is on the stage: x and y
     */
    constructor(window, {above = 0}, {getPlace, onResize, onDrop}) {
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
        this._isPlacing = false;
        this._isDragged = false;
        this._handback = 0;
        this._actor.connectObject('first-frame', () => {
            this._isSortedIn = true;
            window.make_above();
            this.place();
        }, this);
        this._actor.set({opacity: 0});
        this._actor.set_pivot_point(0.5, 0.5);
        this._plate = new Plate();
        this._actor.insert_child_at_index(this._plate, 0);
        window.connectObject('size-changed', () => {
            onResize?.(this.area);
            this.place();
        }, 'position-changed', () => {
            // GNOME puts one that is no longer all of the monitor where it was before that, and
            // may do so late.
            if (!this._isPlacing)
                this.place();
        }, this);
        global.display.connectObject('grab-op-begin', (_display, dragged) => {
            if (this.isOf(dragged))
                this._isDragged = true;
        }, 'grab-op-end', (_display, dragged) => {
            if (this.isOf(dragged))
                this._drop(onDrop);
        }, this);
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

    /** Puts it where it belongs now. While someone drags it, that is where they have it. */
    place() {
        const before = this._window.get_frame_rect();
        const {x, y, isFull = false} = this._getPlace();
        if (!this._isDragged)
            this._move(x, y, isFull);
        const frame = this._window.get_frame_rect();
        const buffer = this._window.get_buffer_rect();
        const above = isFull ? 0 : this._above;
        this._plate.fill({
            x: frame.x - buffer.x, y: frame.y - buffer.y + above,
            width: frame.width, height: frame.height - above,
        }, isFull);
        this._glide(before.x - frame.x, before.y - frame.y);
    }

    /**
     * Puts it where it belongs after someone dragged it. The press on the title took the keyboard
     * from the app in use, which gets it back.
     *
     * @param {Function} [onDrop] - see the constructor
     */
    _drop(onDrop) {
        this._isDragged = false;
        onDrop?.({...this.area, monitor: this._window.get_monitor()});
        this.place();
        // GNOME lets nothing else have it before it is done with the mouse.
        this._cancelHandback();
        this._handback = GLib.idle_add(GLib.PRIORITY_DEFAULT, () => {
            this._handback = 0;
            if (this._window.has_focus())
                lastWindow()?.focus(global.display.get_current_time_roundtrip());
            return GLib.SOURCE_REMOVE;
        });
    }

    /** Leaves the keyboard where it is. */
    _cancelHandback() {
        if (this._handback)
            GLib.source_remove(this._handback);
        this._handback = 0;
    }

    /**
     * @param {number} x - where to put the window
     * @param {number} y - see x
     * @param {boolean} isFull - whether it is all of the monitor there
     */
    _move(x, y, isFull) {
        this._isPlacing = true;
        if (!isFull && this._window.is_fullscreen())
            this._window.unmake_fullscreen();
        this._window.move_frame(true, Math.round(x), Math.round(y));
        if (isFull && this._isSortedIn && !this._window.is_fullscreen())
            this._window.make_fullscreen();
        this._isPlacing = false;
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
        this._cancelHandback();
        global.display.disconnectObject(this);
        this._window.disconnectObject(this);
        this._actor.disconnectObject(this);
        this._plate.destroy();
        this._actor.opacity = 0;
    }
}
