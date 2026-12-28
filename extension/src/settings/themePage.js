import Adw from 'gi://Adw';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

import {FAMILIES, themeOf} from '../theme/palettes.js';
import {ThemeCard} from './themeCard.js';

const PER_ROW = 3;

/** A page of the settings window with a card for each color theme, of which one is on. */
export const ThemePage = GObject.registerClass(
class YapManThemePage extends Adw.NavigationPage {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     * @param {string} key - the text setting with the ID of the theme
     */
    _init(settings, key) {
        super._init({title: 'Color theme'});
        this._settings = settings;
        this._key = key;
        this._buttons = new Map();
        const page = new Adw.PreferencesPage();
        FAMILIES.forEach(family => page.add(this._createGroup(family)));
        const view = new Adw.ToolbarView({content: page});
        view.add_top_bar(new Adw.HeaderBar());
        this.set_child(view);
        const chosen = this._buttons.get(themeOf(settings.get_string(key)).id);
        chosen.active = true;
        // That scrolls to it, too.
        this.connect('shown', () => chosen.grab_focus());
    }

    /**
     * @param {object} family - one from palettes.js
     * @returns {Adw.PreferencesGroup} its cards, below its name
     */
    _createGroup({name, themes}) {
        const group = new Adw.PreferencesGroup({title: name});
        const cards = new Gtk.Grid({column_homogeneous: true, row_spacing: 6, column_spacing: 6});
        themes.forEach((theme, index) =>
            cards.attach(this._createButton(theme), index % PER_ROW, Math.floor(index / PER_ROW), 1, 1));
        // The cards of a small family are not larger than the others.
        for (let column = themes.length; column < PER_ROW; column++)
            cards.attach(new Gtk.Box(), column, 0, 1, 1);
        group.add(cards);
        return group;
    }

    /**
     * @param {object} theme - one from palettes.js
     * @returns {Gtk.ToggleButton} its card and its name, to click on
     */
    _createButton(theme) {
        const box = new Gtk.Box({orientation: Gtk.Orientation.VERTICAL, spacing: 6, margin_top: 4, margin_bottom: 2});
        box.append(new ThemeCard(theme));
        box.append(new Gtk.Label({label: theme.name}));
        const [first] = this._buttons.values();
        const button = new Gtk.ToggleButton({
            child: box, group: first ?? null, css_classes: ['flat', 'yap-man-choice'],
        });
        button.connect('toggled', () => {
            if (button.active)
                this._settings.set_string(this._key, theme.id);
        });
        this._buttons.set(theme.id, button);
        return button;
    }
});
