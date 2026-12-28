/** Arithmetic with colors, which are written as #rrggbb. */

/**
 * @param {string} color - a color
 * @returns {number[]} how much red, green and blue is in it, from 0 to 1
 */
export function shares(color) {
    return [1, 3, 5].map(at => parseInt(color.slice(at, at + 2), 16) / 255);
}

/**
 * @param {string} from - a color
 * @param {string} to - another one
 * @param {number} share - how far to go from one to the other, from 0 to 1
 * @returns {string} the color there
 */
export function mix(from, to, share) {
    const ends = shares(to);
    return `#${shares(from).map((start, index) => Math.round((start + (ends[index] - start) * share) * 255)
        .toString(16).padStart(2, '0')).join('')}`;
}

/**
 * @param {string} color - a color
 * @param {number} opacity - from 0 to 1
 * @returns {string} what lets that much of it be seen, for a stylesheet
 */
export function fade(color, opacity) {
    return `rgba(${shares(color).map(share => Math.round(share * 255)).join(', ')}, ${opacity})`;
}

/**
 * @param {string} color - a color
 * @returns {number} how bright it looks, from 0 to 1, as WCAG has it
 */
export function brightness(color) {
    const [red, green, blue] = shares(color).map(share =>
        share <= 0.04045 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4);
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

/**
 * @param {string} one - a color
 * @param {string} other - the one next to it
 * @returns {number} how well they can be told apart, from 1 to 21, as WCAG has it
 */
export function contrast(one, other) {
    const [darker, lighter] = [one, other].map(brightness).sort((a, b) => a - b);
    return (lighter + 0.05) / (darker + 0.05);
}

/**
 * @param {string} color - a color for text
 * @param {string} background - what it is on
 * @param {string} clearer - what to go towards if it cannot be read there
 * @param {number} least - how much contrast there has to be
 * @returns {string} the color, or the one closest to it that can be read
 */
export function readable(color, background, clearer, least) {
    for (let percent = 0; percent < 100; percent++) {
        const candidate = mix(color, clearer, percent / 100);
        if (contrast(candidate, background) >= least)
            return candidate;
    }
    return clearer;
}
