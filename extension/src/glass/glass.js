import Clutter from 'gi://Clutter';
import GObject from 'gi://GObject';
import Shell from 'gi://Shell';

import {stagePictures} from '../ui/stagePicture.js';
import {Lens} from './lens.js';
import {Tone} from './tone.js';

// Room around the pane, for its shadow.
const MARGIN = 30;

const CLEAR = 5;

// On actors on glass, while it is light. See stylesheet.css.
const LIGHT_CLASS = 'yap-man-light';

/**
 * A pane of glass. It shows what is behind it, blurred and bent at the rim. GNOME
 * can only blur a rectangle, so this draws what is behind once more, blurs that,
 * and cuts the pane out of it:
 *
 *   backdrop ─► blur ─► pane
 */
export const Glass = GObject.registerClass(
class YapManGlass extends Clutter.Actor {
    /**
     * @param {Clutter.Actor} backdrop - draws the whole stage, or as much of it as is behind
     * @param {object} look - how it looks
     * @param {number} look.radius - of the corners, at most
     * @param {number} [look.blur] - how much to blur what is behind: more behind more text
     * @param {number} [look.margin] - room around it for its shadow
     * @param {Function} [look.Material] - what it is made of, a kind of Pane
     */
    _init(backdrop, {radius, blur = CLEAR, margin = MARGIN, Material = Lens}) {
        super._init({reactive: false, clip_to_allocation: true});
        this._radius = radius;
        this._margin = margin;
        this._backdrop = backdrop;
        this._blurred = new Clutter.Actor({clip_to_allocation: true});
        this._blurred.add_child(backdrop);
        this._blurred.add_effect(new Shell.BlurEffect({
            mode: Shell.BlurMode.ACTOR, radius: blur, brightness: 1,
        }));
        this.add_child(this._blurred);
        stagePictures.connectObject('taken', () => this._blurred.queue_redraw(), this);
        this._pane = new Material(margin);
        this.add_effect_with_name('pane', this._pane);
        this.connect('resource-scale-changed', () => this.queue_relayout());
        // When only the parent moves, this may not be allocated again.
        this.connect('parent-set', (_, before) => {
            before?.disconnectObject(this);
            this.get_parent()?.connectObject('notify::allocation', () => {
                if (this.has_allocation())
                    this._alignBackdrop();
            }, this);
        });
    }

    /**
     * Puts it behind an actor, and keeps it there: it moves, grows, fades and goes with it.
     * Both turn light where it is light behind them.
     *
     * @param {St.Widget} actor - what is on the glass
     * @param {Clutter.Actor} layer - what that is in, with nothing that is behind the glass
     */
    follow(actor, layer) {
        layer.insert_child_below(this, actor);
        const {X, Y, WIDTH, HEIGHT} = Clutter.BindCoordinate;
        const margin = this._margin;
        for (const [coordinate, offset] of [[X, -margin], [Y, -margin], [WIDTH, 2 * margin], [HEIGHT, 2 * margin]])
            this.add_constraint(new Clutter.BindConstraint({source: actor, coordinate, offset}));
        for (const property of ['visible', 'opacity'])
            actor.bind_property(property, this, property, GObject.BindingFlags.SYNC_CREATE);
        const tone = new Tone(actor, layer, isLight => {
            this.setLight(isLight);
            if (isLight)
                actor.add_style_class_name(LIGHT_CLASS);
            else
                actor.remove_style_class_name(LIGHT_CLASS);
        });
        actor.connect('destroy', () => {
            tone.destroy();
            this.destroy();
        });
    }

    /**
     * @param {boolean} isLight - whether it is for black text, and not for white text
     */
    setLight(isLight) {
        this._pane.setLight(isLight);
    }

    /**
     * Fills a place inside its parent.
     *
     * @param {object} place - where the pane goes: x, y, width, height
     */
    fill({x, y, width, height}) {
        const margin = this._margin;
        this.set_position(x - margin, y - margin);
        this.set_size(width + 2 * margin, height + 2 * margin);
    }

    /**
     * @param {Clutter.ActorBox} box - where it goes
     */
    vfunc_allocate(box) {
        this.set_allocation(box);
        const [width, height] = box.get_size();
        this._blurred.allocate(new Clutter.ActorBox({x1: 0, y1: 0, x2: width, y2: height}));
        const radius = Math.min(this._radius, height / 2 - this._margin, width / 2 - this._margin);
        this._pane.setShape(width, height, radius, this.get_resource_scale());
        this._alignBackdrop();
    }

    /** Shows the part of the backdrop that is right behind. */
    _alignBackdrop() {
        const [left, top] = this._parentOnStage();
        const {x1, y1} = this.allocation;
        this._backdrop.translation_x = -(left + x1);
        this._backdrop.translation_y = -(top + y1);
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
