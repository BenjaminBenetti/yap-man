import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import {getPointerWatcher} from 'resource:///org/gnome/shell/ui/pointerWatcher.js';

// How often to look where the mouse is, while it moves.
const LOOK_MS = 100;

/** Knows which monitor the mouse is on, and tells when it has gone to another one. */
export class MouseMonitor {
    /**
     * @param {Function} onChange - called when the mouse is on another monitor, or when the
     *     monitors are not where they were
     */
    constructor(onChange) {
        this._onChange = onChange;
        this._watch = null;
        this._index = this._find();
    }

    /**
     * @returns {number} the monitor; it is only up to date after start
     */
    get index() {
        return this._index;
    }

    /** Starts watching. */
    start() {
        this.stop();
        this._index = this._find();
        this._watch = getPointerWatcher().addWatch(LOOK_MS, () => {
            if (this._index !== this._find())
                this._change();
        });
        Main.layoutManager.connectObject('monitors-changed', () => this._change(), this);
    }

    /** Stops watching. */
    stop() {
        this._watch?.remove();
        this._watch = null;
        Main.layoutManager.disconnectObject(this);
    }

    /** Looks again, and says so. */
    _change() {
        this._index = this._find();
        this._onChange();
    }

    /**
     * @returns {number} the monitor that the mouse is on now
     */
    _find() {
        return global.display.get_current_monitor();
    }
}
