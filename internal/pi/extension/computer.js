import {Type} from "typebox";

import {askDesktop} from "./desktop.js";

/** What the request for yap-man is called. See internal/agent. */
const REQUEST = "yap-man:computer";

const ACTIONS = [
  "click", "double_click", "triple_click", "right_click", "middle_click", "move", "drag",
  "scroll", "type", "keys", "wait", "open", "focus",
];

const number = description => Type.Optional(Type.Number({description}));
const string = description => Type.Optional(Type.String({description}));

const action = Type.Object({
  type: Type.Union(ACTIONS.map(name => Type.Literal(name))),
  x: number("Where to click, move or scroll, or where a drag starts; in pixels of a full screenshot"),
  y: number("See x"),
  to_x: number("Where a drag ends"),
  to_y: number("Where a drag ends"),
  direction: Type.Optional(Type.Union(["up", "down", "left", "right"].map(name => Type.Literal(name)))),
  amount: number("How many notches of the mouse wheel to scroll; 5 if left out"),
  text: string("What to type. A line break in it is typed as one"),
  keys: string("Keys to press together, such as \"ctrl+l\", \"Return\", \"alt+Tab\", \"Page_Down\""),
  ms: number("How long to wait, up to 10000"),
  name: string("open: an app's name, a web address or a file's path. focus: part of a window's title"),
});

const DESCRIPTION = `Uses the person's desktop (GNOME on Linux) with the mouse and the keyboard, and returns a screenshot taken afterwards.

- With no actions it only looks.
- Give several actions at once when you do not need to see what happens in between: that is much faster. For example: open Firefox, keys ctrl+l, type an address, keys Return.
- click, double_click, triple_click, right_click, middle_click, move: x, y.
- drag: x, y, to_x, to_y.
- scroll: x, y, direction, amount.
- type: text, into whatever has keyboard focus. keys: a key or a shortcut.
- open: starts an app or brings it to the front, or opens a web address or a file. Prefer it over looking for icons.
- focus: brings the window with that title to the front.
- wait: ms. There is a short wait before each screenshot already.
- Coordinates are pixels of a full screenshot of the monitor, also after a zoom. The pictures that come with what the person says are full screenshots too, so you can click in them right away.
- With several monitors, say with monitor which one the coordinates are on; it is also the one that the screenshot shows. If left out, that is the last full screenshot that this tool returned.
- zoom returns an enlarged part of the screen: use it for text that is too small to read.`;

/**
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerComputer(pi) {
  pi.registerTool({
    name: "computer",
    label: "Computer",
    description: DESCRIPTION,
    parameters: Type.Object({
      actions: Type.Optional(Type.Array(action, {description: "What to do, in order"})),
      monitor: number("Which monitor to use and look at, from 1"),
      zoom: Type.Optional(Type.Object({
        x: Type.Number(), y: Type.Number(), width: Type.Number(), height: Type.Number(),
      }, {description: "Look at only this part, enlarged"})),
    }),
    // There is one mouse. And its pictures are for the model, not for scripts.
    executionMode: "sequential",
    exposure: "model-only",

    /** Has yap-man do it. */
    async execute(_id, request, signal, _onUpdate, ctx) {
      const {text, error, image} = await askDesktop(ctx, REQUEST, request, signal);
      if (error && !image)
        throw new Error(error);
      const content = [{type: "text", text: [error && `Failed: ${error}`, text].filter(Boolean).join("\n")}];
      if (image)
        content.push({type: "image", data: image.data, mimeType: image.mimeType});
      return {content, details: {}};
    },
  });
}
