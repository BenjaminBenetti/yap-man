import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Mtk from 'gi://Mtk';
import Shell from 'gi://Shell';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

Gio._promisify(Shell.Screenshot, 'composite_to_stream');

// The longest side of a picture. More is slower, and models do not see more.
const LONGEST = 1920;

// How much a part of the screen is enlarged at most.
const MOST_ZOOM = 3;

/**
 * Takes pictures of the screen, and finds the places in them again.
 *
 *   monitor 3840 × 2160 at 1920,0  ─► picture 1920 × 1080
 *   toStage(100, 50)               ─► 2120,100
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
     * Takes a picture of a monitor, or of a part of the last one.
     *
     * @param {object} [options] - what to look at
     * @param {number} [options.monitor] - which monitor, from 1; the one in use if left out
     * @param {object} [options.zoom] - which part of the last full picture: x, y, width, height
     * @returns {Promise<{path: string, text: string}>} the picture, and what it is of
     */
    async take({monitor, zoom} = {}) {
        const file = Gio.File.new_for_path(GLib.build_filenamev([
            GLib.get_user_runtime_dir(), `yap-man-screen-${++this._count}.png`]));
        if (zoom) {
            const area = this._partOfView(zoom);
            const scale = Math.min(LONGEST / Math.max(area.width, area.height), MOST_ZOOM);
            await this._save(area, scale, file);
            return {path: file.get_path(), text: 'An enlarged part of the last full screenshot.'};
        }
        const count = Main.layoutManager.monitors.length;
        const index = monitor ? monitor - 1 : this._monitorInUse();
        const area = Main.layoutManager.monitors[index];
        if (!area)
            throw new Error(`There is no monitor ${monitor}, only ${count}.`);
        const scale = Math.min(LONGEST / Math.max(area.width, area.height), 1);
        this._view = {x: area.x, y: area.y, width: area.width, height: area.height, scale};
        await this._save(this._view, scale, file);
        const size = `${Math.round(area.width * scale)}×${Math.round(area.height * scale)} pixels`;
        return {path: file.get_path(), text: `Monitor ${index + 1} of ${count}, ${size}.`};
    }

    /**
     * @param {number} x - a place in the last full picture
     * @param {number} y - see x
     * @returns {{x: number, y: number}} where that is on the stage
     */
    toStage(x, y) {
        if (!this._view)
            throw new Error('Take a screenshot first, to know where things are.');
        if (!Number.isFinite(x) || !Number.isFinite(y))
            throw new Error('x and y are missing.');
        const {x: left, y: top, width, height, scale} = this._view;
        if (x < 0 || y < 0 || x > width * scale || y > height * scale)
            throw new Error(`${x},${y} is outside of the screenshot.`);
        return {
            x: Math.min(left + x / scale, left + width - 1),
            y: Math.min(top + y / scale, top + height - 1),
        };
    }

    /**
     * @returns {number} the monitor with the focused window, or else the one with the mouse
     */
    _monitorInUse() {
        const monitor = global.display.focus_window?.get_monitor() ?? -1;
        return monitor < 0 ? global.display.get_current_monitor() : monitor;
    }

    /**
     * @param {object} zoom - a part of the last full picture: x, y, width, height
     * @returns {object} the same part of the stage
     */
    _partOfView({x, y, width, height}) {
        const start = this.toStage(Math.max(x, 0), Math.max(y, 0));
        const {x: left, y: top, width: all, height: high, scale} = this._view;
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
