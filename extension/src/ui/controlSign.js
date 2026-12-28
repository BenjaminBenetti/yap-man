import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GObject from 'gi://GObject';
import Pango from 'gi://Pango';
import St from 'gi://St';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {Frame} from './frame.js';

// How far from the top of the monitor.
const MARGIN = 20;

const TITLE = 'yap man';

const FADE_MS = 160;
const SLOW_FADE_MS = 500;
const PULSE_MS = 700;
const DIMMED = 90;

const LOGO_SIZE = 24;
const ICON_SIZE = 16;
const SMALL_ICON_SIZE = 14;

/** What each thing it can be doing looks like: the color of the logo, an icon and words. */
const LOOKS = {
    starting: {color: 'working', icon: 'content-loading-symbolic', label: 'Getting ready', pulses: true},
    listening: {color: 'listening', label: 'Listening'},
    muted: {color: 'muted', label: ''},
    thinking: {color: 'working', icon: 'content-loading-symbolic', label: 'Thinking', pulses: true},
    answering: {color: 'working', label: 'Answering'},
    using: {color: 'working', icon: 'applications-engineering-symbolic', label: 'Working'},
};

/** The icons of the tools; see internal/agent/tool.go. */
const TOOLS = {
    look: 'view-reveal-symbolic',
    mouse: 'input-mouse-symbolic',
    keys: 'input-keyboard-symbolic',
    app: 'view-app-grid-symbolic',
    wait: 'content-loading-symbolic',
    shell: 'utilities-terminal-symbolic',
    read: 'text-x-generic-symbolic',
    write: 'document-edit-symbolic',
    search: 'system-search-symbolic',
    web: 'web-browser-symbolic',
    present: 'x-office-presentation-symbolic',
    annotate: 'mail-flag-symbolic',
    talk: 'mail-send-symbolic',
};

/** What the work in the background looks like while it uses no tool. */
const BACKGROUND = {icon: 'content-loading-symbolic', label: 'Thinking'};

/**
 * Shows at the top of a monitor that the computer is being controlled, what the
 * agent is doing, and what it says. The logo has the colors that it has in the top bar,
 * and a slash while nobody is heard. When there is nothing else to say, that is all.
 *
 *   ┌─ yap man ─────────────────────┐
 *   │ (YM)  ⌨  Typing               │
 *   │ I opened the page you wanted. │
 *   │ ───────────────────────────── │
 *   │ >_  Running make test         │  what goes on in the background
 *   └───────────────────────────────┘
 */
