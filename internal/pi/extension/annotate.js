import {Type} from "typebox";

import {askDesktop} from "./desktop.js";

/** What the request for yap-man is called. See internal/agent. */
const REQUEST = "yap-man:annotate";

const DESCRIPTION = `Puts small notes on the person's screen, each beside the thing it is about, with a ring around that thing and a line to it. Use it to explain what is on the screen and to teach: what the parts of an app are, how a game works, where to click next.

- html is what the note says: mostly one short sentence of plain text. Simple HTML works too, such as <b>, <code>, a short list or a small picture, and the classes and colors of the present tool. It is on glass that is dark or light, so set no background, and only the colors of that tool.
- x and y are the middle of the thing, and width and height how large it is, all in pixels of a full screenshot, as for the computer tool. Look closely, so that the ring is around the right thing.
- Do not say where a note goes; it finds a free place. A few notes are easier to follow than many: for something with steps, show one step at a time, or number them.
- Notes replace those that are there. An empty list removes them all.
- They stay until you change them, they are clicked, or their window closes. They do not notice when what is in the window changes or scrolls: then give new ones, and remove them when they are no longer of use.
- You see them in screenshots. They cover what is below them, also for your own clicks.`;

/**
 * Lets the model point at things on the screen and say something about them.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerAnnotate(pi) {
  const size = description => Type.Optional(Type.Number({description}));
  pi.registerTool({
    name: "annotate",
    label: "Annotate",
    description: DESCRIPTION,
    parameters: Type.Object({
      notes: Type.Array(Type.Object({
        html: Type.String({description: "What it says"}),
        x: Type.Number({description: "The middle of the thing it is about"}),
        y: Type.Number(),
        width: size("How wide that thing is"),
        height: size("How high that thing is"),
      })),
      monitor: Type.Optional(Type.Integer({description: "Which monitor the things are on, from 1"})),
    }),
    executionMode: "sequential",

    /** Shows them. */
    async execute(_id, request, signal, _onUpdate, ctx) {
      const {text, error} = await askDesktop(ctx, REQUEST, request, signal);
      if (error)
        throw new Error(error);
      return {content: [{type: "text", text}], details: {}};
    },
  });
}
