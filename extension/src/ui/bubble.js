import Clutter from 'gi://Clutter';
import GObject from 'gi://GObject';
import Mtk from 'gi://Mtk';
import Pango from 'gi://Pango';
import St from 'gi://St';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {allWindows} from '../glass/backdrop.js';
import {Glass} from '../glass/glass.js';
import {monitorInUse} from './monitorInUse.js';

// How far from the bottom of the monitor.
const MARGIN = 48;

const RADIUS = 26;

const FADE_MS = 140;

// How many letters of a draft there is room for.
const LONGEST = 240;

// What it says while there are no words yet.
const HINTS = {listening: 'Listening', working: 'Finishing'};

/**
 * Shows what is being said at the bottom of the monitor in use, on glass.
 *
 *   ╭────────────────────────────────╮
 *   │ so I think we should do that a │
 *   │ bit later ▅                    │
 *   ╰────────────────────────────────╯
 *
 * The sign is not part of the text, since the words must not move with the voice:
 * another font draws it, which can be higher. There is always room for it on the
 * right, and from there it moves to the last word.
 */
export const Bubble = GObject.registerClass(
class YapManBubble extends St.BoxLayout {
    /** Creates it hidden. */
    _init() {
        super._init({visible: false, reactive: false, opacity: 0, style_class: 'yap-man-bubble'});
        // A row asks for its width first otherwise, and has no room for a second line.
        this.request_mode = Clutter.RequestMode.HEIGHT_FOR_WIDTH;
        this._isLeaving = false;
        this._words = new St.Label({x_expand: true});
        this._words.clutter_text.set({
            line_wrap: true,
            line_wrap_mode: Pango.WrapMode.WORD_CHAR,
            ellipsize: Pango.EllipsizeMode.NONE,
        });
        this._sign = new St.Label({y_align: Clutter.ActorAlign.END});
        this._sign.clutter_text.ellipsize = Pango.EllipsizeMode.NONE;
        this.add_child(this._words);
        this.add_child(this._sign);
        this._isOnTop = false;
        this.connect('notify::visible', () => this._stayOnTop(this.visible));
        this.connect('destroy', () => this._stayOnTop(false));
        Main.layoutManager.addTopChrome(this);
        new Glass(allWindows(), {radius: RADIUS}).follow(this);
    }

    /**
     * Shows text and a sign at the bottom of the monitor with the focused window, or
     * above the line that is being typed if that is there.
     *
     * @param {string} text - the draft; an empty one shows a hint
     * @param {string} sign - the block or the spinner
     * @param {string} state - listening or working
     * @param {object|null} cursor - where the text cursor is: x, y, width and height
     */
    showDraft(text, sign, state, cursor) {
        const letters = [...text];
        const end = letters.length > LONGEST ? `…${letters.slice(-LONGEST).join('')}` : text;
        this._words.style_class = end ? null : 'yap-man-hint';
        this._say(end || HINTS[state]);
        this._sign.style_class = `yap-man-sign yap-man-${state}`;
        this._sign.text = sign;
        this._appear();
        const area = Main.layoutManager.getWorkAreaForMonitor(monitorInUse());
        const [, width] = this.get_preferred_width(-1);
        const [, height] = this.get_preferred_height(width);
        const bottom = area.y + area.height - height - MARGIN;
        const line = cursor ? this._onStage(cursor) : null;
        const gap = line ? line.height * 1.5 : 0;
        const isInTheWay = line && line.y + line.height + gap > bottom && line.y - gap < bottom + height;
        this.set_position(
            Math.round(area.x + (area.width - width) / 2),
            Math.round(isInTheWay ? line.y - gap - height : bottom));
    }

    /**
     * Puts the sign right after the last word.
     *
     * @param {Clutter.ActorBox} box - where the bubble goes
     */
    vfunc_allocate(box) {
        super.vfunc_allocate(box);
        const [isKnown, end] = this._words.clutter_text.position_to_coords(-1);
        this._sign.translation_x = isKnown ? Math.min(Math.round(end - this._words.width), 0) : 0;
    }

    /**
     * @param {string} words - what to say
     */
    _say(words) {
        if (words === this._words.text)
            return;
        this._words.text = words;
        // Without this it can keep the size of the words before.
        this._words.clutter_text.queue_relayout();
    }

    /** Fades away. */
    dismiss() {
        if (!this.visible || this._isLeaving)
            return;
        this._isLeaving = true;
        this.ease({
            opacity: 0,
            duration: FADE_MS,
            mode: Clutter.AnimationMode.EASE_OUT_QUAD,
            onComplete: () => this.hide(),
        });
    }

    /** Fades in, unless it is there already. */
    _appear() {
        if (this.visible && !this._isLeaving)
            return;
        this._isLeaving = false;
        this.remove_all_transitions();
        this.show();
        this.ease({opacity: 255, duration: FADE_MS, mode: Clutter.AnimationMode.EASE_OUT_QUAD});
    }

    /**
     * @param {object} cursor - where the app says its text cursor is: x, y, width and height
     * @returns {Mtk.Rectangle} where that is on the stage
     */
    _onStage(cursor) {
        const place = new Mtk.Rectangle({
            x: cursor.x, y: cursor.y, width: cursor.width, height: cursor.height,
        });
        return global.display.focus_window?.protocol_to_stage_rect(place) ?? place;
    }

    /**
     * GNOME sends a window that covers the whole screen straight to the monitor,
     * without anything on top. A maximized window does when the top bar is hidden.
     *
     * @param {boolean} on - whether to be drawn on top of such windows too
     */
    _stayOnTop(on) {
        if (this._isOnTop === on)
            return;
        this._isOnTop = on;
        if (on)
            global.compositor.disable_unredirect();
        else
            global.compositor.enable_unredirect();
    }
});
