import Atk from 'gi://Atk';
import Clutter from 'gi://Clutter';
import GObject from 'gi://GObject';
import St from 'gi://St';

import * as PopupMenu from 'resource:///org/gnome/shell/ui/popupMenu.js';

/** A line in a menu with a few buttons side by side, of which one is on: a switch with more than two positions. */
export const ChoiceMenuItem = GObject.registerClass(
class YapManChoiceMenuItem extends PopupMenu.PopupBaseMenuItem {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     * @param {string} key - the text setting that is chosen
     * @param {string} label - what the choice is about
     * @param {string[][]} choices - the value and the name of each choice
     */
    _init(settings, key, label, choices) {
        // The buttons are what can be pressed, not the line.
        super._init({activate: false, hover: false, can_focus: false});
        this.add_child(new St.Label({text: label, x_expand: true, y_align: Clutter.ActorAlign.CENTER}));
        const box = new St.BoxLayout({style_class: 'yap-man-choice'});
        this.add_child(box);
        this._buttons = new Map(choices.map(([value, name]) => {
            const button = new St.Button({
                label: name,
                style_class: 'yap-man-choice-button',
                can_focus: true,
                accessible_role: Atk.Role.RADIO_BUTTON,
            });
            button.connect('clicked', () => settings.set_string(key, value));
            box.add_child(button);
            return [value, button];
        }));
        settings.connectObject(`changed::${key}`, () => this._show(settings.get_string(key)), this);
        this._show(settings.get_string(key));
    }

    /**
     * @param {string} chosen - the value whose button is on
     */
    _show(chosen) {
        for (const [value, button] of this._buttons)
            button.checked = value === chosen;
    }
});
