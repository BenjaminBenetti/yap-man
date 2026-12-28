// Room between panels, and between them and the edge of the monitor.
const GAP = 16;

const WIDTH = 760;
const WIDTH_ASIDE = 420;
const NARROWEST = 160;
const LOWEST = 60;

// How much of the monitor one in the middle may take.
const MOST = 0.86;

/** Where a panel can go by name: how far to the right and how far down, from 0 to 1. */
const PLACES = new Map([
    ['top left', [0, 0]], ['top', [0.5, 0]], ['top right', [1, 0]],
    ['left', [0, 0.5]], ['center', [0.5, 0.5]], ['right', [1, 0.5]],
    ['bottom left', [0, 1]], ['bottom', [0.5, 1]], ['bottom right', [1, 1]],
]);

/** The place that is all of the monitor. */
export const FULL = 'full';

/** The place of a panel that nobody chose one for. */
export const CENTER = 'center';

/**
 * @param {string} place - what someone calls a place
 * @returns {boolean} whether there is one
 */
export function isPlace(place) {
    return place === FULL || PLACES.has(place);
}

/**
 * @param {object} panel - where it goes: place, or area, which is x, y, width and height in
 *     percent; and maybe width and height in pixels
 * @param {object} monitor - all of its monitor, and the part without the top bar: whole and free
 * @returns {{width: number, maxHeight: number, height: (number|undefined)}} how large it is. One
 *     without a height is as high as its page, up to maxHeight.
 */
export function roomFor(panel, {whole, free}) {
    if (panel.area || panel.place === FULL) {
        const {width, height} = panel.area ? partOf(free, panel.area) : whole;
        return {width, height, maxHeight: height};
    }
    const most = panel.place === CENTER ? MOST : 1;
    const [widest, highest] = [free.width, free.height]
        .map(length => Math.round(Math.min(length * most, length - 2 * GAP)));
    const width = within(panel.width ?? (panel.place === CENTER ? WIDTH : WIDTH_ASIDE), NARROWEST, widest);
    const height = panel.height && within(panel.height, LOWEST, highest);
    return {width, height, maxHeight: height ?? highest};
}

/**
 * Finds the places of all panels on one monitor. Those with the same place share it: in the
 * middle they are side by side, and at the sides one below the other, beginning at the edge
 * of the monitor. What does not fit goes in a second line, further in. If there is no room
 * at all, they cover each other.
 *
 * One that a person dragged is where they left it. As long as it covers a part of the place that
 * it had, that stays free, so that the others do not move below it. After that, they close up.
 *
 *   ┌──────────────────────────┐
 *   │ [top left 1]   [right 1] │
 *   │ [top left 2]   [right 2] │
 *   │                          │
 *   │   [bottom 1] [bottom 2]  │
 *   └──────────────────────────┘
 *
 * @param {object[]} panels - for each place or area, and size: its width and height; and for one
 *     that was dragged also dropped: how far from the corner of the monitor it is, x and y
 * @param {object} monitor - see roomFor
 * @returns {{x: number, y: number}[]} where each of them goes
 */
export function arrange(panels, monitor) {
    const dropped = new Map(panels.filter(panel => panel.dropped)
        .map(panel => [panel, spotOf(panel, monitor)]));
    const first = share(panels, monitor);
    const isAway = panel => dropped.has(panel) &&
        !isOverlapping({...first.get(panel), ...panel.size}, {...dropped.get(panel), ...panel.size});
    const spots = share(panels.filter(panel => !isAway(panel)), monitor);
    return panels.map(panel => dropped.get(panel) ?? spots.get(panel));
}

/**
 * @param {object} one - an area: x, y, width and height
 * @param {object} other - see one
 * @returns {boolean} whether one is on top of a part of the other
 */
export function isOverlapping(one, other) {
    return one.x < other.x + other.width && other.x < one.x + one.width &&
        one.y < other.y + other.height && other.y < one.y + one.height;
}

/**
 * @param {object} panel - one that a person dragged, see arrange
 * @param {object} monitor - see roomFor
 * @returns {{x: number, y: number}} where it is: where they left it, but not over the edge
 */
