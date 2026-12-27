import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Mtk from 'gi://Mtk';
import Shell from 'gi://Shell';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {monitorInUse} from '../ui/monitorInUse.js';

Gio._promisify(Shell.Screenshot, 'composite_to_stream');

// The longest side of a picture. More is slower, and models do not see more.
const LONGEST = 1920;

// How much a part of the screen is enlarged at most.
const MOST_ZOOM = 3;

// How large something is, in a picture, when nobody said so.
const SMALL_THING = 36;

/**
 * Takes pictures of the screen, and finds the places in them again.
 *
 *   monitor 3840 × 2160 at 1920,0  ─► picture 1920 × 1080
 *   toStage(100, 50)               ─► 2120,100
 *
 * With several monitors, a place is in the last full picture of take, unless it is
 * said which monitor it is on.
 */
export class Screen {
    /**
     * @param {Function} getHidden - returns the actors that pictures leave out
     */
    constructor(getHidden) {
        this._getHidden = getHidden;
        this._view = null;
        this._count = 0;
    }

    /**
     * Takes a picture of a monitor, or of a part of one.
     *
     * @param {object} [options] - what to look at
     * @param {number} [options.monitor] - which monitor, from 1; the one in use if left out
     * @param {object} [options.zoom] - which part of it: x, y, width, height
     * @returns {Promise<{path: string, text: string}>} the picture, and what it is of
     */
    async take({monitor, zoom} = {}) {
        const file = this._newFile();
        if (zoom) {
            const area = partOf(this._findView(monitor), zoom);
            const scale = Math.min(LONGEST / Math.max(area.width, area.height), MOST_ZOOM);
            await this._save(area, scale, file);
            return {path: file.get_path(), text: 'An enlarged part of the screen. Places are still those of the full picture.'};
        }
        const index = monitor ? monitor - 1 : monitorInUse();
        const view = viewOf(index);
        this._view = view;
        await this._save(view, view.scale, file);
        return {path: file.get_path(), text: `${describe(view, index)}.`};
    }

    /**
     * Takes a picture of each monitor.
     *
     * @returns {Promise<{paths: string[], text: string}>} the pictures, and what they are of
     */
    async takeAll() {
        const used = monitorInUse();
        const views = Main.layoutManager.monitors.map((_monitor, index) => viewOf(index));
        const files = views.map(() => this._newFile());
        await Promise.all(views.map((view, index) => this._save(view, view.scale, files[index])));
        const lines = views.map((view, index) =>
            `Picture ${index + 1}: ${describe(view, index)}${index === used && views.length > 1 ? ', the one in use' : ''}.`);
        return {paths: files.map(file => file.get_path()), text: lines.join('\n')};
    }

    /** Forgets the last full picture: a place without a monitor is not in there. */
    forget() {
        this._view = null;
    }

    /**
     * @param {number} x - a place in a full picture
     * @param {number} y - see x
     * @param {number} [monitor] - which one it is of, from 1; the last one if left out
     * @returns {{x: number, y: number}} where that is on the stage
     */
    toStage(x, y, monitor) {
        return placeIn(this._findView(monitor), x, y);
    }

    /**
     * @param {object} thing - something in a full picture: x and y of its middle, and width and
     *     height if they are known
     * @param {number} [monitor] - which one it is of, from 1; the last one if left out
     * @returns {{x: number, y: number, width: number, height: number}} where that is on the stage
     */
    toArea({x, y, width = SMALL_THING, height = SMALL_THING}, monitor) {
        const view = this._findView(monitor);
        placeIn(view, x, y);
        return partOf(view, {x: x - width / 2, y: y - height / 2, width, height});
    }

    /**
     * @param {number} [monitor] - which one, from 1
     * @returns {object} the full picture that places are in: x, y, width, height and scale
     */
    _findView(monitor) {
        if (monitor)
            return viewOf(monitor - 1);
        if (this._view)
            return this._view;
        const count = Main.layoutManager.monitors.length;
        if (count > 1)
            throw new Error(`Say which monitor that is on, 1 to ${count}.`);
        return viewOf(0);
    }

