import {readFile} from "node:fs/promises";
import {homedir} from "node:os";
import {Type} from "typebox";

import {askDesktop} from "./desktop.js";
import {PAGE} from "./page.js";

/** What the request for yap-man is called. See internal/agent. */
const REQUEST = "yap-man:present";

const DESCRIPTION = `Shows the person an HTML page on a sheet of glass in the middle of their screen. Use it when what they want to know is easier to see than to read in one or two sentences: a comparison, a table, steps, a chart, a timeline, pictures, a small calculator.

Give either html, or the file with a page that the thinker made. Showing something else replaces what is there. It stays until the person or close_presentation closes it, and it covers the apps behind it: close it before you go on using them.

${PAGE}`;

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
      html: Type.Optional(Type.String({description: "The page"})),
      file: Type.Optional(Type.String({description: "The whole path of a file with the page, instead of html"})),
      width: Type.Optional(Type.Number({description: "How wide the sheet is, in pixels"})),
    }),
    executionMode: "sequential",

    /** Shows it. */
    async execute(_id, {html, file, width}, signal, _onUpdate, ctx) {
      const page = file ? await readFile(file.replace(/^~(?=\/)/, homedir()), "utf8") : html;
      if (!page)
        throw new Error("There is nothing to show: give html or file.");
      return ask(ctx, {html: page, width}, signal);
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
