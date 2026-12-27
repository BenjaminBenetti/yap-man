import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GObject from 'gi://GObject';
import St from 'gi://St';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {Tone} from '../glass/tone.js';

// How far from the corner of the monitor.
const MARGIN = 8;

const SIZE = 18;
const FAINT = 115;
const FADE_MS = 500;

/**
 * What is left of the sign of computer control while there is nothing to show: a small,
 * faint logo in the top left corner, which says that it is still on.
 */
export const ControlMark = GObject.registerClass(
class YapManControlMark extends St.Icon {
    /**
     * @param {Overlay} overlay - where to show it
     * @param {string} logo - path of the logo that takes on colors
     * @param {string} mutedLogo - path of the one with a slash
     */
    _init(overlay, logo, mutedLogo) {
        super._init({visible: false, reactive: false, opacity: 0, icon_size: SIZE});
        [this._plainLogo, this._mutedLogo] = [logo, mutedLogo].map(path => Gio.icon_new_for_string(path));
        this._isShown = false;
        this._isMuted = false;
        this._isOverLight = false;
        overlay.add(this);
        const tone = new Tone(this, overlay.actor, isLight => {
            this._isOverLight = isLight;
            this._updateLook();
        });
        this.connect('destroy', () => tone.destroy());
    }

    /**
     * Fades in, unless it is there already.
     *
     * @param {number} monitor - on which one
     * @param {boolean} isMuted - whether nobody is heard
     */
    appear(monitor, isMuted) {
        this._isMuted = isMuted;
        this._updateLook();
        this._place(monitor);
        if (this._isShown)
            return;
        this._isShown = true;
        this.show();
        this.ease({opacity: FAINT, duration: FADE_MS, mode: Clutter.AnimationMode.EASE_IN_OUT_QUAD});
    }

    /** Fades away. */
    dismiss() {
        if (!this._isShown)
            return;
        this._isShown = false;
        this.ease({
            opacity: 0,
            duration: FADE_MS / 2,
            mode: Clutter.AnimationMode.EASE_OUT_QUAD,
            onComplete: () => this.hide(),
        });
    }

    /** Shows whether anybody is heard, in a color that stands out from what is behind. */
    _updateLook() {
        this.gicon = this._isMuted ? this._mutedLogo : this._plainLogo;
        this.style_class = `yap-man-control-mark yap-man-${this._isMuted ? 'muted' : 'listening'}` +
            `${this._isOverLight ? ' yap-man-light' : ''}`;
    }

    /**
     * Moves to the corner, below the top bar if that shows.
     *
     * @param {number} index - of the monitor
     */
    _place(index) {
        const monitor = Main.layoutManager.monitors[index] ?? Main.layoutManager.primaryMonitor;
        if (!monitor)
            return;
        const area = monitor.inFullscreen ? monitor : Main.layoutManager.getWorkAreaForMonitor(monitor.index);
        this.set_position(area.x + MARGIN, area.y + MARGIN);
    }
});
