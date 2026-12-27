import Clutter from 'gi://Clutter';
import St from 'gi://St';

import {onStage} from './onStage.js';
import {wordPlaces} from './wordPlaces.js';

// How long one word flies, and how long after the first one the last one leaves.
const FLY_MS = 420;
const SPREAD_MS = 260;

const MOST_WORDS = 60;

// How small a word is at the bubble.
const SMALL = 0.25;

// Where the text is if the app does not tell: how far down the window, and how high.
const DOWN = 0.7;
const HEIGHT = 20;

// Some apps tell where all of the selected text is instead of the cursor.
const HIGHEST = 48;

/**
 * Has the words of a text fly from where they are into the bubble, and back out.
 *
 *   Hi Sam, the new build is ready
 *        ╲      │      ╱
 *         ╲     │     ╱
 *        ╭──────▼──────╮
 *        ╰─────────────╯
 */
export class Flight {
    /**
     * Creates it with no words.
     *
     * @param {Overlay} overlay - where to show them
     */
    constructor(overlay) {
        this._sky = new Clutter.Actor({visible: false, reactive: false});
        overlay.add(this._sky);
    }

    /**
     * Sucks up a text: its last words leave first.
     *
     * @param {string} text - the text in the focused window
     * @param {object|null} cursor - where the app says its text cursor is
     * @param {{x: number, y: number}} bubble - where they go
     * @returns {Promise} done when all are there
     */
    gather(text, cursor, bubble) {
        return this._fly(text, cursor, (label, delay) => {
            const {width, height} = label;
            const [toX, toY] = [bubble.x - width / 2, bubble.y - height / 2];
            // Sideways and down at different speeds make a curve.
            label.ease({y: toY, duration: FLY_MS, delay, mode: Clutter.AnimationMode.EASE_IN_CUBIC});
            label.ease({opacity: 0, duration: FLY_MS, delay, mode: Clutter.AnimationMode.EASE_IN_EXPO});
            return {
                x: toX, scale_x: SMALL, scale_y: SMALL,
                duration: FLY_MS, delay, mode: Clutter.AnimationMode.EASE_IN_QUAD,
            };
        });
    }

    /**
     * Puts a text back: its first words land first.
     *
     * @param {string} text - the text that is about to be in the focused window
     * @param {object|null} cursor - where the app says its text cursor is
     * @param {{x: number, y: number}} bubble - where they come from
     * @returns {Promise} done when all are there
     */
    scatter(text, cursor, bubble) {
        return this._fly(text, cursor, (label, delay) => {
            const {x, y, width, height} = label;
            const late = SPREAD_MS - delay;
            label.set({
                x: bubble.x - width / 2, y: bubble.y - height / 2,
                scale_x: SMALL, scale_y: SMALL, opacity: 0,
            });
            label.ease({y, duration: FLY_MS, delay: late, mode: Clutter.AnimationMode.EASE_OUT_CUBIC});
            label.ease({opacity: 255, duration: FLY_MS, delay: late, mode: Clutter.AnimationMode.EASE_OUT_EXPO});
            return {
                x, scale_x: 1, scale_y: 1,
                duration: FLY_MS, delay: late, mode: Clutter.AnimationMode.EASE_OUT_QUAD,
            };
        });
    }

    /** Removes the words that are still flying. */
    stop() {
        this._sky.destroy_all_children();
        this._sky.hide();
    }

    /** Removes it from the screen. */
    destroy() {
        this.stop();
        this._sky.destroy();
    }

    /**
     * @param {string} text - the text
     * @param {object|null} cursor - where the app says its text cursor is
     * @param {Function} send - starts most of the way of a word that is where it is in the
     *     text, and returns the rest of it for ease
     * @returns {Promise} done when all are there; at once if someone wants no animations
     */
    async _fly(text, cursor, send) {
        this.stop();
        const window = global.display.focus_window?.get_frame_rect();
        if (!window || !St.Settings.get().enable_animations)
            return;
        const end = this._endOfText(cursor, window);
        const words = wordPlaces(text, end, window).slice(0, MOST_WORDS);
        this._sky.show();
        const labels = words.map(({word, x, y}) => {
            const label = new St.Label({
                text: word, style_class: 'yap-man-flying', style: `font-size: ${Math.round(end.height * 0.78)}px;`,
            });
            label.set_pivot_point(0.5, 0.5);
            this._sky.add_child(label);
            label.set_position(Math.round(x), Math.round(y));
            return label;
        });
        await Promise.all(labels.map((label, n) => new Promise(resolve => {
            const delay = Math.round(n / labels.length * SPREAD_MS);
            label.ease({...send(label, delay), onStopped: resolve});
        })));
        labels.forEach(label => label.destroy());
        if (this._sky.get_n_children() === 0)
            this._sky.hide();
    }

    /**
     * @param {object|null} cursor - where the app says its text cursor is
     * @param {Mtk.Rectangle} window - where its window is
     * @returns {{x: number, y: number, height: number}} the end of the last line of text
     */
    _endOfText(cursor, window) {
        if (!cursor)
            return {x: window.x + window.width / 2, y: window.y + window.height * DOWN, height: HEIGHT};
        const {x, y, width, height} = onStage(cursor);
        if (height <= HIGHEST)
            return {x, y, height};
        return {x: x + width, y: y + height - HEIGHT, height: HEIGHT};
    }
}
