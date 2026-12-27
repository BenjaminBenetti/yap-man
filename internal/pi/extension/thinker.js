/**
 * What yap-man adds to the Pi that does the work: a way to talk to the hands and to
 * search the web, how fast to answer, what to leave out of a conversation, and whether
 * to run commands. The tools for files and commands are Pi's own.
 *
 *   model ─► Pi ─► message ──► yap-man ─► hands      asks, or says how far it is
 *              ├─► web_search ─► OpenAI              looks something up
 *              ├─► bash, read, edit, write ...       works
 *              └─► codemode ─► MCP servers           uses other services
 */
import {registerForgetting} from "./forgetting.js";
import {registerMessage} from "./message.js";
import {registerRemembering} from "./remembering.js";
import {registerSharpness} from "./sharpness.js";
import {registerShell} from "./shell.js";
import {registerSpeed} from "./speed.js";
import {registerWebSearch} from "./web-search.js";

const MESSAGE = {
  description: "Sends a message to your partner, the hands, while you go on working. Pictures among the files are " +
    "shown to it. You do not wait for an answer: if there is one, it comes to you by itself. Not for the result of " +
    "your work: your last words go to your partner anyway.",
};

/**
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export default function thinker(pi) {
  const speed = registerSpeed(pi);
  registerMessage(pi, MESSAGE);
  registerRemembering(pi);
  registerForgetting(pi, {areFiles: true});
  registerShell(pi);
  registerSharpness(pi);
  registerWebSearch(pi, speed);
}
