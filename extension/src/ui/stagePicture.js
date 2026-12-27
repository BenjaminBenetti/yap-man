import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import Mtk from 'gi://Mtk';
import Shell from 'gi://Shell';

import {EventEmitter} from 'resource:///org/gnome/shell/misc/signals.js';

Gio._promisify(Shell.Screenshot, 'composite_to_stream');

/**
 * Says 'taken' after each picture, before the monitors are drawn again.
 *
 * GNOME draws all of the stage for a picture, but windows only where the picture is.
 * An effect that keeps what it drew, such as a blur, then keeps nothing but black, and
 * takes it for what belongs on the monitors. Whatever has one must draw it again.
 */
export const stagePictures = new EventEmitter();

/**
 * Draws a part of the stage once more, without one layer, and writes it down as PNG.
 *
 * @param {object} area - the part: x, y, width, height
 * @param {number} scale - how large to draw it
 * @param {Clutter.Actor|null} hidden - the layer to leave out. Its own opacity must not be animated,
 *     because setting it ends that; what is in it may be.
 * @param {Gio.OutputStream} stream - where to write it
 */
export async function takeStagePicture({x, y, width, height}, scale, hidden, stream) {
    // Nothing is drawn on the monitors before this function gives up control.
    hidden?.set_opacity(0);
    let content;
    try {
        // Pictures have ordinary colors, also of a monitor that shows more of them.
        const colors = Clutter.ColorStateParams.new(global.stage.get_context(),
            Clutter.Colorspace.SRGB, Clutter.TransferFunction.SRGB);
        content = global.stage.paint_to_content(new Mtk.Rectangle({x, y, width, height}), scale, colors,
            Clutter.PaintFlag.CLEAR | Clutter.PaintFlag.FORCE_CURSORS);
    } finally {
        hidden?.set_opacity(255);
        stagePictures.emit('taken');
    }
    const texture = content.get_texture();
    await Shell.Screenshot.composite_to_stream(texture, 0, 0, texture.get_width(), texture.get_height(),
        1, null, 0, 0, 1, stream);
    stream.close(null);
}
