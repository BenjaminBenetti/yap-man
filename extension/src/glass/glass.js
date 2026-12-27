import Clutter from 'gi://Clutter';
import GObject from 'gi://GObject';
import Shell from 'gi://Shell';

import {Lens} from './lens.js';

// Room around the pane, for its shadow.
const MARGIN = 30;

const BLUR = 34;

/**
 * A pane of glass. It shows what is behind it, blurred and bent at the rim. GNOME
 * can only blur a rectangle, so this draws what is behind once more, blurs that,
 * and cuts the pane out of it:
 *
 *   backdrop ─► blur ─► lens
 */
export const Glass = GObject.registerClass(
class YapManGlass extends Clutter.Actor {
    /**
     * @param {Clutter.Actor} backdrop - draws the whole stage, or as much of it as is behind
     * @param {number} radius - of the corners, at most
     */
    _init(backdrop, radius) {
        super._init({reactive: false, clip_to_allocation: true});
        this._radius = radius;
        this._backdrop = backdrop;
        this._blurred = new Clutter.Actor({clip_to_allocation: true});
        this._blurred.add_child(backdrop);
        this._blurred.add_effect(new Shell.BlurEffect({
            mode: Shell.BlurMode.ACTOR, radius: BLUR, brightness: 1,
        }));
        this.add_child(this._blurred);
        this._lens = new Lens(MARGIN);
        this.add_effect(this._lens);
    }

    /**
     * Puts it behind an actor, and keeps it there: it moves, grows, fades and goes with it.
     *
     * @param {Clutter.Actor} actor - what is on the glass; it has a parent
     */
    follow(actor) {
        actor.get_parent().insert_child_below(this, actor);
        const {X, Y, WIDTH, HEIGHT} = Clutter.BindCoordinate;
        for (const [coordinate, offset] of [[X, -MARGIN], [Y, -MARGIN], [WIDTH, 2 * MARGIN], [HEIGHT, 2 * MARGIN]])
            this.add_constraint(new Clutter.BindConstraint({source: actor, coordinate, offset}));
        for (const property of ['visible', 'opacity'])
            actor.bind_property(property, this, property, GObject.BindingFlags.SYNC_CREATE);
        actor.connect('destroy', () => this.destroy());
    }

    /**
     * Fills a place inside its parent.
     *
     * @param {object} place - where the pane goes: x, y, width, height
     */
    fill({x, y, width, height}) {
        this.set_position(x - MARGIN, y - MARGIN);
        this.set_size(width + 2 * MARGIN, height + 2 * MARGIN);
    }

    /**
     * Shows the part of the backdrop that is right behind.
     *
     * @param {Clutter.ActorBox} box - where it goes
     */
    vfunc_allocate(box) {
        this.set_allocation(box);
        const [width, height] = box.get_size();
        this._blurred.allocate(new Clutter.ActorBox({x1: 0, y1: 0, x2: width, y2: height}));
        this._lens.setShape(width, height, Math.min(this._radius, height / 2 - MARGIN, width / 2 - MARGIN));
        const [left, top] = this._parentOnStage();
        this._backdrop.translation_x = -(left + box.x1);
        this._backdrop.translation_y = -(top + box.y1);
    }

    /**
     * @returns {number[]} where its parent is on the stage, as if it was not being animated
     */
    _parentOnStage() {
        let [x, y] = [0, 0];
        for (let parent = this.get_parent(); parent; parent = parent.get_parent()) {
            x += parent.allocation.x1;
            y += parent.allocation.y1;
        }
        return [x, y];
    }
});
