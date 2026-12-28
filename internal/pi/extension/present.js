import {constants} from "node:fs";
import {access, readFile} from "node:fs/promises";
import {homedir} from "node:os";
import {resolve} from "node:path";
import {Type} from "typebox";

import {askDesktop} from "./desktop.js";
import {PAGE} from "./page.js";

/** What the request for yap-man is called. See internal/agent. */
const REQUEST = "yap-man:present";

const PLACES = [
  "center", "top left", "top", "top right", "left", "right", "bottom left", "bottom", "bottom right", "full",
];

const DESCRIPTION = `Shows the person HTML pages in panels, anywhere on their monitors. Use it when something is easier to see than to read in one or two sentences: a comparison, a table, steps, a chart, a timeline, pictures, a small calculator. Also use it for what they want to keep an eye on while they do something else: a clock, a list to work through, how something is going.

One call shows one panel or many at once, and changes those that are there. Compose what fits the moment: one page in the middle, a small panel in a corner, two side by side, one in each corner, a whole monitor full of them.

- name is how you get back to a panel. With the same name you replace its page; without html and file you only move it, resize it or change how long it lasts.
- place is where it goes: ${PLACES.map(place => `"${place}"`).join(", ")}. It is as high as its page there, so leave height out, and 760 pixels wide in the center and 420 elsewhere, unless you give width. "full" is the whole monitor. Panels with the same place are put side by side or below each other by themselves. What you say shows at the top in the middle, so rather leave that free.
- area is for everything else, instead of place: [x, y, width, height] in percent of the monitor. The panel is exactly that large, with a small gap around it. Side by side is [0, 0, 50, 100] and [50, 0, 50, 100].
- stay is for what lasts while they use their computer, also after they turn you off. Without it, a panel is an answer: it goes with their next click beside it, with Escape, or with your next answer. Keep panels that stay small and at the side, unless they want it otherwise.
- seconds has it go by itself after that time.
- Give either html, or file with a page that the thinker made. If that file is a program, what it prints is the page, and every is how many seconds to wait until it runs again. The thinker can make such a program for anything that changes: ask it for that.

A panel covers what is behind it, for them and for you: move or close it before you use something there. Which panels there are is in <screens>. They can also close one themselves, with the cross that shows when they point at it; then leave it closed. And they can drag one somewhere else by its title. <screens> says so, and it stays there as long as you leave out place, area and monitor for it: do that, unless they ask you to move it.

${PAGE}`;

/**
 * Finds out what is in a file for a panel.
 *
 * @param {string} file - its path
 * @param {number} [every] - how many seconds to wait until it runs again, if it is a program
 * @returns {Promise<{html: string}|{program: string, every?: number}>} the page, or what prints it
 */
async function open(file, every) {
  const path = resolve(homedir(), file.replace(/^~(?=\/)/, homedir()));
  const isProgram = !/\.html?$/i.test(path) && await access(path, constants.X_OK).then(() => true, () => false);
  if (isProgram)
    return {program: path, every};
  if (every)
    throw new Error(`${file} is not a program that can be run, so every makes no sense for it.`);
  return {html: await readFile(path, "utf8")};
}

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
      panels: Type.Array(Type.Object({
        name: Type.String({description: "What you call it, such as \"weather\""}),
        html: Type.Optional(Type.String({description: "The page"})),
        file: Type.Optional(Type.String({
          description: "The whole path of a file with the page, or of a program that prints it, instead of html",
        })),
        every: Type.Optional(Type.Number({description: "For a program: run it again after so many seconds", minimum: 1})),
        place: Type.Optional(Type.Union(PLACES.map(place => Type.Literal(place)), {description: "Where it goes"})),
        area: Type.Optional(Type.Array(Type.Number({minimum: 0, maximum: 100}), {
          description: "Instead of place: x, y, width and height in percent of the monitor", minItems: 4, maxItems: 4,
        })),
        width: Type.Optional(Type.Number({description: "How wide it is, in pixels; not with area"})),
        height: Type.Optional(Type.Number({description: "How high it is, in pixels, if not as high as the page"})),
        monitor: Type.Optional(Type.Integer({description: "Which monitor; without it, the one that they are using"})),
        stay: Type.Optional(Type.Boolean({description: "Whether it is still there when they go on with something else"})),
        seconds: Type.Optional(Type.Number({description: "Close it after so many seconds", minimum: 1})),
      }), {minItems: 1}),
    }),
    executionMode: "sequential",

    /** Shows them. */
    async execute(_id, {panels}, signal, _onUpdate, ctx) {
      const opened = await Promise.all(panels.map(async ({file, every, ...panel}) =>
        file ? {...panel, ...await open(file, every)} : panel));
      return ask(ctx, {panels: opened}, signal);
    },
  });
  pi.registerTool({
    name: "close_panels",
    label: "Close panels",
    description: "Closes panels that present shows.",
    parameters: Type.Object({
      names: Type.Optional(Type.Array(Type.String(), {description: "Which ones. Without it, all of them."})),
    }),
    executionMode: "sequential",

    /** Closes them. */
    async execute(_id, {names = []}, signal, _onUpdate, ctx) {
      return ask(ctx, {close: names}, signal);
    },
  });
}