function spotOf({dropped, size}, {whole, free}) {
    return {
        x: within(whole.x + dropped.x, free.x, Math.max(free.x + free.width - size.width, free.x)),
        y: within(whole.y + dropped.y, free.y, Math.max(free.y + free.height - size.height, free.y)),
    };
}

/**
 * Finds the places of panels that nobody dragged.
 *
 * @param {object[]} panels - see arrange
 * @param {object} monitor - see roomFor
 * @returns {Map<object, {x: number, y: number}>} where each of them goes
 */
function share(panels, {whole, free}) {
    const inner = {
        x: free.x + GAP, y: free.y + GAP, width: free.width - 2 * GAP, height: free.height - 2 * GAP,
    };
    const found = new Map();
    for (const [place, [right, down]] of PLACES) {
        const sharing = panels.filter(panel => !panel.area && panel.place === place);
        const sizes = sharing.map(({size}) => size);
        const isRow = right === 0.5;
        const spots = isRow
            ? flow(sizes, ['width', 'height'], inner, right, down)
            : flow(sizes, ['height', 'width'], inner, down, right);
        spots.forEach((spot, index) => {
            const [x, y] = isRow ? spot : spot.toReversed();
            const {width, height} = sizes[index];
            found.set(sharing[index], {
                x: inner.x + within(x, 0, Math.max(inner.width - width, 0)),
                y: inner.y + within(y, 0, Math.max(inner.height - height, 0)),
            });
        });
    }
    return new Map(panels.map(panel => {
        const {x, y} = found.get(panel) ?? (panel.area ? partOf(free, panel.area) : whole);
        return [panel, {x, y}];
    }));
}

/**
 * Puts things one after the other, in as many lines as it takes.
 *
 * @param {object[]} sizes - width and height of each
 * @param {string[]} sides - which of the two is along the line, and which across
 * @param {object} room - width and height of what they have to be in
 * @param {number} start - where in the room a line goes: 0 at its beginning, 1 at its end
 * @param {number} edge - the same for the lines together; the first one is the closest to it
 * @returns {number[][]} for each, how far along and across it is
 */
function flow(sizes, [along, across], room, start, edge) {
    const lines = [];
    sizes.forEach((size, index) => {
        let line = lines.at(-1);
        if (!line || line.length + GAP + size[along] > room[along]) {
            line = {indexes: [], length: -GAP, depth: 0};
            lines.push(line);
        }
        line.indexes.push(index);
        line.length += GAP + size[along];
        line.depth = Math.max(line.depth, size[across]);
    });
    const spots = [];
    const depth = lines.reduce((sum, line) => sum + GAP + line.depth, -GAP);
    let acrossNow = Math.max(room[across] - depth, 0) * edge;
    for (const line of edge === 1 ? lines.reverse() : lines) {
        let alongNow = Math.max(room[along] - line.length, 0) * start;
        for (const index of start === 1 ? line.indexes.reverse() : line.indexes) {
            spots[index] = [alongNow, acrossNow + (line.depth - sizes[index][across]) * edge];
            alongNow += GAP + sizes[index][along];
        }
        acrossNow += GAP + line.depth;
    }
    return spots;
}

/**
 * @param {object} free - the part of a monitor for panels
 * @param {number[]} area - x, y, width and height, in percent of that
 * @returns {object} the same in pixels, with a gap to what is beside it
 */
function partOf(free, [x, y, width, height]) {
    const at = (start, length, percent) => start + GAP / 2 + (length - GAP) * percent / 100;
    const [left, right] = [x, x + width].map(percent => at(free.x, free.width, percent));
    const [top, bottom] = [y, y + height].map(percent => at(free.y, free.height, percent));
    const corner = {x: Math.round(left + GAP / 2), y: Math.round(top + GAP / 2)};
    return {
        ...corner,
        width: Math.round(right - GAP / 2) - corner.x, height: Math.round(bottom - GAP / 2) - corner.y,
    };
}

/**
 * @param {number} value - any number
 * @param {number} least - the smallest that is allowed
 * @param {number} most - the largest that is allowed, which counts more than least
 * @returns {number} the closest that is allowed
 */
function within(value, least, most) {
    return Math.round(Math.min(Math.max(value, least), most));
}