export const ControlSign = GObject.registerClass(
class YapManControlSign extends St.BoxLayout {
    /**
     * @param {Overlay} overlay - where to show it
     * @param {string} logo - path of the logo that takes on colors
     * @param {string} mutedLogo - path of the one with a slash
     */
    _init(overlay, logo, mutedLogo) {
        super._init({
            visible: false, reactive: false, opacity: 0, style_class: 'yap-man-control',
            orientation: Clutter.Orientation.VERTICAL,
        });
        const row = new St.BoxLayout({style_class: 'yap-man-control-row'});
        [this._plainLogo, this._mutedLogo] = [logo, mutedLogo].map(path => Gio.icon_new_for_string(path));
        this._logo = new St.Icon({gicon: this._plainLogo, icon_size: LOGO_SIZE});
        this._icon = new St.Icon({
            icon_size: ICON_SIZE, y_align: Clutter.ActorAlign.CENTER, style_class: 'yap-man-control-tool',
        });
        this._label = new St.Label({y_align: Clutter.ActorAlign.CENTER});
        row.add_child(this._logo);
        row.add_child(this._icon);
        row.add_child(this._label);
        this._answer = new St.Label({style_class: 'yap-man-control-answer', visible: false});
        this._answer.clutter_text.set({
            line_wrap: true,
            line_wrap_mode: Pango.WrapMode.WORD_CHAR,
            ellipsize: Pango.EllipsizeMode.NONE,
        });
        this._background = new St.BoxLayout({style_class: 'yap-man-control-background', visible: false});
        this._backgroundIcon = new St.Icon({icon_size: SMALL_ICON_SIZE, y_align: Clutter.ActorAlign.CENTER});
        this._backgroundLabel = new St.Label({y_align: Clutter.ActorAlign.CENTER});
        this._background.add_child(this._backgroundIcon);
        this._background.add_child(this._backgroundLabel);
        this.add_child(row);
        this.add_child(this._answer);
        this.add_child(this._background);
        this._look = null;
        this._monitor = Main.layoutManager.primaryIndex;
        overlay.add(this);
        new Frame(this, overlay, TITLE);
    }

    /**
     * Goes to a monitor. If it can be seen, it fades in there.
     *
     * @param {number} monitor - which one
     */
    moveTo(monitor) {
        const isOther = monitor !== this._monitor;
        this._monitor = monitor;
        // One that fades away does that where it is.
        if (!this.visible || this._isLeaving)
            return;
        this._place();
        if (!isOther)
            return;
        this.opacity = 0;
        this.ease({opacity: 255, duration: FADE_MS, mode: Clutter.AnimationMode.EASE_OUT_QUAD});
    }

    /**
     * @param {string} state - a key of LOOKS
     * @param {string} [tool] - what kind of tool is in use
     * @param {string} [label] - what for
     */
    showState(state, tool, label) {
        const look = LOOKS[state];
        const icon = TOOLS[tool] ?? look.icon;
        this._logo.style_class = `yap-man-${look.color}`;
        this._icon.visible = Boolean(icon);
        this._icon.icon_name = icon ?? null;
        this._label.text = label ?? look.label;
        this._label.visible = this._label.text !== '';
        if (look !== this._look) {
            this._look = look;
            this._pulse(Boolean(look.pulses));
        }
        this._appear();
        this._place();
    }

    /**
     * Shows work that goes on beside the rest, the next time that the state is shown.
     *
     * @param {object} work - what is being done: state, tool and label
     */
    showBackground({state, tool, label}) {
        this._background.visible = state !== 'idle';
        this._backgroundIcon.icon_name = TOOLS[tool] ?? BACKGROUND.icon;
        this._backgroundLabel.text = label ?? BACKGROUND.label;
    }

    /**
     * @param {boolean} isMuted - whether nobody is heard, whatever the agent does
     */
    setMuted(isMuted) {
        this._logo.gicon = isMuted ? this._mutedLogo : this._plainLogo;
    }

    /**
     * @param {string} text - what the agent says; an empty one says nothing
     * @param {boolean} [isError] - whether it is about something that went wrong
     */
    say(text, isError = false) {
        this._answer.style_class = `yap-man-control-answer${isError ? ' yap-man-control-error' : ''}`;
        this._answer.text = text;
        this._answer.visible = text !== '';
        // Without this it can keep the size of the words before.
        this._answer.clutter_text.queue_relayout();
        if (this.visible)
            this._place();
    }

    /**
     * Fades away.
     *
     * @param {boolean} [isSlow] - whether nobody asked for it, so that it should not catch the eye
     */
    dismiss(isSlow = false) {
        if (!this.visible)
            return;
        this._isLeaving = true;
        this._pulse(false);
        this._look = null;
        this.ease({
            opacity: 0,
            duration: isSlow ? SLOW_FADE_MS : FADE_MS,
            mode: Clutter.AnimationMode.EASE_OUT_QUAD,
            onComplete: () => {
                this.hide();
                this.say('');
            },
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

    /** Goes to the top of its monitor, in the middle. */
    _place() {
        const area = Main.layoutManager.getWorkAreaForMonitor(this._monitor);
        const [, width] = this.get_preferred_width(-1);
        this.set_position(Math.round(area.x + (area.width - width) / 2), area.y + MARGIN);
    }

    /**
     * @param {boolean} on - whether the logo goes dim and bright again
     */
    _pulse(on) {
        this._logo.remove_all_transitions();
        this._logo.opacity = 255;
        if (!on)
            return;
        this._logo.ease({
            opacity: DIMMED,
            duration: PULSE_MS,
            mode: Clutter.AnimationMode.EASE_IN_OUT_SINE,
            repeatCount: -1,
            autoReverse: true,
        });
    }
});
