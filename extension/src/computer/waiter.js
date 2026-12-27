import GLib from 'gi://GLib';

/** Waits, and can end all waiting at once, so that whoever waits stops there. */
export class Waiter {
    /** Starts with nothing waiting. */
    constructor() {
        this._waits = new Map();
    }

    /**
     * @param {number} ms - how long
     * @returns {Promise} done after that time, or rejected with a Stopped
     */
    wait(ms) {
        return new Promise((resolve, reject) => {
            const id = GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => {
                this._waits.delete(id);
                resolve();
                return GLib.SOURCE_REMOVE;
            });
            this._waits.set(id, reject);
        });
    }

    /**
     * Waits for something to become true, but not forever.
     *
     * @param {Function} isTrue - tells whether it is
     * @param {number} ms - how long at most
     */
    async waitUntil(isTrue, ms) {
        for (const end = GLib.get_monotonic_time() + ms * 1000; GLib.get_monotonic_time() < end && !isTrue();)
            await this.wait(50);
    }

    /** Ends everything that waits. */
    stop() {
        const waits = [...this._waits];
        this._waits.clear();
        for (const [id, reject] of waits) {
            GLib.source_remove(id);
            reject(new Stopped());
        }
    }
}

/** What waiting ends with when it is stopped. */
export class Stopped extends Error {
    /** Says so. */
    constructor() {
        super('stopped');
    }
}
