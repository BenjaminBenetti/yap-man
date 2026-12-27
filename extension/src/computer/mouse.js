import Clutter from 'gi://Clutter';
import GLib from 'gi://GLib';

const DIRECTIONS = {
    up: Clutter.ScrollDirection.UP,
    down: Clutter.ScrollDirection.DOWN,
    left: Clutter.ScrollDirection.LEFT,
    right: Clutter.ScrollDirection.RIGHT,
};

// Apps have to notice that the mouse moved before a button goes down.
const BEFORE_PRESS_MS = 40;
const PRESSED_MS = 30;
const BETWEEN_CLICKS_MS = 60;
const DRAG_STEPS = 12;
const DRAG_STEP_MS = 16;
const NOTCH_MS = 12;

/** Moves and clicks the way a real mouse would. */
export class Mouse {
    /**
     * @param {Function} wait - returns a promise that is done after so many ms
     */
    constructor(wait) {
        this._wait = wait;
        const seat = global.stage.get_context().get_backend().get_default_seat();
        this._device = seat.create_virtual_device(Clutter.InputDeviceType.POINTER_DEVICE);
    }

    /**
     * @param {{x: number, y: number}} place - where to, on the stage
     */
    move({x, y}) {
        this._device.notify_absolute_motion(GLib.get_monotonic_time(), x, y);
    }

    /**
     * @param {{x: number, y: number}} place - where, on the stage
     * @param {number} button - a Clutter.BUTTON_* value
     * @param {number} times - how often
     */
    async click(place, button, times) {
        this.move(place);
        await this._wait(BEFORE_PRESS_MS);
        for (let n = 0; n < times; n++) {
            if (n > 0)
                await this._wait(BETWEEN_CLICKS_MS);
            await this._whilePressed(button, () => this._wait(PRESSED_MS));
        }
    }

    /**
     * @param {{x: number, y: number}} from - where it starts, on the stage
     * @param {{x: number, y: number}} to - where it ends
     */
    async drag(from, to) {
        this.move(from);
        await this._wait(BEFORE_PRESS_MS);
        await this._whilePressed(Clutter.BUTTON_PRIMARY, async () => {
            await this._wait(BEFORE_PRESS_MS);
            for (let step = 1; step <= DRAG_STEPS; step++) {
                const part = step / DRAG_STEPS;
                this.move({x: from.x + (to.x - from.x) * part, y: from.y + (to.y - from.y) * part});
                await this._wait(DRAG_STEP_MS);
            }
            await this._wait(BEFORE_PRESS_MS);
        });
    }

    /**
     * @param {{x: number, y: number}} place - where, on the stage
     * @param {string} direction - up, down, left or right
     * @param {number} notches - how far to turn the wheel
     */
    async scroll(place, direction, notches) {
        this.move(place);
        await this._wait(BEFORE_PRESS_MS);
        for (let n = 0; n < notches; n++) {
            this._device.notify_discrete_scroll(GLib.get_monotonic_time(), DIRECTIONS[direction],
                Clutter.ScrollSource.WHEEL);
            await this._wait(NOTCH_MS);
        }
    }

    /** Removes the virtual device. */
    destroy() {
        this._device?.run_dispose();
        this._device = null;
    }

    /**
     * Holds a button down, and lets go of it whatever happens.
     *
     * @param {number} button - a Clutter.BUTTON_* value
     * @param {Function} act - what to do meanwhile; returns a promise
     */
    async _whilePressed(button, act) {
        this._device.notify_button(GLib.get_monotonic_time(), button, Clutter.ButtonState.PRESSED);
        try {
            await act();
        } finally {
            this._device?.notify_button(GLib.get_monotonic_time(), button, Clutter.ButtonState.RELEASED);
        }
    }
}
