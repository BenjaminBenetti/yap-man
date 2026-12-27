/** How a page looks that brings no style of its own: white on dark glass, and black on light glass. */
const STYLE = `
    :root {
        color-scheme: dark;
        --text: #fff; --accent: #ffc21a; --red: #ff6b6b; --yellow: #f6c945; --green: #6fdc8c; --blue: #78b7ff;
        --dim: rgba(255, 255, 255, 0.68); --pane: rgba(255, 255, 255, 0.09); --line: rgba(255, 255, 255, 0.18);
    }
    :root.light {
        color-scheme: light;
        --text: #17171c; --accent: #9a5b00; --red: #c4262b; --yellow: #8a6400; --green: #14783a; --blue: #0a5fc2;
        --dim: rgba(20, 20, 28, 0.68); --pane: rgba(255, 255, 255, 0.42); --line: rgba(20, 20, 28, 0.16);
    }
    html {
        background: transparent; color: var(--text);
        font: 16px/1.5 "Adwaita Sans", Inter, Cantarell, system-ui, sans-serif;
        overflow-wrap: break-word;
    }
    body { display: flow-root; margin: 0; padding: 30px 36px 34px; background: transparent; }
    h1, h2, h3 { margin: 1.3em 0 0.5em; line-height: 1.2; letter-spacing: -0.01em; }
    h1 { font-size: 1.85em; } h2 { font-size: 1.35em; } h3 { font-size: 1.1em; }
    body > :first-child { margin-top: 0; } body > :last-child { margin-bottom: 0; }
    p, ul, ol, table, pre, blockquote, figure { margin: 0 0 1em; }
    a { color: var(--accent); }
    img, svg, canvas, video { max-width: 100%; }
    img, video { border-radius: 14px; }
    table { width: 100%; border-collapse: collapse; }
    th { color: var(--dim); font-weight: 600; text-align: left; }
    th, td { padding: 9px 12px; border-bottom: 1px solid var(--line); vertical-align: top; }
    tr:last-child td { border-bottom: 0; }
    code, pre { font-family: "Adwaita Mono", monospace; font-size: 0.92em; }
    code { padding: 2px 6px; border-radius: 7px; background: var(--pane); }
    pre { padding: 14px 18px; border-radius: 14px; background: var(--pane); overflow-x: auto; }
    pre code { padding: 0; background: none; }
    blockquote { padding-left: 16px; border-left: 3px solid var(--accent); color: var(--dim); }
    hr { height: 1px; margin: 1.5em 0; border: 0; background: var(--line); }
    button, input, select, textarea {
        padding: 8px 16px; border: 1px solid var(--line); border-radius: 12px;
        background: var(--pane); color: inherit; font: inherit;
    }
    button { cursor: pointer; } button:hover { background: var(--line); }
    .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 14px; margin: 0 0 1em; }
    .card {
        padding: 16px 20px; border: 1px solid var(--line); border-radius: 18px; background: var(--pane);
        box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.12);
    }
    .card > :first-child { margin-top: 0; } .card > :last-child { margin-bottom: 0; }
    .big { font-size: 2.3em; font-weight: 700; line-height: 1.15; letter-spacing: -0.02em; }
    .dim { color: var(--dim); }
    ::-webkit-scrollbar { width: 10px; }
    ::-webkit-scrollbar-thumb {
        border: 3px solid transparent; border-radius: 9px;
        background: var(--dim) padding-box;
    }
`;

/** A note is only as wide as what is in it. */
const NOTE_STYLE = `
    html { font-size: 15px; line-height: 1.42; cursor: default; }
    body { width: fit-content; padding: 13px 18px 14px; text-wrap: pretty; }
    h1, h2, h3 { margin: 0.7em 0 0.25em; font-size: 1.1em; }
    p, ul, ol, table, pre, blockquote, figure { margin-bottom: 0.55em; }
    ul, ol { padding-left: 1.3em; }
`;

/** Tells the viewer how large the page is, now and whenever that changes, and where a click was for nothing in it. */
export const REPORT = `(() => {
    const send = message => window.webkit.messageHandlers.page.postMessage(JSON.stringify(message));
    const report = () => send({
        width: document.body.getBoundingClientRect().width,
        height: document.documentElement.getBoundingClientRect().height,
    });
    const observer = new ResizeObserver(report);
    observer.observe(document.documentElement);
    observer.observe(document.body);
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
    return `<!doctype html><style>${STYLE}${isNote ? NOTE_STYLE : ''}</style>${content}`;
}
