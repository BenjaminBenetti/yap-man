// How far a note is from what it is about: near, or further if there is no room.
const GAPS = [30, 80, 160, 280];

// Which sides are nicest, best first.
const SIDES = [[1, 0], [-1, 0], [0, 1], [0, -1], [1, 1], [-1, 1], [1, -1], [-1, -1]];

// How bad each thing is.
const COVERS_NOTE = 6;
const COVERS_TARGET = 4;
const PER_PIXEL_AWAY = 6;
const PER_SIDE = 25;

/**
 * Finds a place for each note: beside what it is about, on the screen, and without
 * covering another note or something else that is pointed at.
 *
 * @param {{target: object, size: object}[]} notes - for each, the area it is about (x, y, width,
 *     height), and how large the note is (width, height)
 * @param {object} area - where they may be: x, y, width, height
 * @returns {{x: number, y: number}[]} where each goes
 */
export function placeNotes(notes, area) {
    const placed = [];
    for (const {target, size} of notes) {
        let best = null;
        for (const gap of GAPS) {
            for (const [index, side] of SIDES.entries()) {
                const note = clamp(beside(target, size, side, gap), area);
                const cost = gap * PER_PIXEL_AWAY + index * PER_SIDE +
                    COVERS_NOTE * placed.reduce((sum, other) => sum + overlap(note, other), 0) +
                    COVERS_TARGET * notes.reduce((sum, other) => sum + overlap(note, other.target), 0);
                if (!best || cost < best.cost)
                    best = {note, cost};
            }
        }
        placed.push(best.note);
    }
    return placed.map(({x, y}) => ({x, y}));
}

/**
 * Finds the shortest line between two areas that do not touch.
 *
 * @param {object} from - x, y, width, height
 * @param {object} to - see from
 * @returns {number[][]|null} its ends, [x, y] each; nothing if they touch
 */
export function shortestLine(from, to) {
    const [x1, x2] = nearest(from.x, from.width, to.x, to.width);
    const [y1, y2] = nearest(from.y, from.height, to.y, to.height);
    return x1 === x2 && y1 === y2 ? null : [[x1, y1], [x2, y2]];
}

/**
 * @param {object} target - what the note is about
 * @param {object} size - how large the note is
 * @param {number[]} side - where to put it: -1, 0 or 1 across and down
 * @param {number} gap - how far away
 * @returns {object} the note: x, y, width, height
 */
function beside(target, {width, height}, [across, down], gap) {
    return {
        x: target.x + (target.width - width) / 2 + across * ((target.width + width) / 2 + gap),
        y: target.y + (target.height - height) / 2 + down * ((target.height + height) / 2 + gap),
        width, height,
    };
}

/**
 * @param {object} note - x, y, width, height
 * @param {object} area - where it has to be
 * @returns {object} the note, moved into the area
 */
function clamp(note, area) {
    return {
        ...note,
        x: Math.max(area.x, Math.min(note.x, area.x + area.width - note.width)),
        y: Math.max(area.y, Math.min(note.y, area.y + area.height - note.height)),
    };
}

/**
 * @param {object} one - x, y, width, height
 * @param {object} other - see one
 * @returns {number} how many pixels are in both
 */
function overlap(one, other) {
    const width = Math.min(one.x + one.width, other.x + other.width) - Math.max(one.x, other.x);
    const height = Math.min(one.y + one.height, other.y + other.height) - Math.max(one.y, other.y);
    return Math.max(width, 0) * Math.max(height, 0);
}

/**
 * @param {number} start1 - where the first range starts
 * @param {number} length1 - how long it is
 * @param {number} start2 - where the second starts
 * @param {number} length2 - how long it is
 * @returns {number[]} the places in both that are nearest to each other; the middle of what
 *     they share if they overlap
 */
function nearest(start1, length1, start2, length2) {
    const [end1, end2] = [start1 + length1, start2 + length2];
    if (end1 < start2)
        return [end1, start2];
    if (end2 < start1)
        return [start1, end2];
    const middle = (Math.max(start1, start2) + Math.min(end1, end2)) / 2;
    return [middle, middle];
}
