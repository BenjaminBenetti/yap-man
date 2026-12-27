import Clutter from 'gi://Clutter';
import GLib from 'gi://GLib';
import St from 'gi://St';

const SIZE = 56;
const SPREAD_MS = 380;

// Without animations, as someone may have chosen, it is a ring that stays as it is.
const STILL_SCALE = 0.7;

/** Shows where the agent clicks: a ring that spreads from there and fades. */
export class Ripple {
    /**
     * Creates it hidden.
     *
     * @param {Overlay} overlay - where to show it
     */
    constructor(overlay) {
        this._actor = new St.Widget({
            style_class: 'yap-man-ripple',
            width: SIZE, height: SIZE,
            visible: false, reactive: false,
        });
        this._actor.set_pivot_point(0.5, 0.5);
        overlay.add(this._actor);
        this._timer = 0;
    }

    /**
     * @param {{x: number, y: number}} place - where on the stage
     */
    show({x, y}) {
        this._stop();
        const moves = St.Settings.get().enable_animations;
        const scale = moves ? 0.25 : STILL_SCALE;
        this._actor.set({
            x: Math.round(x - SIZE / 2), y: Math.round(y - SIZE / 2),
            scale_x: scale, scale_y: scale,
            opacity: 255, visible: true,
        });
        if (!moves) {
            this._timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, SPREAD_MS, () => {
                this._timer = 0;
                this._actor.hide();
                return GLib.SOURCE_REMOVE;
            });
            return;
        }
        this._actor.ease({
            scale_x: 1, scale_y: 1, opacity: 0,
            duration: SPREAD_MS,
            mode: Clutter.AnimationMode.EASE_OUT_QUAD,
            onComplete: () => this._actor.hide(),
        });
    }

    /** Removes it from the screen. */
    destroy() {
        this._stop();
        this._actor.destroy();
    }

    /** Drops what is left of the last one. */
    _stop() {
        this._actor.remove_all_transitions();
        if (this._timer)
            GLib.source_remove(this._timer);
        this._timer = 0;
    }
}
