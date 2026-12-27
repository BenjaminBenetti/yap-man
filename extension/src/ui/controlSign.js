import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GObject from 'gi://GObject';
import Pango from 'gi://Pango';
import St from 'gi://St';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

// How far from the top of the monitor.
const MARGIN = 14;

const FADE_MS = 160;
const PULSE_MS = 700;
const DIMMED = 90;

const LOGO_SIZE = 26;
const ICON_SIZE = 18;

/** What each thing it can be doing looks like: an icon, a color and words. */
const LOOKS = {
    starting: {icon: 'content-loading-symbolic', color: 'thinking', label: 'Getting ready', pulses: true},
    listening: {icon: 'audio-input-microphone-symbolic', color: 'listening', label: 'Listening'},
    muted: {icon: 'microphone-disabled-symbolic', color: 'muted', label: 'Not listening'},
    thinking: {icon: 'content-loading-symbolic', color: 'thinking', label: 'Thinking', pulses: true},
    answering: {icon: 'user-available-symbolic', color: 'answering', label: 'Answering'},
    using: {icon: 'applications-engineering-symbolic', color: 'using', label: 'Working'},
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
};

/**
 * Shows at the top of the monitor that the computer is being controlled, what the
 * agent is doing, and what it says.
 *
 *   ╭──────────────────────────────╮
 *   │ (YM)  ⌨  Typing              │
 *   │ I opened the page you wanted. │
 *   ╰──────────────────────────────╯
 */
export const ControlSign = GObject.registerClass(
class YapManControlSign extends St.BoxLayout {
    /**
     * @param {string} logo - path of the logo
     */
    _init(logo) {
        super._init({
            visible: false, reactive: false, opacity: 0, style_class: 'yap-man-control',
            orientation: Clutter.Orientation.VERTICAL,
        });
        const row = new St.BoxLayout({style_class: 'yap-man-control-row', x_align: Clutter.ActorAlign.CENTER});
        this._icon = new St.Icon({icon_size: ICON_SIZE, y_align: Clutter.ActorAlign.CENTER});
        this._label = new St.Label({y_align: Clutter.ActorAlign.CENTER});
        row.add_child(new St.Icon({gicon: Gio.icon_new_for_string(logo), icon_size: LOGO_SIZE}));
        row.add_child(this._icon);
        row.add_child(this._label);
        this._answer = new St.Label({style_class: 'yap-man-control-answer', visible: false});
        this._answer.clutter_text.set({
            line_wrap: true,
            line_wrap_mode: Pango.WrapMode.WORD_CHAR,
            ellipsize: Pango.EllipsizeMode.NONE,
        });
        this.add_child(row);
        this.add_child(this._answer);
        this._look = null;
        Main.layoutManager.addTopChrome(this);
    }

    /**
     * @param {string} state - a key of LOOKS
     * @param {string} [tool] - what kind of tool is in use
     * @param {string} [label] - what for
     */
    showState(state, tool, label) {
        const look = LOOKS[state];
        this._icon.icon_name = TOOLS[tool] ?? look.icon;
        this._icon.style_class = `yap-man-control-${look.color}`;
        this._label.text = label ?? look.label;
        if (look !== this._look) {
            this._look = look;
            this._pulse(Boolean(look.pulses));
        }
        this._appear();
        this._place();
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
        this._place();
    }

    /** Fades away. */
    dismiss() {
        this._isLeaving = true;
        this._pulse(false);
        this._look = null;
        this.ease({
            opacity: 0,
            duration: FADE_MS,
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

    /** Moves to the top of the monitor in use, in the middle. */
    _place() {
        // It is -1 for a window that is on no monitor.
        const monitor = global.display.focus_window?.get_monitor() ?? -1;
        const area = Main.layoutManager.getWorkAreaForMonitor(monitor < 0 ? Main.layoutManager.primaryIndex : monitor);
        const [, width] = this.get_preferred_width(-1);
        this.set_position(Math.round(area.x + (area.width - width) / 2), area.y + MARGIN);
    }

    /**
     * @param {boolean} on - whether the icon goes dim and bright again
     */
    _pulse(on) {
        this._icon.remove_all_transitions();
        this._icon.opacity = 255;
        if (!on)
            return;
        this._icon.ease({
            opacity: DIMMED,
            duration: PULSE_MS,
            mode: Clutter.AnimationMode.EASE_IN_OUT_SINE,
            repeatCount: -1,
            autoReverse: true,
        });
    }
});
