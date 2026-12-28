import {colorStyle} from './colorStyle.js';
import {NOTE_STYLE} from './noteStyle.js';
import {ABOVE, SHEET_STYLE, TITLE} from './sheetStyle.js';
import {TERMINAL_STYLE} from './terminalStyle.js';

// What a click is for, if it is on one of them.
const CONTROLS = 'a, button, input, select, textarea, label, summary, [onclick]';

// The style with the colors, which can change while the page is there.
const COLORS_ID = 'yap-man-colors';

/** After those of either kind: there is no room to leave around what is first and last. */
const ENDS = `
    :is(body, .card) > :first-child { margin-top: 0; } :is(body, .card) > :last-child { margin-bottom: 0; }
`;

/**
 * Shows the cross that closes a sheet, while the mouse is on it, and a small note if the sheet is
 * out of date. The style of the page does not reach them.
 */
const EXTRAS_STYLE = `
    button {
        position: fixed; z-index: 2147483647; top: var(--cross-top, 0); right: 14px;
        width: 26px; height: ${2 * ABOVE + 1}px; padding: 0;
        border: 0; border-radius: 3px; background: var(--on-line); color: var(--dim);
        font: 17px/1 "Adwaita Mono", monospace; cursor: pointer; opacity: 0; transition: opacity 120ms;
    }
    :host(.is-near) button { opacity: 1; } button:hover { background: var(--accent); color: var(--on-accent); }
    span {
        position: fixed; z-index: 2147483647; bottom: var(--note-bottom, 3px); right: 14px; padding: 0 8px;
        background: var(--on-line); color: var(--dim); font: 12px/18px "Adwaita Mono", monospace;
        pointer-events: none; visibility: hidden;
    }
    :host(.is-old) span { visibility: visible; }
`;

/**
 * Tells the viewer how large the page is, now and whenever that changes, where a click was for
 * nothing in it, when it has to close, and when someone drags it. The viewer calls yapMan.report to be told again,
 * yapMan.update to put another page in place of this one without a flash, and yapMan.setOld to
 * say that it is out of date. That changes nothing else: a page that goes dim now and then flickers.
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
        if (!event.defaultPrevented && !event.target.closest('${CONTROLS}'))
            send({isClick: true});
    });
    const extras = document.createElement('div');
    window.yapMan = {
        setOld: isOld => extras.classList.toggle('is-old', isOld),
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
    extras.attachShadow({mode: 'closed'}).innerHTML = ${JSON.stringify(
        `<style>${EXTRAS_STYLE}</style><button title="Close">×</button><span>out of date</span>`)};
    extras.addEventListener('click', event => {
        event.stopPropagation();
        send({isClose: true});
    });
    page.append(extras);
    document.addEventListener('mousedown', event => {
        const isHandle = event.target.closest('${TITLE}') && !event.target.closest('${CONTROLS}');
        if (event.button !== 0 || !isHandle || page.classList.contains('full'))
            return;
        // Or else it would mark the text.
        event.preventDefault();
        send({isDrag: true});
    });
    const show = isNear => extras.classList.toggle('is-near', isNear);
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
 * @param {object} colors - those of a theme
 * @returns {string} a script that gives a page that is there these colors
 */
export function recolor(colors) {
    return `document.getElementById(${JSON.stringify(COLORS_ID)}).textContent = ${JSON.stringify(colorStyle(colors))};`;
}

/**
 * Adds our style to a page, before its own, so that those win.
 *
 * @param {string} html - a whole page, or what goes in its body
 * @param {boolean} isNote - whether it is a note, and not a sheet
 * @param {object} colors - those of the theme
 * @param {string[]} [classes] - of the html element, as in sheetStyle.js
 * @returns {string} the page
 */
export function dress(html, isNote, colors, classes = []) {
    const content = html.replace(/^\s*<!doctype[^>]*>/i, '');
    return `<!doctype html><html class="${[isNote ? 'note' : 'sheet', ...classes].join(' ')}">` +
        `<style id="${COLORS_ID}">${colorStyle(colors)}</style>` +
        `<style>${TERMINAL_STYLE}${isNote ? NOTE_STYLE : SHEET_STYLE}${ENDS}</style>${content}`;
}
