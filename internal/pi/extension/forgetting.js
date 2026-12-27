import {Shelf} from "./shelf.js";

/** Each screenshot is sent again with every request, so old ones are left out once there are this many. */
const MOST = 16;

/** How many of the newest are kept then. Going well below MOST keeps the prompt cache useful for a while. */
const KEPT = 8;

/** How many of those that were left out can still be looked at, as files. */
const ON_DISK = 16;

/**
 * Leaves old screenshots out of what is sent to the model, and tells it where they are.
 *
 *   screenshots:  gone ... gone │ on disk, up to 16 │ in the conversation, 8 to 16
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerForgetting(pi) {
  const shelf = new Shelf(ON_DISK);
  let forgotten = 0;
  pi.on("session_start", () => {
    forgotten = 0;
    shelf.clear();
  });
  pi.on("session_shutdown", () => shelf.clear());
  pi.on("context", event => {
    const pictures = event.messages.filter(hasScreenshots).flatMap(message => message.content
      .filter(part => part.type === "image")
      .map((part, index) => ({message, part, id: `${message.toolCallId ?? message.timestamp}-${index}`})));
    if (pictures.length < forgotten)
      forgotten = 0;
    if (pictures.length - forgotten > MOST)
      forgotten = pictures.length - KEPT;
    if (forgotten === 0)
      return undefined;
    const old = pictures.slice(0, forgotten);
    old.forEach(({id, part}) => shelf.put(id, part));
    for (const {message, part, id} of old) {
      const text = describe(shelf.find(id));
      message.content = message.content.map(other => other === part ? {type: "text", text} : other);
    }
    return {messages: event.messages};
  });
}

/**
 * @param {object} message - a message of the conversation
 * @returns {boolean} whether its pictures are of the screen: those that come with what the
 *     person says, and those of the computer tool
 */
function hasScreenshots(message) {
  return Array.isArray(message.content) &&
    (message.role === "user" || (message.role === "toolResult" && message.toolName === "computer"));
}

/**
 * @param {string|null} path - where a screenshot is now
 * @returns {string} what the model reads in its place
 */
function describe(path) {
  return path
    ? `(An old screenshot was here. It was taken out to save room. To see it again, read ${path})`
    : "(An old screenshot was here. It is gone.)";
}
