import GdkPixbuf from 'gi://GdkPixbuf';
import Gio from 'gi://Gio';

import {takeStagePicture} from '../ui/stagePicture.js';

// How large the picture is that is measured; that is enough for an average.
const LONGEST = 48;

// In between, it stays what it was, so that it does not go back and forth.
const LIGHT = 0.6;
const DARK = 0.48;

/**
 * Finds out whether a part of the screen is light, for glass on top of it.
 *
 * @param {object} area - the part: x, y, width, height
 * @param {Clutter.Actor|null} hidden - the layer to look through, see takeStagePicture
 * @param {boolean} wasLight - what it was the last time
 * @returns {Promise<boolean>} whether it is
 */
export async function isLight(area, hidden, wasLight) {
    const whole = {
        x: Math.max(Math.round(area.x), 0), y: Math.max(Math.round(area.y), 0),
        width: Math.max(Math.round(area.width), 1), height: Math.max(Math.round(area.height), 1),
    };
    const scale = Math.min(LONGEST / Math.max(whole.width, whole.height), 1);
    const stream = Gio.MemoryOutputStream.new_resizable();
    await takeStagePicture(whole, scale, hidden, stream);
    const picture = GdkPixbuf.Pixbuf.new_from_stream(
        Gio.MemoryInputStream.new_from_bytes(stream.steal_as_bytes()), null);
    const brightness = average(picture);
    return wasLight ? brightness > DARK : brightness > LIGHT;
}

/**
 * @param {GdkPixbuf.Pixbuf} picture - any picture
 * @returns {number} how bright it is, from 0 to 1
 */
function average(picture) {
    const pixels = picture.get_pixels();
    const {width, height, rowstride} = picture;
    const channels = picture.get_n_channels();
    let sum = 0;
    for (let y = 0; y < height; y++) {
        for (let x = 0; x < width; x++) {
            const at = y * rowstride + x * channels;
            sum += 0.2126 * pixels[at] + 0.7152 * pixels[at + 1] + 0.0722 * pixels[at + 2];
        }
    }
    return sum / (width * height * 255);
}
