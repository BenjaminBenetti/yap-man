import Clutter from 'gi://Clutter';
import GLib from 'gi://GLib';

/** Presses keys the way a real keyboard would, in whatever has keyboard focus. */
export class VirtualKeyboard {
    /** Creates the virtual device. */
    constructor() {
        const seat = global.stage.get_context().get_backend().get_default_seat();
        this._device = seat.create_virtual_device(Clutter.InputDeviceType.KEYBOARD_DEVICE);
    }

    /**
     * Presses the keys in order and lets go of them in reverse, like a shortcut.
     *
     * @param {...number} keyvals - Clutter.KEY_* values
     */
    press(...keyvals) {
        for (const keyval of keyvals)
            this._notify(keyval, Clutter.KeyState.PRESSED);
        for (const keyval of keyvals.reverse())
            this._notify(keyval, Clutter.KeyState.RELEASED);
    }

    /** Removes the virtual device. */
    destroy() {
        this._device?.run_dispose();
        this._device = null;
    }

    /**
     * @param {number} keyval - a Clutter.KEY_* value
     * @param {Clutter.KeyState} state - pressed or released
     */
    _notify(keyval, state) {
        this._device?.notify_keyval(GLib.get_monotonic_time(), keyval, state);
    }
}
