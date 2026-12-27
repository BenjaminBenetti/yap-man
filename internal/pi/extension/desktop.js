/**
 * Has the desktop do something, and waits until it is done. A request to the user
 * is the way out of Pi that waits for an answer; yap-man takes it from there. See
 * internal/agent.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionContext} ctx - the context of the tool
 * @param {string} name - what the request is called
 * @param {object} request - what to do
 * @param {AbortSignal} signal - stops it
 * @returns {Promise<{text?: string, error?: string, image?: {data: string, mimeType: string}}>} what came of it
 */
export async function askDesktop(ctx, name, request, signal) {
  const answer = await ctx.ui.input(name, JSON.stringify(request), {signal});
  if (answer === undefined)
    throw new Error("The person stopped this.");
  return JSON.parse(answer);
}
