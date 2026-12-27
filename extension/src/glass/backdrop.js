import Clutter from 'gi://Clutter';
import GObject from 'gi://GObject';

/**
 * @returns {Clutter.Actor} all windows and the wallpaper, for glass that is on top of them
 */
export function allWindows() {
    return new Clutter.Clone({source: global.window_group});
}

/**
 * All that is behind one window: a clone of all windows would be in itself.
 */
export const BehindWindow = GObject.registerClass(
class YapManBehindWindow extends Clutter.Actor {
    /**
     * @param {Clutter.Actor} window - the actor of the window
     */
    _init(window) {
        super._init();
        this._window = window;
        global.window_group.connectObject(
            'child-added', () => this._update(),
            'child-removed', () => this._update(), this);
        global.display.connectObject('restacked', () => this._update(), this);
        this._update();
    }

    /** Draws each window that is below this one, in their order. */
    _update() {
        this.destroy_all_children();
        for (const actor of global.window_group.get_children()) {
            if (actor === this._window)
                return;
            const clone = new Clutter.Clone({source: actor});
            clone.add_constraint(new Clutter.BindConstraint({
                source: actor, coordinate: Clutter.BindCoordinate.POSITION,
            }));
            actor.bind_property('visible', clone, 'visible', GObject.BindingFlags.SYNC_CREATE);
            this.add_child(clone);
        }
    }
});