    /**
     * @returns {Gio.File} where to save the next picture
     */
    _newFile() {
        return Gio.File.new_for_path(GLib.build_filenamev([
            GLib.get_user_runtime_dir(), `yap-man-screen-${++this._count}.png`]));
    }

    /**
     * Draws a part of the stage once more, without our own signs, and saves it.
     *
     * @param {object} area - the part: x, y, width, height
     * @param {number} scale - how large to draw it
     * @param {Gio.File} file - where to save it, as PNG
     */
    async _save({x, y, width, height}, scale, file) {
        const hidden = this._getHidden().map(actor => [actor, actor.opacity]);
        // Nothing is drawn on the monitors before this function gives up control.
        hidden.forEach(([actor]) => { actor.opacity = 0; });
        let content;
        try {
            // Pictures have ordinary colors, also of a monitor that shows more of them.
            const colors = Clutter.ColorStateParams.new(global.stage.get_context(),
                Clutter.Colorspace.SRGB, Clutter.TransferFunction.SRGB);
            content = global.stage.paint_to_content(new Mtk.Rectangle({x, y, width, height}), scale, colors,
                Clutter.PaintFlag.CLEAR | Clutter.PaintFlag.FORCE_CURSORS);
        } finally {
            hidden.forEach(([actor, opacity]) => { actor.opacity = opacity; });
        }
        const texture = content.get_texture();
        const stream = file.replace(null, false, Gio.FileCreateFlags.PRIVATE, null);
        await Shell.Screenshot.composite_to_stream(texture, 0, 0, texture.get_width(), texture.get_height(),
            1, null, 0, 0, 1, stream);
        stream.close(null);
    }
}

/**
 * @param {number} index - a monitor, from 0
 * @returns {object} a full picture of it: x, y, width, height and scale
 */
function viewOf(index) {
    const {monitors} = Main.layoutManager;
    const area = monitors[index];
    if (!area)
        throw new Error(`There is no monitor ${index + 1}, only ${monitors.length}.`);
    const {x, y, width, height} = area;
    return {x, y, width, height, scale: Math.min(LONGEST / Math.max(width, height), 1)};
}

/**
 * @param {object} view - a full picture
 * @param {number} index - its monitor, from 0
 * @returns {string} what it is of, in words
 */
function describe({width, height, scale}, index) {
    return `Monitor ${index + 1} of ${Main.layoutManager.monitors.length}, ` +
        `${Math.round(width * scale)}×${Math.round(height * scale)} pixels`;
}

/**
 * @param {object} view - a full picture
 * @param {number} x - a place in it
 * @param {number} y - see x
 * @returns {{x: number, y: number}} where that is on the stage
 */
function placeIn(view, x, y) {
    if (!Number.isFinite(x) || !Number.isFinite(y))
        throw new Error('x and y are missing.');
    const {x: left, y: top, width, height, scale} = view;
    if (x < 0 || y < 0 || x > width * scale || y > height * scale)
        throw new Error(`${x},${y} is outside of the screenshot.`);
    return {
        x: Math.min(left + x / scale, left + width - 1),
        y: Math.min(top + y / scale, top + height - 1),
    };
}

/**
 * @param {object} view - a full picture
 * @param {object} zoom - a part of it: x, y, width, height
 * @returns {object} the same part of the stage
 */
function partOf(view, {x, y, width, height}) {
    const start = placeIn(view, Math.max(x, 0), Math.max(y, 0));
    const {x: left, y: top, width: all, height: high, scale} = view;
    const area = {
        x: Math.floor(start.x),
        y: Math.floor(start.y),
        width: Math.ceil(Math.min(width / scale, left + all - start.x)),
        height: Math.ceil(Math.min(height / scale, top + high - start.y)),
    };
    if (!(area.width > 0 && area.height > 0))
        throw new Error('There is nothing to zoom in on.');
    return area;
}
