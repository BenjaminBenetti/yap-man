// What a text usually looks like, next to how high its cursor is.
const LETTER = 0.44;
const LINE = 1.25;

// How much of a text there are words for.
const LINES = 9;
const LETTERS = 90;

// How far lines stay from the edge of the window.
const MARGIN = 24;

/**
 * Guesses where the words of a text are on the screen. An app only tells where its
 * text cursor is, which is at the end of the text here.
 *
 *   x── Hi Sam,
 *   │   the new build is ready for testing. Please try
 *   │   the login page first▏ ◄─ end
 *
 * @param {string} text - the text; its last lines count
 * @param {{x: number, y: number, height: number}} end - where the text cursor is
 * @param {{x: number, y: number, width: number}} area - the window
 * @returns {{word: string, x: number, y: number}[]} the words, the last one first
 */
export function wordPlaces(text, end, area) {
    const letter = end.height * LETTER;
    const longest = Math.min(LETTERS, Math.max(Math.floor((area.width - 2 * MARGIN) / letter), 1));
    const lines = text.trimEnd().split('\n').flatMap(line => wrap(line, longest)).slice(-LINES).reverse();
    const left = Math.max(end.x - (lines[0]?.length ?? 0) * letter, area.x + MARGIN);
    return lines
        .map((line, above) => ({line, y: end.y - above * end.height * LINE}))
        .filter(({y}) => y >= area.y)
        .flatMap(({line, y}) => [...line.matchAll(/\S+/g)].reverse()
            .map(found => ({word: found[0], x: left + found.index * letter, y})));
}

/**
 * @param {string} line - a line of any length
 * @param {number} longest - how many letters fit
 * @returns {string[]} the lines that it takes
 */
function wrap(line, longest) {
    const lines = [''];
    for (const word of line.split(' ')) {
        const last = lines.at(-1);
        if (last && last.length + 1 + word.length > longest)
            lines.push(word);
        else
            lines[lines.length - 1] = last ? `${last} ${word}` : word;
    }
    return lines;
}
