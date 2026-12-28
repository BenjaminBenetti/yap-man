import Adw from 'gi://Adw';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

import {FAMILIES, themeOf} from '../theme/palettes.js';
import {addCardStyle, ThemeCard} from './themeCard.js';
import {ThemePage} from './themePage.js';

const KEY = 'color-theme';

/** The part of the settings window about what Yap Man looks like. */
export const LookGroup = GObject.registerClass(
class YapManLookGroup extends Adw.PreferencesGroup {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     */
    _init(settings) {
        super._init({title: 'Look'});
        addCardStyle();
        this._settings = settings;
        this._row = new Adw.ActionRow({title: 'Color theme', activatable: true});
        this._card = new Adw.Bin({valign: Gtk.Align.CENTER});
        this._row.add_suffix(this._card);
        this._row.add_suffix(new Gtk.Image({icon_name: 'go-next-symbolic'}));
        this._row.connect('activated', () => this.get_root().push_subpage(new ThemePage(settings, KEY)));
        this.add(this._row);
        const changed = settings.connect(`changed::${KEY}`, () => this._show());
        this.connect('destroy', () => settings.disconnect(changed));
        this._show();
    }

    /** Shows the theme that is chosen. */
    _show() {
        const theme = themeOf(this._settings.get_string(KEY));
        const family = FAMILIES.find(({themes}) => themes.includes(theme));
        this._row.subtitle = `${family.name}: ${theme.name}`;
        this._card.child = new ThemeCard(theme, true);
    }
});
