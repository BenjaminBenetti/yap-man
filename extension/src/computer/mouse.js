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

// How long it takes to get somewhere, so that people can follow it.
const GLIDE_STEP_MS = 10;
const SHORTEST_GLIDE_MS = 90;
const LONGEST_GLIDE_MS = 320;
const PIXELS_PER_MS = 9;

const REMEMBERED_PRESSES = 8;

/** Moves and clicks the way a real mouse would. */
export class Mouse {
    /**
     * @param {Function} wait - returns a promise that is done after so many ms
     * @param {Function} onPress - called with the place where a button goes down
     */
    constructor(wait, onPress) {
        this._wait = wait;
        this._onPress = onPress;
        this._presses = [];
        const seat = global.stage.get_context().get_backend().get_default_seat();
        this._device = seat.create_virtual_device(Clutter.InputDeviceType.POINTER_DEVICE);
    }

    /**
     * @param {Clutter.Event} event - a button that went down
     * @returns {boolean} whether it was this mouse, and not a person
     */
    isMine(event) {
        return this._presses.includes(event.get_time());
    }

    /**
     * Glides somewhere: slowly at first and at the end.
     *
     * @param {{x: number, y: number}} place - where to, on the stage
     */
    async move(place) {
        const [x, y] = global.get_pointer();
        const distance = Math.hypot(place.x - x, place.y - y);
        const time = distance < 1 ? 0 : Math.min(SHORTEST_GLIDE_MS + distance / PIXELS_PER_MS, LONGEST_GLIDE_MS);
        const start = GLib.get_monotonic_time();
        for (let part = 0; part < 1;) {
            part = time ? Math.min((GLib.get_monotonic_time() - start) / 1000 / time, 1) : 1;
            const way = part * part * (3 - 2 * part);
            this._put({x: x + (place.x - x) * way, y: y + (place.y - y) * way});
            if (part < 1)
                await this._wait(GLIDE_STEP_MS);
        }
    }

    /**
     * @param {{x: number, y: number}} place - where, on the stage
     * @param {number} button - a Clutter.BUTTON_* value
     * @param {number} times - how often
     */
    async click(place, button, times) {
        await this.move(place);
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
        await this.move(from);
        await this._wait(BEFORE_PRESS_MS);
        await this._whilePressed(Clutter.BUTTON_PRIMARY, async () => {
            await this._wait(BEFORE_PRESS_MS);
            for (let step = 1; step <= DRAG_STEPS; step++) {
                const part = step / DRAG_STEPS;
                this._put({x: from.x + (to.x - from.x) * part, y: from.y + (to.y - from.y) * part});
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
        await this.move(place);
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
     * @param {{x: number, y: number}} place - where the pointer is from now on
     */
    _put({x, y}) {
        this._device.notify_absolute_motion(GLib.get_monotonic_time(), x, y);
    }

    /**
     * Holds a button down, and lets go of it whatever happens.
     *
     * @param {number} button - a Clutter.BUTTON_* value
     * @param {Function} act - what to do meanwhile; returns a promise
     */
    async _whilePressed(button, act) {
        const [x, y] = global.get_pointer();
        this._onPress({x, y});
        const time = GLib.get_monotonic_time();
        // Events have the time in ms.
        this._presses = [Math.floor(time / 1000), ...this._presses].slice(0, REMEMBERED_PRESSES);
        this._device.notify_button(time, button, Clutter.ButtonState.PRESSED);
        try {
            await act();
        } finally {
            this._device?.notify_button(GLib.get_monotonic_time(), button, Clutter.ButtonState.RELEASED);
        }
    }
}
