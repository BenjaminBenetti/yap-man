import GLib from 'gi://GLib';

// How long nothing has to happen.
const QUIET_MS = 20000;

/**
 * Tells when someone only watches a full-screen window, and has not used computer
 * control for a while.
 *
 *   touch, or full screen on or off ─► 20 seconds ─► quiet, if it is full screen
 *
 * Only the monitor with the sign counts.
 */
export class QuietWatch {
    /**
     * @param {Function} isFullScreen - tells whether a full-screen window is behind the sign
     * @param {Function} onChange - called when it has become quiet, or is no longer because
     *     the window is not full screen any more
     */
    constructor(isFullScreen, onChange) {
        this._isFullScreen = isFullScreen;
        this._onChange = onChange;
        this._isQuiet = false;
        this._timer = 0;
    }

    /**
     * @returns {boolean} whether it is quiet now
     */
    get isQuiet() {
        return this._isQuiet;
    }

    /** Starts watching. */
    start() {
        this.stop();
        global.display.connectObject('in-fullscreen-changed', () => this.follow(), this);
        this.touch();
    }

    /** Stops watching. */
    stop() {
        global.display.disconnectObject(this);
        this._stopTimer();
        this._isQuiet = false;
    }

    /** Starts the time over, because something happened. */
    touch() {
        this._stopTimer();
        this._isQuiet = false;
        this._timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, QUIET_MS, () => {
            this._timer = 0;
            this._isQuiet = this._isFullScreen();
            if (this._isQuiet)
                this._onChange();
            return GLib.SOURCE_REMOVE;
        });
    }

    /** Starts the time over when a window went full screen, or back, or the sign to another monitor. */
    follow() {
        // The window may have been on another monitor.
        if (this._isQuiet === this._isFullScreen())
            return;
        const wasQuiet = this._isQuiet;
        this.touch();
        if (wasQuiet)
            this._onChange();
    }

    /** Forgets the time. */
    _stopTimer() {
        if (this._timer)
            GLib.source_remove(this._timer);
        this._timer = 0;
    }
}
