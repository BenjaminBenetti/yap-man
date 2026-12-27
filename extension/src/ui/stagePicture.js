import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import Mtk from 'gi://Mtk';
import Shell from 'gi://Shell';

Gio._promisify(Shell.Screenshot, 'composite_to_stream');

/**
 * Draws a part of the stage once more, without some actors, and writes it down as PNG.
 *
 * @param {object} area - the part: x, y, width, height
 * @param {number} scale - how large to draw it
 * @param {Clutter.Actor[]} hidden - what to leave out
 * @param {Gio.OutputStream} stream - where to write it
 */
export async function takeStagePicture({x, y, width, height}, scale, hidden, stream) {
    const before = hidden.map(actor => [actor, actor.opacity]);
    // Nothing is drawn on the monitors before this function gives up control.
    before.forEach(([actor]) => { actor.opacity = 0; });
    let content;
    try {
        // Pictures have ordinary colors, also of a monitor that shows more of them.
        const colors = Clutter.ColorStateParams.new(global.stage.get_context(),
            Clutter.Colorspace.SRGB, Clutter.TransferFunction.SRGB);
        content = global.stage.paint_to_content(new Mtk.Rectangle({x, y, width, height}), scale, colors,
            Clutter.PaintFlag.CLEAR | Clutter.PaintFlag.FORCE_CURSORS);
    } finally {
        before.forEach(([actor, opacity]) => { actor.opacity = opacity; });
    }
    const texture = content.get_texture();
    await Shell.Screenshot.composite_to_stream(texture, 0, 0, texture.get_width(), texture.get_height(),
        1, null, 0, 0, 1, stream);
    stream.close(null);
}
