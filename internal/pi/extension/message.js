import {Type} from "typebox";

import {askDesktop} from "./desktop.js";

/** What the request for yap-man is called. See internal/agent. */
const REQUEST = "yap-man:message";

/**
 * Lets the model tell the other agent something. It does not wait for an answer, which
 * comes in later like something that the person says.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 * @param {object} words - how it is described to the model
 * @param {string} words.description - who gets it, and what it is for
 * @param {string} [words.screen] - what sending the screen along does; left out if there is
 *     no screen to send
 */
export function registerMessage(pi, {description, screen}) {
  pi.registerTool({
    name: "message",
    label: "Message",
    description,
    parameters: Type.Object({
      text: Type.String({description: "What to say"}),
      files: Type.Optional(Type.Array(Type.String(), {description: "Whole paths of files that go with it"})),
      ...screen && {screen: Type.Optional(Type.Boolean({description: screen}))},
    }),
    executionMode: "sequential",

    /** Has yap-man pass it on. */
    async execute(_id, request, signal, _onUpdate, ctx) {
      const {text, error} = await askDesktop(ctx, REQUEST, request, signal);
      if (error)
        throw new Error(error);
      return {content: [{type: "text", text}], details: {}};
    },
  });
}
