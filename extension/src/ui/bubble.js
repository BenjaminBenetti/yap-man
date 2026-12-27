import GLib from 'gi://GLib';
import GObject from 'gi://GObject';
import Mtk from 'gi://Mtk';
import Pango from 'gi://Pango';
import St from 'gi://St';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

const MARGIN = 32;

// Apps give a text cursor that ends a bit above the bottom of the letters.
const BELOW = 5;

// How many letters of a draft there is room for.
const LONGEST = 240;
const COLORS = {listening: '#ff6b6b', working: '#f6c945'};

/**
 * Shows the draft on top of apps that cannot show it themselves, and the block
 * alone at the text cursor while hands-free mode waits for someone to talk.
 */
export const Bubble = GObject.registerClass(
class YapManBubble extends St.Label {
    /** Creates it hidden. */
    _init() {
        super._init({visible: false, reactive: false});
        this.clutter_text.set({
            line_wrap: true,
            line_wrap_mode: Pango.WrapMode.WORD_CHAR,
            ellipsize: Pango.EllipsizeMode.NONE,
        });
        this._isOnTop = false;
        this.connect('notify::visible', () => this._stayOnTop(this.visible));
        this.connect('destroy', () => this._stayOnTop(false));
        Main.layoutManager.addTopChrome(this);
    }

    /**
     * Shows text and a sign at the bottom of the focused window.
     *
     * @param {string} text - the draft
     * @param {string} sign - the block or the spinner
     * @param {string} state - listening or working
     */
    showDraft(text, sign, state) {
        const letters = [...text];
        const end = letters.length > LONGEST ? `…${letters.slice(-LONGEST).join('')}` : text;
        this._setStyle('yap-man-bubble', null);
        this.clutter_text.set_markup(
            `${GLib.markup_escape_text(end, -1)}${end ? ' ' : ''}<span foreground="${COLORS[state]}">${sign}</span>`);
        this.show();
        const area = global.display.focus_window?.get_frame_rect() ??
            Main.layoutManager.getWorkAreaForMonitor(Main.layoutManager.primaryIndex);
        const [, width] = this.get_preferred_width(-1);
        const [, height] = this.get_preferred_height(width);
        this.set_position(
            Math.round(area.x + (area.width - width) / 2),
            Math.round(area.y + area.height - height - MARGIN));
    }

    /**
     * Shows a sign right after the text cursor.
     *
     * @param {object} cursor - where the text cursor is: x, y, width and height
     * @param {string} sign - the block
     */
    showAt(cursor, sign) {
        this._setStyle('yap-man-at-cursor', `font-size: ${Math.round(cursor.height * 0.75)}px;`);
        this.text = sign;
        this.show();
        const focus = global.display.focus_window;
        const place = new Mtk.Rectangle({
            x: cursor.x, y: cursor.y, width: cursor.width, height: cursor.height,
        });
        const {x, y, width, height} = focus ? focus.protocol_to_stage_rect(place) : place;
        const [, ownHeight] = this.get_preferred_height(-1);
        this.set_position(Math.round(x + width + 3), Math.round(y + height - ownHeight + BELOW));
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

    /**
     * Changes the style only if it is another one: that also resets the colors.
     *
     * @param {string} name - the style class
     * @param {string|null} style - more style
     */
    _setStyle(name, style) {
        if (this.style_class !== name)
            this.style_class = name;
        if (this.style !== style)
            this.style = style;
    }
});
