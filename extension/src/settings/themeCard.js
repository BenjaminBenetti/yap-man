import Gdk from 'gi://Gdk';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';
import Pango from 'gi://Pango';

import {colorsOf} from '../theme/colors.js';
import {FAMILIES} from '../theme/palettes.js';

/**
 * @param {string} id - of a theme
 * @returns {string} the CSS class of its cards
 */
function classOf(id) {
    return `yap-man-theme-${id}`;
}

/** Has GTK know what the cards of all themes look like, once. */
export function addCardStyle() {
    const provider = new Gtk.CssProvider();
    provider.load_from_string(`
        .yap-man-card {
            padding: 9px 12px; border-radius: 5px;
            font-family: "Adwaita Mono", monospace; font-size: 12px;
        }
        .yap-man-choice:checked { box-shadow: inset 0 0 0 2px var(--accent-color); }
        ${FAMILIES.flatMap(({themes}) => themes).map(({id, palette}) => {
        const {background, text, frame} = colorsOf(palette);
        return `.${classOf(id)} { background: ${background}; color: ${text}; border: 1px solid ${frame}; }`;
    }).join('\n')}`);
    Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(), provider,
        Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION);
}

/**
 * What a theme looks like, in small. Needs addCardStyle.
 *
 *   ┌─────────────┐
 *   │ listening   │
 *   │ so I said ▅ │
 *   │ ■ ■ ■ ■ ■   │
 *   └─────────────┘
 */
export const ThemeCard = GObject.registerClass(
class YapManThemeCard extends Gtk.Label {
    /**
     * @param {object} theme - one from palettes.js
     * @param {boolean} [isTiny] - whether there is only room for the colors
     */
    _init({id, palette}, isTiny = false) {
        const {accent, text, dim, red, yellow, green, blue} = colorsOf(palette);
        const paint = (color, words) => `<span foreground="${color}">${words}</span>`;
        const samples = [accent, red, yellow, green, blue].map(color => paint(color, '■')).join(' ');
        super._init({
            css_classes: ['yap-man-card', classOf(id)],
            use_markup: true,
            ellipsize: Pango.EllipsizeMode.END,
            xalign: 0,
            label: isTiny ? samples
                : `<b>${paint(accent, 'listening')}</b>\n${paint(text, 'so I said')} ${paint(red, '▅')}\n` +
                    `${paint(dim, '$ ')}${samples}`,
        });
    }
});
