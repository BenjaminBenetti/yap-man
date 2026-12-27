import GLib from 'gi://GLib';

/** Waits that all end at once when there is nothing left to wait for. */
export class Waits {
    /** Starts with none. */
    constructor() {
        this._waits = new Map();
        this._isOver = false;
    }

    /**
     * @returns {boolean} whether destroy was called
     */
    get isOver() {
        return this._isOver;
    }

    /**
     * @param {number} ms - how long to wait
     * @returns {Promise} done after that time, or rejected by destroy
     */
    wait(ms) {
        return new Promise((resolve, reject) => {
            if (this._isOver) {
                reject(new Error('stopped'));
                return;
            }
            const id = GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => {
                this._waits.delete(id);
                resolve();
                return GLib.SOURCE_REMOVE;
            });
            this._waits.set(id, reject);
        });
    }

    /** Ends them. */
    destroy() {
        this._isOver = true;
        for (const [id, stop] of this._waits) {
            GLib.source_remove(id);
            stop(new Error('stopped'));
        }
        this._waits.clear();
    }
}
