import {Type} from "typebox";

/** How long a search may take. */
const TIMEOUT_MS = 90_000;

/**
 * Lets the model search the web. OpenAI does the searching, in a request of its
 * own: Pi has no web search, and drops the traces of OpenAI's from a conversation.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 * @param {{addTo: (payload: object) => object}} speed - adds the chosen speed to a request
 */
export function registerWebSearch(pi, speed) {
  pi.registerTool({
    name: "web_search",
    label: "Web search",
    description: "Searches the web and returns an answer with its sources. Faster than using a browser when only " +
      "the information is needed.",
    parameters: Type.Object({query: Type.String({description: "What to find out, as a full question"})}),

    /** Asks OpenAI and returns the text of its answer. */
    async execute(_id, {query}, signal, _onUpdate, ctx) {
      const found = await ctx.modelRegistry.getProviderAuth("openai");
      if (!found || !ctx.model)
        throw new Error("Web search needs a ChatGPT login.");
      const reply = await fetch(`${found.auth.baseUrl ?? ctx.model.baseUrl}/responses`, {
        method: "POST",
        signal: AbortSignal.any([AbortSignal.timeout(TIMEOUT_MS), ...signal ? [signal] : []]),
        headers: {
          ...found.auth.headers,
          "authorization": `Bearer ${found.auth.apiKey}`,
          "content-type": "application/json",
        },
        body: JSON.stringify(speed.addTo({
          model: ctx.model.id,
          instructions: "Search the web and answer briefly, with the facts that were asked for.",
          input: [{role: "user", content: [{type: "input_text", text: query}]}],
          tools: [{type: "web_search"}],
          reasoning: {effort: "low"},
          store: false,
          stream: true,
        })),
      });
      const body = await reply.text();
      if (!reply.ok)
        throw new Error(`Web search failed (${reply.status}): ${body.slice(0, 500)}`);
      return {content: [{type: "text", text: readAnswer(body)}], details: {}};
    },
  });
}

/**
 * @param {string} stream - a whole reply, as server-sent events
 * @returns {string} the text of the answer, and the pages it is from
 */
function readAnswer(stream) {
  const events = stream.split("\n")
    .filter(line => line.startsWith("data: {"))
    .map(line => JSON.parse(line.slice("data: ".length)));
  const failure = events.find(event => ["error", "response.failed"].includes(event.type));
  if (failure)
    throw new Error(`Web search failed: ${failure.message ?? failure.response?.error?.message ?? "no reason given"}`);
  const parts = events
    .filter(event => event.type === "response.output_item.done" && event.item.type === "message")
    .flatMap(event => event.item.content)
    .filter(part => part.type === "output_text");
  const pages = new Map(parts
    .flatMap(part => part.annotations ?? [])
    .filter(note => note.type === "url_citation")
    .map(note => [note.url, note.title]));
  const text = parts.map(part => part.text).join("\n");
  if (!text)
    throw new Error("Web search found nothing.");
  return [text, ...[...pages].map(([url, title]) => `- ${title}: ${url}`)].join("\n");
}
