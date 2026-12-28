import Clutter from 'gi://Clutter';
import St from 'gi://St';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {shares} from '../theme/color.js';
import {theme} from '../theme/theme.js';
import {shortestLine} from './placement.js';

// Room around it, for the shadow of the lines.
const MARGIN = 8;

const ROUNDNESS = 4;

// The square at the end of the line.
const END = 8;

// The line is drawn twice, to be seen on anything: wide and like the notes, then in its color.
const STROKES = [
    {width: 5, name: 'background', opacity: 0.6},
    {width: 2, name: 'accent', opacity: 1},
];

const APPEAR_MS = 320;

/** A ring around something on the screen, and a line from there to its note. */
export class Pointer {
    /** Creates it hidden. */
    constructor() {
        this._actor = new St.DrawingArea({reactive: false, visible: false, opacity: 0});
        this._actor.connect('repaint', () => this._draw());
        theme.connectObject('changed', () => this._actor.queue_repaint(), this._actor);
        Main.layoutManager.addTopChrome(this._actor);
    }

    /**
     * @param {object} target - what to put the ring around: x, y, width, height on the stage
     * @param {object} note - where the note is, like target
     */
    point(target, note) {
        const left = Math.floor(Math.min(target.x, note.x)) - MARGIN;
        const top = Math.floor(Math.min(target.y, note.y)) - MARGIN;
        this._ring = {...target, x: target.x - left, y: target.y - top};
        this._line = shortestLine(target, note)?.map(([x, y]) => [x - left, y - top]);
        this._actor.set_position(left, top);
        this._actor.set_size(
            Math.ceil(Math.max(target.x + target.width, note.x + note.width)) + MARGIN - left,
            Math.ceil(Math.max(target.y + target.height, note.y + note.height)) + MARGIN - top);
        this._actor.queue_repaint();
    }

    /** Lets people see it. */
    appear() {
        this._actor.show();
        this._actor.ease({opacity: 255, duration: APPEAR_MS, mode: Clutter.AnimationMode.EASE_OUT_QUAD});
    }

    /** Removes it from the screen. */
    destroy() {
        this._actor.destroy();
    }

    /** Draws it. */
    _draw() {
        const context = this._actor.get_context();
        for (const {width, name, opacity} of STROKES) {
            context.setSourceRGBA(...shares(theme.colors[name]), opacity);
            context.setLineWidth(width);
            traceRing(context, this._ring);
            context.stroke();
            if (!this._line)
                continue;
            const [start, end] = this._line;
            context.moveTo(...start);
            context.lineTo(...end);
            context.stroke();
            const size = END + width / 2;
            context.rectangle(end[0] - size / 2, end[1] - size / 2, size, size);
            context.fill();
        }
        context.$dispose();
    }
}

/**
 * @param {object} context - where to draw, from Cairo
 * @param {object} ring - a rectangle with round corners: x, y, width, height
 */
function traceRing(context, {x, y, width, height}) {
    const radius = Math.min(ROUNDNESS, width / 2, height / 2);
    const quarter = Math.PI / 2;
    context.newSubPath();
    context.arc(x + width - radius, y + radius, radius, -quarter, 0);
    context.arc(x + width - radius, y + height - radius, radius, 0, quarter);
    context.arc(x + radius, y + height - radius, radius, quarter, 2 * quarter);
    context.arc(x + radius, y + radius, radius, 2 * quarter, 3 * quarter);
    context.closePath();
}
