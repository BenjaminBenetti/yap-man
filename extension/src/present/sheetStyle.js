/** How much of a sheet is above its plate: the upper half of the title. */
export const ABOVE = 10;

/** The title of a sheet, which is on its frame. People drag the sheet by it. */
export const TITLE = 'body > h1:first-child';

// How far the frame of one that is all of the monitor is from the edge.
const FRAME = 14;

/**
 * Sheets look like a program in a terminal. The plate draws the frame around the page,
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
    html { overflow: hidden; }
    body {
        box-sizing: border-box; max-height: calc(100vh - ${ABOVE}px); margin: ${ABOVE}px 0 0;
        padding: 28px 26px 24px; overflow-y: auto;
    }
    .fills body { height: calc(100vh - ${ABOVE}px); }
    .fills body:has(> .rest) { display: flex; flex-direction: column; } .rest { flex: 1; min-height: 0; }
    html.full { --cross-top: ${FRAME - ABOVE}px; --note-bottom: ${FRAME + 3}px; font-size: clamp(16px, 0.9vw, 26px); }
    .full body { height: 100vh; max-height: 100vh; margin: 0; padding: 56px 52px 44px; }
    .full::before {
        position: fixed; inset: ${FRAME}px; border: 1px solid var(--frame); border-radius: 5px; content: "";
        pointer-events: none;
    }
    ${TITLE} {
        display: block; box-sizing: border-box; margin: 0; padding: 0 8px; border-radius: 3px;
        background: var(--on-line); overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
        position: fixed; z-index: 1; top: 0; left: 20px; max-width: calc(100% - 40px);
        font-size: 16px; line-height: ${2 * ABOVE + 1}px; cursor: default;
    }
    .full ${TITLE} { top: ${FRAME - ABOVE}px; left: 40px; max-width: calc(100% - 80px); }
    ${TITLE} + * { margin-top: 0; } ${TITLE} + :is(.card, .grid) { margin-top: 9px; }
`;
