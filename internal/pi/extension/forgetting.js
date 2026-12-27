/** Each screenshot is sent again with every request, so old ones are left out once there are this many. */
const MOST = 16;

/** How many of the newest are kept then. Going well below MOST keeps the prompt cache useful for a while. */
const KEPT = 4;

/**
 * Leaves old screenshots out of what is sent to the model.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerForgetting(pi) {
  let forgotten = 0;
  pi.on("session_start", () => { forgotten = 0; });
  pi.on("context", event => {
    const pictures = event.messages
      .filter(message => message.role === "toolResult" && message.toolName === "computer")
      .flatMap(message => message.content.filter(part => part.type === "image").map(part => ({message, part})));
    if (pictures.length < forgotten)
      forgotten = 0;
    if (pictures.length - forgotten > MOST)
      forgotten = pictures.length - KEPT;
    if (forgotten === 0)
      return undefined;
    for (const {message, part} of pictures.slice(0, forgotten)) {
      message.content = message.content.map(other =>
        other === part ? {type: "text", text: "(An old screenshot was here.)"} : other);
    }
    return {messages: event.messages};
  });
}
