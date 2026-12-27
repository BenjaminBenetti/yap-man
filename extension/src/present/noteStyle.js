/** How notes look: white on dark glass, and black on light glass. They are only as wide as what is in them. */
export const NOTE_STYLE = `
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
    html { font: 15px/1.42 "Adwaita Sans", Inter, Cantarell, system-ui, sans-serif; cursor: default; }
    body { width: fit-content; padding: 13px 18px 14px; text-wrap: pretty; }
    h1, h2, h3 { margin: 0.7em 0 0.25em; font-size: 1.1em; line-height: 1.2; letter-spacing: -0.01em; }
    p, ul, ol, table, pre, blockquote, figure { margin-bottom: 0.55em; }
    ul, ol { padding-left: 1.3em; }
    a { color: var(--accent); }
    img, video { border-radius: 14px; }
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
    .big { font-size: 2.3em; font-weight: 700; line-height: 1.15; letter-spacing: -0.02em; }
    ::-webkit-scrollbar { width: 10px; }
    ::-webkit-scrollbar-thumb { border: 3px solid transparent; border-radius: 9px; background: var(--dim) padding-box; }
`;
