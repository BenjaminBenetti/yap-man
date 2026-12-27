import GLib from 'gi://GLib';

import {isLight} from './brightness.js';

const EVERY_MS = 600;

/** Watches how light it is behind an actor on glass, for as long as that is there. */
export class Tone {
    /**
     * @param {Clutter.Actor} actor - what is on the glass
     * @param {Clutter.Actor} layer - what to look through: the layer that both are in
     * @param {Function} onChange - called with whether it is light there, when that changes
     */
    constructor(actor, layer, onChange) {
        this._actor = actor;
        this._layer = layer;
        this._onChange = onChange;
        this._isLight = false;
        this._isLooking = false;
        this._timer = 0;
        this._handler = actor.connect('notify::visible', () => this._update());
        this._update();
    }

    /** Stops watching. */
    destroy() {
        this._actor.disconnect(this._handler);
        this._stop();
        this._actor = null;
    }

    /** Watches while the actor is there. */
    _update() {
        this._stop();
        if (!this._actor.visible)
            return;
        // Not at once: it does not have its place yet.
        this._timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, 1, () => {
            this._look();
            this._timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT_IDLE, EVERY_MS, () => {
                this._look();
                return GLib.SOURCE_CONTINUE;
            });
            return GLib.SOURCE_REMOVE;
        });
    }

    /** Looks once. */
    async _look() {
        if (this._isLooking || !this._actor.has_allocation())
            return;
        this._isLooking = true;
        try {
            const [x, y] = this._actor.get_transformed_position();
            const {width, height} = this._actor;
            const light = await isLight({x, y, width, height}, this._layer, this._isLight);
            if (this._actor && light !== this._isLight) {
                this._isLight = light;
                this._onChange(light);
            }
        } catch (error) {
            console.error('yap-man: looking behind the glass failed', error);
        } finally {
            this._isLooking = false;
        }
    }

    /** Stops the timer. */
    _stop() {
        if (this._timer)
            GLib.source_remove(this._timer);
        this._timer = 0;
    }
}
