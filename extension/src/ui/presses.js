import Clutter from 'gi://Clutter';

const PRESSES = [Clutter.EventType.BUTTON_PRESS, Clutter.EventType.TOUCH_BEGIN];

/**
 * Notices when someone presses a mouse button, or touches the screen, wherever that is:
 *
 *   on the wallpaper or in GNOME itself ─► the stage gets to know it
 *   in the window of an app ─────────────► only the app does, but GNOME raises that window
 */
export class Presses {
    /**
     * @param {Function} onPress - called with the event
     */
    constructor(onPress) {
        this._onPress = onPress;
    }

    /** Starts watching. */
    start() {
        this.stop();
        global.stage.connectObject('captured-event', (_stage, event) => {
            this._look(event);
            return Clutter.EVENT_PROPAGATE;
        }, this);
        global.display.list_all_windows().forEach(window => this._watch(window));
        global.display.connectObject('window-created', (_display, window) => this._watch(window), this);
    }

    /** Stops watching. */
    stop() {
        global.stage.disconnectObject(this);
        global.display.disconnectObject(this);
        global.display.list_all_windows().forEach(window => window.disconnectObject(this));
    }

    /**
     * @param {Meta.Window} window - a window of any app
     */
    _watch(window) {
        // A program can raise a window too. Then there is no event.
        window.connectObject('raised', () => this._look(Clutter.get_current_event()), this);
    }

    /**
     * @param {Clutter.Event|null} event - anything that happens
     */
    _look(event) {
        if (event && PRESSES.includes(event.type()))
            this._onPress(event);
    }
}
