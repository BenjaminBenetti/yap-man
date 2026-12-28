import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import St from 'gi://St';

import {fade} from './color.js';
import {theme} from './theme.js';

/**
 * Everything that stylesheet.css leaves out. GNOME's stylesheets have no variables.
 *
 * @param {object} colors - the color for each purpose
 * @returns {string} the stylesheet
 */
function styleOf(colors) {
    const hover = `background-color: ${fade(colors.accent, 0.12)}; color: ${colors.accent};`;
    const on = `background-color: ${colors.accent}; color: ${colors.onAccent};`;
    return `
.yap-man-listening { color: ${colors.red}; }
.yap-man-working { color: ${colors.yellow}; }
.yap-man-muted { color: ${colors.dim}; }
/* The top bar is GNOME's, and has its colors. */
.system-status-icon.yap-man-listening { color: ${colors.barRed}; }
.system-status-icon.yap-man-working { color: ${colors.barYellow}; }
.yap-man-title, .yap-man-flying { background-color: ${colors.title}; color: ${colors.accent}; }
.yap-man-bubble, .yap-man-control { color: ${colors.text}; }
.yap-man-hint, .yap-man-control-tool { color: ${colors.dim}; }
.yap-man-control-error { color: ${colors.red}; }
.yap-man-control-background { border-top: 1px solid ${colors.line}; color: ${colors.dim}; }
.yap-man-control-mark { border: 1px solid ${colors.frame}; background-color: ${fade(colors.background, 0.92)}; }
.yap-man-control-mark.yap-man-muted { color: ${colors.text}; }
.yap-man-ripple { border: 2px solid ${colors.accent}; background-color: ${fade(colors.accent, 0.2)}; }

.yap-man-plate-rim { background-color: rgba(0, 0, 0, ${colors.rim}); }
.yap-man-plate { border: 1px solid ${colors.frame}; background-color: ${colors.background}; }
.yap-man-plate-full { background-color: ${colors.background}; }

.popup-menu-content.yap-man-menu {
    border: 1px solid ${colors.frame};
    background-color: ${colors.raised};
    color: ${colors.text};
}
.yap-man-menu .popup-menu-item { color: ${colors.text}; }
.yap-man-menu .popup-menu-item:hover, .yap-man-menu .popup-menu-item:selected { ${hover} }
.yap-man-menu .popup-separator-menu-item-separator { background-color: ${colors.line}; }
.yap-man-menu .toggle-switch { background-color: ${colors.track}; }
.yap-man-menu .toggle-switch .handle { background-color: ${colors.dim}; }
.yap-man-menu .toggle-switch:checked { ${on} }
.yap-man-menu .toggle-switch:checked .handle { background-color: ${colors.onAccent}; }
.yap-man-choice { border: 1px solid ${colors.line}; }
.yap-man-choice-button { color: ${colors.dim}; }
.yap-man-choice-button:hover, .yap-man-choice-button:focus { ${hover} }
.yap-man-choice-button:checked { ${on} }
`;
}

/** Gives the signs and the menu the colors of the theme, by way of a stylesheet that it writes. */
export class ShellStyle {
    /** Colors them, now and whenever the theme changes. */
    constructor() {
        this._file = Gio.File.new_build_filenamev([GLib.get_user_runtime_dir(), 'yap-man-theme.css']);
        this._context = St.ThemeContext.get_for_stage(global.stage);
        theme.connectObject('changed', () => this._load(), this);
        this._load();
    }

    /** Takes the colors away. */
    destroy() {
        theme.disconnectObject(this);
        this._unload();
    }

    /** Writes the stylesheet, and has GNOME use it instead of the one before. */
    _load() {
        this._unload();
        this._file.replace_contents(new TextEncoder().encode(styleOf(theme.colors)), null, false,
            Gio.FileCreateFlags.PRIVATE, null);
        this._context.get_theme().load_stylesheet(this._file);
    }

    /** Has GNOME forget the stylesheet. */
    _unload() {
        this._context.get_theme().unload_stylesheet(this._file);
    }
}
