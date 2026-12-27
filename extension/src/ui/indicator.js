import GObject from 'gi://GObject';
import Gio from 'gi://Gio';
import St from 'gi://St';

import * as PanelMenu from 'resource:///org/gnome/shell/ui/panelMenu.js';
import * as PopupMenu from 'resource:///org/gnome/shell/ui/popupMenu.js';

import {ChoiceMenuItem} from './choiceMenuItem.js';

const STATES = ['idle', 'listening', 'working'];

// Two letters need a bit more room than the usual 16.
const ICON_SIZE = 20;

/** Yap Man's icon in the top bar: its color shows what Yap Man is doing, and its menu has the switches. */
export const Indicator = GObject.registerClass({
    Signals: {
        'hands-free-toggled': {param_types: [GObject.TYPE_BOOLEAN]},
        'control-toggled': {param_types: [GObject.TYPE_BOOLEAN]},
        'conversation-requested': {},
        'settings-requested': {},
    },
}, class YapManIndicator extends PanelMenu.Button {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     * @param {string} icon - path of the icon
     */
    _init(settings, icon) {
        super._init(0.5, 'Yap Man');
        this._icon = new St.Icon({
            gicon: Gio.icon_new_for_string(icon),
            style_class: 'system-status-icon',
            icon_size: ICON_SIZE,
        });
        this.add_child(this._icon);
        this.menu.box.add_style_class_name('yap-man-menu');

        this._addSettingSwitch(settings, 'hold-to-talk', 'Hold space to talk');
        this._handsFree = new PopupMenu.PopupSwitchMenuItem('Hands-free', false);
        this._handsFree.connect('toggled', (_item, on) => this.emit('hands-free-toggled', on));
        this.menu.addMenuItem(this._handsFree);
        this._control = new PopupMenu.PopupSwitchMenuItem('Computer control', false);
        this._control.connect('toggled', (_item, on) => this.emit('control-toggled', on));
        this.menu.addMenuItem(this._control);
        this._addButton('New conversation', 'document-new-symbolic', 'conversation-requested');
        this.menu.addMenuItem(new PopupMenu.PopupSeparatorMenuItem());
        this._addSettingSwitch(settings, 'press-enter', 'Press Enter when hands-free');
        this.menu.addMenuItem(new ChoiceMenuItem(settings, 'wording', 'Clean up', [
            ['as-said', 'Off'],
            ['tidy', 'Tidy'],
            ['convey', 'Convey'],
        ]));
        this.menu.addMenuItem(new PopupMenu.PopupSeparatorMenuItem());
        this._addButton('Settings', 'emblem-system-symbolic', 'settings-requested');
        this.showState('idle', false);
    }

    /**
     * @param {string} state - idle, listening or working
     * @param {boolean} handsFree - whether hands-free mode is on
     */
    showState(state, handsFree) {
        for (const name of STATES)
            this._icon.remove_style_class_name(`yap-man-${name}`);
        this._icon.add_style_class_name(`yap-man-${state}`);
        this._handsFree.setToggleState(handsFree);
    }

    /**
     * @param {boolean} on - whether the computer is being controlled
     */
    showControl(on) {
        this._control.setToggleState(on);
    }

    /**
     * @param {string} label - what the button says
     * @param {string} icon - the name of its icon
     * @param {string} signal - what is emitted when it is clicked
     */
    _addButton(label, icon, signal) {
        const item = new PopupMenu.PopupImageMenuItem(label, icon);
        item.connect('activate', () => this.emit(signal));
        this.menu.addMenuItem(item);
    }

    /**
     * @param {Gio.Settings} settings - the extension's settings
     * @param {string} key - the setting the switch is for
     * @param {string} label - what the switch says
     */
    _addSettingSwitch(settings, key, label) {
        const item = new PopupMenu.PopupSwitchMenuItem(label, settings.get_boolean(key));
        settings.bind(key, item._switch, 'state', Gio.SettingsBindFlags.DEFAULT);
        this.menu.addMenuItem(item);
    }
});
