import {fade} from '../theme/color.js';

/**
 * The colors for everything on a page, as variables. A page may use them too: page.md, in
 * internal/pi/extension, tells the agent of some of them.
 *
 * @param {object} colors - those of the theme, see theme/colors.js
 * @returns {string} the style
 */
export function colorStyle(colors) {
    return `
    :root {
        color-scheme: ${colors.isDark ? 'dark' : 'light'}; accent-color: ${colors.accent};
        --text: ${colors.text}; --dim: ${colors.dim}; --accent: ${colors.accent};
        --red: ${colors.red}; --yellow: ${colors.yellow}; --green: ${colors.green}; --blue: ${colors.blue};
        --line: ${colors.line}; --pane: ${fade(colors.accent, 0.08)}; --on-line: ${colors.background};
        --frame: ${colors.frame}; --track: ${colors.track}; --well: ${colors.well};
        --heading: ${colors.heading}; --code: ${colors.code}; --on-accent: ${colors.onAccent};
    }
`;
}
