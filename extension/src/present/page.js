import {NOTE_STYLE} from './noteStyle.js';
import {ABOVE, SHEET_STYLE} from './sheetStyle.js';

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

/** Shows the cross that closes a sheet, while the mouse is on it. The style of the page does not reach it. */
const CROSS_STYLE = `
    button {
        position: fixed; z-index: 2147483647; top: var(--cross-top, 0); right: 14px;
        width: 26px; height: ${2 * ABOVE + 1}px; padding: 0;
        border: 0; border-radius: 3px; background: #11100f; color: #aca591;
        font: 17px/1 "Adwaita Mono", monospace; cursor: pointer; opacity: 0; transition: opacity 120ms;
    }
    :host(.is-near) button { opacity: 1; } button:hover { background: #e9b949; color: #11100f; }
`;

/**
 * Tells the viewer how large the page is, now and whenever that changes, where a click was for
 * nothing in it, and when it has to close. The viewer calls yapMan.report to be told again, and
 * yapMan.update to put another page in place of this one without a flash.
 */
export const SCRIPT = `(() => {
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
        const isForPage = event.target.closest('a, button, input, select, textarea, label, summary, [onclick]');
        if (!event.defaultPrevented && !isForPage)
            send({isClick: true});
    });
    window.yapMan = {
        report: () => requestAnimationFrame(() => requestAnimationFrame(report)),
        update: html => {
            const next = new DOMParser().parseFromString(html, 'text/html');
            document.head.replaceChildren(...next.head.childNodes);
            for (const name of ['class', 'style'])
                body.setAttribute(name, next.body.getAttribute(name) ?? '');
            body.replaceChildren(...next.body.childNodes);
        },
    };
    if (!page.classList.contains('sheet'))
        return;
    const cross = document.createElement('div');
    cross.attachShadow({mode: 'closed'}).innerHTML = ${JSON.stringify(
        `<style>${CROSS_STYLE}</style><button title="Close">×</button>`)};
    cross.addEventListener('click', event => {
        event.stopPropagation();
        send({isClose: true});
    });
    page.append(cross);
    const show = isNear => cross.classList.toggle('is-near', isNear);
    // A page that is new hears of a mouse that is not there, but not that it moves.
    let place = null;
    page.addEventListener('mousemove', ({screenX, screenY}) => {
        const now = [screenX, screenY].join();
        show(place !== null && place !== now);
        place = now;
    });
    page.addEventListener('mouseleave', () => show(false));
})();`;

/**
 * Adds our style to a page, before its own, so that those win.
 *
 * @param {string} html - a whole page, or what goes in its body
 * @param {boolean} isNote - whether it is a note, and not a sheet
 * @param {string[]} [classes] - of the html element, as in sheetStyle.js
 * @returns {string} the page
 */
export function dress(html, isNote, classes = []) {
    const content = html.replace(/^\s*<!doctype[^>]*>/i, '');
    return `<!doctype html><html class="${[isNote ? 'note' : 'sheet', ...classes].join(' ')}">` +
        `<style>${STYLE}${isNote ? NOTE_STYLE : SHEET_STYLE}${ENDS}</style>${content}`;
}
