import {EventEmitter} from 'resource:///org/gnome/shell/misc/signals.js';

import {colorsOf} from './colors.js';
import {DEFAULT_THEME, themeOf} from './palettes.js';

const KEY = 'color-theme';

/**
 * The colors in use:
 *
 *   setting ─► Theme ─► 'changed' ─┬─► ShellStyle: signs and the menu
 *                                  ├─► Glass: the panes
 *                                  └─► Panels: the pages on them
 */
class Theme extends EventEmitter {
    /** Starts out with the usual ones. */
    constructor() {
        super();
        this._use(DEFAULT_THEME);
    }

    /**
     * @returns {object} the color for each purpose, see colorsOf
     */
    get colors() {
        return this._colors;
    }

    /**
     * Uses the theme that is chosen in the settings, from now on.
     *
     * @param {Gio.Settings} settings - the extension's settings
     */
    follow(settings) {
        settings.connectObject(`changed::${KEY}`, () => this._use(settings.get_string(KEY)), this);
        this._use(settings.get_string(KEY));
    }

    /**
     * @param {Gio.Settings} settings - what to follow no longer
     */
    unfollow(settings) {
        settings.disconnectObject(this);
    }

    /**
     * @param {string} id - the theme
     */
    _use(id) {
        this._colors = colorsOf(themeOf(id).palette);
        this.emit('changed');
    }
}

/** The one that everything on the screen goes by. */
export const theme = new Theme();
