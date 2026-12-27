/** How much of a sheet is above its glass: the upper half of the title. */
export const ABOVE = 10;

// How far the frame of one that is all of the monitor is from the edge.
const FRAME = 14;

/**
 * Sheets look like a program in a terminal. The glass draws the frame around the page,
 * and titles are on the lines of what they are the title of:
 *
 *   ┌─ disk space ────────────┐
 *   │ ┌─ home ──┐ ┌─ backups ┐│
 *   │ │ 612 GB  │ │ 1.7 TB   ││
 *   │ └─────────┘ └──────────┘│
 *   └─────────────────────────┘
 *
 * What is in the frame scrolls if it is too much, and the title stays.
 *
 * With the class "fills" on the html element, the sheet has a size of its own, and is not as high
 * as the page. With "full" it is all of the monitor, with a frame that the page draws itself.
 */
export const SHEET_STYLE = `
    :root {
        color-scheme: dark; accent-color: #e9b949;
        --text: #e8e4da; --dim: #aca591; --accent: #e9b949;
        --red: #f0806c; --yellow: #e9b949; --green: #a3c983; --blue: #8dbbe0;
        --line: #4a463b; --pane: rgba(233, 185, 73, 0.08); --on-line: #11100f;
    }
    html { overflow: hidden; font: 15px/1.5 "Adwaita Mono", "JetBrains Mono", "Source Code Pro", monospace; }
    body {
        box-sizing: border-box; max-height: calc(100vh - ${ABOVE}px); margin: ${ABOVE}px 0 0;
        padding: 28px 26px 24px; overflow-y: auto;
    }
    .fills body { height: calc(100vh - ${ABOVE}px); }
    .fills body:has(> .rest) { display: flex; flex-direction: column; } .rest { flex: 1; min-height: 0; }
    html.full { --cross-top: ${FRAME - ABOVE}px; font-size: clamp(16px, 0.9vw, 26px); }
    .full body { height: 100vh; max-height: 100vh; margin: 0; padding: 56px 52px 44px; }
    .full::before {
        position: fixed; inset: ${FRAME}px; border: 1px solid #645d4b; border-radius: 5px; content: "";
        pointer-events: none;
    }
    ::selection { background: var(--accent); color: #11100f; }

    h1, h2, h3, h4 { margin: 1.5em 0 0.7em; font-size: 1em; font-weight: 600; line-height: 1.35; }
    h1 { color: var(--accent); font-size: 1.2em; }
    h2 { display: flex; align-items: center; gap: 9px; color: #c9c1ac; }
    h2::before, h2::after { height: 1px; background: var(--line); content: ""; }
    h2::before { width: 12px; } h2::after { flex: 1; }
    body > h1:first-child, .card > :is(h1, h2, h3, h4):first-child {
        display: block; box-sizing: border-box; margin: 0; padding: 0 8px; border-radius: 3px;
        background: var(--on-line); overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
    }
    body > h1:first-child {
        position: fixed; z-index: 1; top: 0; left: 20px; max-width: calc(100% - 40px);
        font-size: 16px; line-height: ${2 * ABOVE + 1}px;
    }
    .full body > h1:first-child { top: ${FRAME - ABOVE}px; left: 40px; max-width: calc(100% - 80px); }
    body > h1:first-child + * { margin-top: 0; } body > h1:first-child + :is(.card, .grid) { margin-top: 9px; }
    .card > :is(h1, h2, h3, h4):first-child {
        position: absolute; top: -10px; left: 10px; max-width: calc(100% - 20px);
        color: #c9c1ac; font-size: 14px; line-height: 19px;
    }
    .card > :is(h1, h2, h3, h4):first-child::before, .card > :is(h1, h2, h3, h4):first-child::after { content: none; }
    .card > :is(h1, h2, h3, h4):first-child + * { margin-top: 0; }

    .card {
        position: relative; margin: 24px 0 1.4em; padding: 18px 17px 15px;
        border: 1px solid var(--line); border-radius: 4px;
    }
    .grid {
        display: grid; grid-template-columns: repeat(auto-fit, minmax(170px, 1fr)); gap: 24px 14px;
        margin: 24px 0 1.7em;
    }
    .grid > .card { margin: 0; }
    .big { font-size: 1.67em; font-weight: 600; line-height: 1.35; letter-spacing: -0.03em; }
    .big small, .big .dim { color: var(--dim); font-size: 0.56em; font-weight: 400; letter-spacing: 0; }

    a { color: var(--accent); text-underline-offset: 3px; }
    li::marker { color: var(--accent); }
    ul { list-style-type: "- "; } ul { padding-left: 1.1em; } ol { padding-left: 1.9em; } li { margin: 0.2em 0; }
    hr { height: 1px; margin: 1.5em 0; border: 0; background: var(--line); }
    blockquote { padding-left: 15px; border-left: 1px solid var(--line); color: var(--dim); }
    img, video { border-radius: 3px; }

    th, td { padding: 5px 14px 5px 0; vertical-align: top; } th:last-child, td:last-child { padding-right: 0; }
    th {
        padding-bottom: 7px; border-bottom: 1px solid var(--line);
        color: var(--dim); font-weight: 400; text-align: left;
    }
    tr:first-child > td { padding-top: 8px; } .card > table tr:first-child > td { padding-top: 3px; }
    .num { text-align: right; } td.num { color: var(--accent); }

    code, pre { font: inherit; }
    code { padding: 1px 5px; border-radius: 3px; background: var(--pane); color: #f0d596; }
    pre {
        padding: 13px 16px; border: 1px solid var(--line); border-radius: 4px;
        background: rgba(0, 0, 0, 0.3); overflow-x: auto;
    }
    pre code { padding: 0; background: none; color: inherit; }
    .cmd::before { color: var(--accent); content: "$ "; }
    .cmd::after {
        display: inline-block; width: 0.6em; height: 1.2em; margin-left: 5px;
        background: var(--accent); vertical-align: -0.22em; content: "";
    }

    progress, meter {
        appearance: none; display: block; width: 100%; max-width: calc(round(down, 100%, 10px) - 3px); height: 8px;
        margin: 8px 0 5px; border: 0; background: #3d3a32;
        mask: repeating-linear-gradient(90deg, #000 0 7px, transparent 7px 10px);
    }
    ::-webkit-progress-bar, ::-webkit-meter-bar { height: 8px; border: 0; border-radius: 0; background: #3d3a32; }
    ::-webkit-progress-value, ::-webkit-meter-optimum-value { border-radius: 0; background: var(--accent); }
    ::-webkit-meter-suboptimum-value { background: var(--accent); }
    ::-webkit-meter-even-less-good-value { background: var(--red); }

    button, input, select, textarea {
        padding: 6px 13px; border: 1px solid var(--line); border-radius: 4px;
        background: rgba(0, 0, 0, 0.3); color: inherit; font: inherit;
    }
    button { color: var(--accent); cursor: pointer; }
    button:hover { border-color: var(--accent); background: var(--accent); color: #11100f; }
    :focus-visible { outline: 1px solid var(--accent); outline-offset: 1px; }

    ::-webkit-scrollbar { width: 11px; height: 11px; }
    ::-webkit-scrollbar-thumb { border: 4px solid transparent; background: var(--dim) padding-box; }
`;
