import {Type} from "typebox";

import {askDesktop} from "./desktop.js";

/** What the request for yap-man is called. See internal/agent. */
const REQUEST = "yap-man:new-conversation";

const DESCRIPTION = `Starts a new conversation, in which you and the thinker know nothing of this one. Only use it when the person asks for that in so many words, such as "new conversation", "start over with a clean slate" or "forget all of this". Never do it because the subject changes, because a lot was said or because a task is done.

It starts once you are done, so use no other tool with it and say nothing after it.`;

/**
 * Lets the model begin a new conversation.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerConversation(pi) {
  pi.registerTool({
    name: "new_conversation",
    label: "New conversation",
    description: DESCRIPTION,
    parameters: Type.Object({
      request: Type.Optional(Type.String({
        description: "What else they asked for along with it, in their words: it is the first thing said in the " +
          "new conversation. Leave it out if there was nothing else.",
      })),
    }),
    executionMode: "sequential",

    /** Has yap-man start it once this answer is over. */
    async execute(_id, request, signal, _onUpdate, ctx) {
      const {text} = await askDesktop(ctx, REQUEST, request, signal);
      return {content: [{type: "text", text}], details: {}, terminate: true};
    },
  });
}
