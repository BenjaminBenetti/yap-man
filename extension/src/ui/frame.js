import Clutter from 'gi://Clutter';
import GObject from 'gi://GObject';
import St from 'gi://St';

import {allWindows} from '../glass/backdrop.js';
import {Glass} from '../glass/glass.js';

// Where the title is on the frame. Half of it is above the line; see .yap-man-title in stylesheet.css.
const TITLE_LEFT = 14;
const TITLE_UP = 10;

/**
 * Puts a sign in a box like those of a terminal, with its title on the line:
 *
 *   ┌─ listening ────────────┐
 *   │ so I think we should ▅ │
 *   └────────────────────────┘
 *
 * The box is there when the sign is, and moves, grows, fades and goes with it.
 */
export class Frame {
    /**
     * @param {St.Widget} sign - what is in the box. It leaves room for the title itself.
     * @param {Overlay} overlay - where the sign is
     * @param {string} title - what the box is called
     */
    constructor(sign, overlay, title) {
        const layer = overlay.actor;
        new Glass(allWindows()).follow(sign, layer);
        this._title = new St.Label({text: title, style_class: 'yap-man-title', reactive: false});
        layer.insert_child_above(this._title, sign);
        for (const [coordinate, offset] of [
            [Clutter.BindCoordinate.X, TITLE_LEFT],
            [Clutter.BindCoordinate.Y, -TITLE_UP],
        ])
            this._title.add_constraint(new Clutter.BindConstraint({source: sign, coordinate, offset}));
        for (const property of ['visible', 'opacity'])
            sign.bind_property(property, this._title, property, GObject.BindingFlags.SYNC_CREATE);
        sign.connect('destroy', () => this._title.destroy());
    }

    /**
     * @param {string} title - what the box is called from now on
     */
    setTitle(title) {
        this._title.text = title;
    }
}
