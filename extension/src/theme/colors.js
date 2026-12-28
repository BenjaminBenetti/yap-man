import {brightness, contrast, fade, mix, readable} from './color.js';

// How well text must stand out from what it is on, see contrast. Some palettes have grays
// for comments in code that are hard to read in a sentence.
const LEAST_DIM = 4;
const LEAST_ACCENT = 3;

// GNOME's top bar, whatever the palette is. Its icon is small.
const BAR = '#000000';
const LEAST_BAR = 4.5;

// How dark the line around a frame is. Around a light one, it would be a second frame.
const RIM = 0.8;
const LIGHT_RIM = 0.2;

/**
 * Works out all colors from the few of a palette:
 *
 *   background ─── raised ── track ── line ── frame ─── dim ─── heading ─── text
 *
 * @param {object} palette - one from palettes.js. What it says about any of these colors counts.
 * @returns {object} the color for each purpose, and how dark the rim is, from 0 to 1
 */
export function colorsOf({background, text, dim: comment, accent: main, red, yellow, green, blue, ...own}) {
    const isDark = brightness(background) < brightness(text);
    const dim = readable(comment, background, text, LEAST_DIM);
    // Not towards the text, which is gray and would dull them.
    const [accent, error, busy, good, info] = [main, red, yellow, green, blue].map(
        color => readable(color, background, isDark ? '#ffffff' : '#000000', LEAST_ACCENT));
    return {
        isDark, background, text, dim, accent,
        red: error, yellow: busy, green: good, blue: info,
        // On the background: titles on a frame, the menu, the rail of a switch, and lines.
        title: background,
        raised: mix(background, dim, 0.05),
        track: mix(background, dim, 0.3),
        line: mix(background, dim, 0.4),
        frame: mix(background, dim, 0.55),
        rim: isDark ? RIM : LIGHT_RIM,
        // What is deeper than the background, such as a box to type in.
        well: isDark ? 'rgba(0, 0, 0, 0.3)' : fade(text, 0.05),
        heading: mix(dim, text, 0.5),
        code: mix(accent, text, 0.5),
        onAccent: contrast(background, accent) > contrast(text, accent) ? background : text,
        barRed: readable(red, BAR, '#ffffff', LEAST_BAR),
        barYellow: readable(yellow, BAR, '#ffffff', LEAST_BAR),
        ...own,
    };
}
