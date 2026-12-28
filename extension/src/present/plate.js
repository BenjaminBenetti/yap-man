import GObject from 'gi://GObject';
import St from 'gi://St';

// The dark line around the frame, see .yap-man-plate-rim in theme/shellStyle.js.
const RIM = 1;

/**
 * What a page is on: a plate in the background color of the theme, with a frame. Nothing shines
 * through, so that the page looks the same whatever goes on behind it.
 */
export const Plate = GObject.registerClass(
class YapManPlate extends St.Widget {
    /** Creates it without a size. */
    _init() {
        super._init({reactive: false});
        this._face = new St.Widget({reactive: false});
        this.add_child(this._face);
    }

    /**
     * @param {{x: number, y: number, width: number, height: number}} place - where it goes in its parent
     * @param {boolean} isFull - whether that is all of the monitor, which leaves no room for a frame
     */
    fill({x, y, width, height}, isFull) {
        const rim = isFull ? 0 : RIM;
        this.style_class = isFull ? null : 'yap-man-plate-rim';
        this._face.style_class = isFull ? 'yap-man-plate-full' : 'yap-man-plate';
        this.set_position(x - rim, y - rim);
        this.set_size(width + 2 * rim, height + 2 * rim);
        this._face.set_position(rim, rim);
        this._face.set_size(width, height);
    }
});
