import {Type} from "typebox";

import {askDesktop} from "./desktop.js";

/** What the request for yap-man is called. See internal/agent. */
const REQUEST = "yap-man:present";

const DESCRIPTION = `Shows the person an HTML page on a sheet of glass in the middle of their screen. Use it when what they want to know is easier to see than to read in one or two sentences: a comparison, a table, steps, a chart, a timeline, pictures, a small calculator.

- html is a whole page or only what goes in its body. Scripts, styles, animations and libraries from a CDN work.
- It is clear glass, and that is the background: leave html and body transparent. It is dark or light, depending on what is behind it, and the text and the colors below change with it. So never set white, black or gray yourself: use var(--text) and var(--dim). Plain HTML looks good by itself: headings, tables, lists, code, buttons and figures are styled to match.
- Ready to use: class "card" (a lighter pane), "grid" (cards side by side), "big" (a large number), "dim" (less important text), and the colors var(--text), var(--accent), var(--red), var(--yellow), var(--green), var(--blue), var(--dim).
- The sheet is as high as the page and scrolls if it does not fit, so do not use vh units. width is in pixels; 760 if left out.
- Local pictures work with file:// addresses. The page cannot read files, so put data in the page itself.
- Links open in the person's browser.
- Showing something else replaces what is there. It stays until the person or close_presentation closes it, and it covers the apps behind it: close it before you go on using them.`;

/**
 * Lets the model show things that take more than a sentence.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerPresent(pi) {
  /** Has yap-man do it, and returns what the model hears about it. */
  const ask = async (ctx, request, signal) => {
    const {text, error} = await askDesktop(ctx, REQUEST, request, signal);
    if (error)
      throw new Error(error);
    return {content: [{type: "text", text}], details: {}};
  };
  pi.registerTool({
    name: "present",
    label: "Present",
    description: DESCRIPTION,
    parameters: Type.Object({
      html: Type.String({description: "The page"}),
      width: Type.Optional(Type.Number({description: "How wide the sheet is, in pixels"})),
    }),
    executionMode: "sequential",

    /** Shows it. */
    async execute(_id, {html, width}, signal, _onUpdate, ctx) {
      return ask(ctx, {html, width}, signal);
    },
  });
  pi.registerTool({
    name: "close_presentation",
    label: "Close presentation",
    description: "Closes what present shows.",
    parameters: Type.Object({}),
    executionMode: "sequential",

    /** Closes it. */
    async execute(_id, _request, signal, _onUpdate, ctx) {
      return ask(ctx, {}, signal);
    },
  });
}
