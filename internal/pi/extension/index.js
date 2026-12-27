/**
 * What yap-man adds to Pi: tools for the desktop and the web, how fast to answer, what
 * to leave out of a conversation, and whether to run commands.
 *
 *   model ─► Pi ─► computer ─► yap-man ─► GNOME      looks, clicks, types
 *              ├─► present ──► yap-man ─► GNOME      shows a page
 *              ├─► annotate ─► yap-man ─► GNOME      puts notes beside things
 *              ├─► new_conversation ─► yap-man       starts over
 *              └─► web_search ─► OpenAI              looks something up
 */
import {registerAnnotate} from "./annotate.js";
import {registerComputer} from "./computer.js";
import {registerConversation} from "./conversation.js";
import {registerForgetting} from "./forgetting.js";
import {registerPresent} from "./present.js";
import {registerSharpness} from "./sharpness.js";
import {registerShell} from "./shell.js";
import {registerSpeed} from "./speed.js";
import {registerWebSearch} from "./web-search.js";

/**
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export default function yapMan(pi) {
  const speed = registerSpeed(pi);
  registerComputer(pi);
  registerPresent(pi);
  registerAnnotate(pi);
  registerConversation(pi);
  registerForgetting(pi);
  registerShell(pi);
  registerSharpness(pi);
  registerWebSearch(pi, speed);
}
