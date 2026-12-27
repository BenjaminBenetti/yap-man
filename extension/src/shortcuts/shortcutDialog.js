import Clutter from 'gi://Clutter';
import GObject from 'gi://GObject';
import Shell from 'gi://Shell';

import * as Dialog from 'resource:///org/gnome/shell/ui/dialog.js';
import * as ModalDialog from 'resource:///org/gnome/shell/ui/modalDialog.js';

import {describeKeys, readKeys} from './keys.js';

/**
 * Asks for the keys of a shortcut. No other shortcut works while it is there, so that all
 * keys get here. Escape closes it.
 */
export const ShortcutDialog = GObject.registerClass(
class YapManShortcutDialog extends ModalDialog.ModalDialog {
    /**
     * @param {object} options - what to ask for
     * @param {string} options.title - what the shortcut is called
     * @param {string[]} options.current - the keys that it has now
     * @param {Function} options.refuse - returns why keys cannot be used, or null if they can
     * @param {Function} options.onChosen - called with the new keys: none turns the shortcut off
     */
    _init({title, current, refuse, onChosen}) {
        super._init({actionMode: Shell.ActionMode.NONE});
        this._refuse = refuse;
        this._onChosen = onChosen;
        const now = current.length > 0 ? `Now it is ${current.map(describeKeys).join(' or ')}.` : 'Now it has no keys.';
        this._content = new Dialog.MessageDialogContent({title: `Press the new keys for ${title}`, description: now});
        this.contentLayout.add_child(this._content);
        this.addButton({label: 'Cancel', action: () => this.close()});
        if (current.length > 0)
            this.addButton({label: 'Turn Off', action: () => this._choose([])});
    }

    /**
     * @param {Clutter.Event} event - something that happens to the window or what is in it
     * @returns {boolean} whether it goes no further
     */
    vfunc_captured_event(event) {
        const type = event.type();
        if (type !== Clutter.EventType.KEY_PRESS && type !== Clutter.EventType.KEY_RELEASE)
            return super.vfunc_captured_event(event);
        const keys = type === Clutter.EventType.KEY_PRESS ? readKeys(event) : null;
        if (keys && this.state !== ModalDialog.State.CLOSING)
            this._press(keys);
        return Clutter.EVENT_STOP;
    }

    /**
     * @param {object} keys - the keys that were pressed, from readKeys
     */
    _press(keys) {
        if (keys.symbol === Clutter.KEY_Escape && keys.modifiers === 0) {
            this.close();
            return;
        }
        const problem = this._refuse(keys);
        if (problem)
            this._content.description = `${describeKeys(keys.accelerator)}: ${problem}`;
        else
            this._choose([keys.accelerator]);
    }

    /**
     * @param {string[]} keys - the new keys
     */
    _choose(keys) {
        this._onChosen(keys);
        this.close();
    }
});
