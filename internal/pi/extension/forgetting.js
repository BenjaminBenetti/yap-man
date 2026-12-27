import {randomUUID} from "node:crypto";

import {Shelf} from "./shelf.js";

/** Each picture is sent again with every request, so old ones are left out once there are this many. */
const MOST = 16;

/** How many of the newest are kept then. Going well below MOST keeps the prompt cache useful for a while. */
const KEPT = 8;

/** How many of those that were left out can still be looked at, as files. */
const ON_DISK = 16;

/** What stands for a picture in the conversation, and all that is left of it once it is gone. */
const STAND_IN = /^\(Picture (\S+) was here\. It is gone\.\)$/;

/**
 * Keeps pictures out of the conversation, which is saved, and puts the newest ones back
 * into what is sent to the model. It tells the model where older ones are.
 *
 *   conversation:  words, (picture 1), words, (picture 2) ...   ─► saved
 *   to the model:  gone ... gone │ on disk, up to 16 │ shown, 8 to 16
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 * @param {object} [options] - what else to do
 * @param {boolean} [options.areFiles] - whether the pictures in what it is told are files from
 *     the start, for a model that can work with files
 */
export function registerForgetting(pi, {areFiles = false} = {}) {
  const shelf = new Shelf(ON_DISK);
  const shown = new Map();
  const forget = () => {
    shown.clear();
    shelf.clear();
  };
  pi.on("session_start", forget);
  pi.on("session_shutdown", forget);
  pi.on("message_end", ({message}) => {
    if (!mayHavePictures(message) || !message.content.some(part => part.type === "image"))
      return undefined;
    const content = message.content.map(part => part.type === "image" ? takeOut(part, shown) : part);
    if (areFiles && message.role === "user") {
      for (const [id, picture] of shown)
        shelf.put(id, picture);
    }
    return {message: {...message, content}};
  });
  pi.on("context", ({messages}) => {
    if (shown.size > MOST) {
      for (const [id, picture] of [...shown].slice(0, shown.size - KEPT)) {
        shelf.put(id, picture);
        shown.delete(id);
      }
    }
    for (const message of messages.filter(mayHavePictures))
      message.content = message.content.flatMap(part => putBack(part, shown, shelf));
    return {messages};
  });
}

/**
 * @param {object} message - a message of the conversation
 * @returns {boolean} whether there can be pictures in it: those that come with what the
 *     person says, and those of tools
 */
function mayHavePictures(message) {
  return Array.isArray(message.content) && ["user", "toolResult"].includes(message.role);
}

/**
 * @param {object} picture - a picture in a message
 * @param {Map<string, object>} shown - gets the picture
 * @returns {object} what stands for it in the conversation
 */
function takeOut(picture, shown) {
  const id = randomUUID().slice(0, 8);
  shown.set(id, picture);
  return {type: "text", text: `(Picture ${id} was here. It is gone.)`};
}

/**
 * @param {object} part - a part of a message
 * @param {Map<string, object>} shown - the pictures to show
 * @param {Shelf} shelf - the pictures that are files
 * @returns {object[]} what the model gets in its place
 */
function putBack(part, shown, shelf) {
  const [, id] = part.type === "text" && STAND_IN.exec(part.text) || [];
  const path = shelf.find(id);
  if (shown.has(id))
    return [shown.get(id), ...path ? [{type: "text", text: `(This picture is also the file ${path})`}] : []];
  return [path
    ? {type: "text", text: `(An old picture was here. It was taken out to save room. It is still in the file ${path})`}
    : part];
}
