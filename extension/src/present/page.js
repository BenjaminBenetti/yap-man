import {NOTE_STYLE} from './noteStyle.js';
import {SHEET_STYLE} from './sheetStyle.js';

/** What notes and sheets have in common. */
const STYLE = `
    html { background: transparent; color: var(--text); overflow-wrap: break-word; }
    body { display: flow-root; margin: 0; background: transparent; }
    p, ul, ol, table, pre, blockquote, figure { margin: 0 0 1em; }
    img, svg, canvas, video { max-width: 100%; }
    table { width: 100%; border-collapse: collapse; }
    .dim { color: var(--dim); }
`;

/** After those of either kind: there is no room to leave around what is first and last. */
const ENDS = `
    :is(body, .card) > :first-child { margin-top: 0; } :is(body, .card) > :last-child { margin-bottom: 0; }
`;

/** Tells the viewer how large the page is, now and whenever that changes, and where a click was for nothing in it. */
export const REPORT = `(() => {
    const {documentElement: page, body} = document;
    const send = message => window.webkit.messageHandlers.page.postMessage(JSON.stringify(message));
    const report = () => {
        const {top, width} = body.getBoundingClientRect();
        // A body that scrolls is higher inside. That is rounded, so there has to be room for the rest.
        const inside = body.scrollHeight > body.clientHeight ? top + body.scrollHeight + 1 : 0;
        send({width, height: Math.max(page.getBoundingClientRect().height, inside)});
    };
    const sizes = new ResizeObserver(report);
    const watch = () => [page, body, ...body.children].forEach(element => sizes.observe(element));
    new MutationObserver(watch).observe(body, {childList: true});
    watch();
    report();
    document.addEventListener('click', event => {
        if (!event.defaultPrevented && !event.target.closest('a, button, input, select, textarea, label, summary, [onclick]'))
            send({isClick: true});
    });
})();`;

/**
 * Adds our style to a page, before its own, so that those win.
 *
 * @param {string} html - a whole page, or what goes in its body
 * @param {boolean} isNote - whether it is a note, and not a sheet
 * @returns {string} the page
 */
export function dress(html, isNote) {
    const content = html.replace(/^\s*<!doctype[^>]*>/i, '');
    return `<!doctype html><style>${STYLE}${isNote ? NOTE_STYLE : SHEET_STYLE}${ENDS}</style>${content}`;
}
