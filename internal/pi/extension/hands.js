/**
 * What yap-man adds to the Pi that talks to the person and uses the desktop.
 *
 *   model ─► Pi ─► computer ─► yap-man ─► GNOME      looks, clicks, types
 *              ├─► present ──► yap-man ─► GNOME      shows a page
 *              ├─► annotate ─► yap-man ─► GNOME      puts notes beside things
 *              ├─► message ──► yap-man ─► thinker    hands work over
 *              ├─► new_conversation ─► yap-man       starts over
 *              └─► web_search ─► OpenAI              looks something up
 */
import {registerAnnotate} from "./annotate.js";
import {registerComputer} from "./computer.js";
import {registerConversation} from "./conversation.js";
import {registerForgetting} from "./forgetting.js";
import {registerMessage} from "./message.js";
import {registerPresent} from "./present.js";
import {registerRemembering} from "./remembering.js";
import {registerSharpness} from "./sharpness.js";
import {registerSpeed} from "./speed.js";
import {registerWebSearch} from "./web-search.js";

const MESSAGE = {
  description: "Sends a message to the thinker, and files if you have any. It gets the exact words of the person along " +
    "with it. You do not wait: its answer comes to you later, by itself. While it works, a message reaches it in " +
    "between, so you can add or change something.",
  screen: "Also send what you saw last: your last screenshot, or else the pictures that came with what the person said",
};

/**
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export default function hands(pi) {
  const speed = registerSpeed(pi);
  registerComputer(pi);
  registerPresent(pi);
  registerAnnotate(pi);
  registerMessage(pi, MESSAGE);
  registerConversation(pi);
  registerRemembering(pi);
  registerForgetting(pi);
  registerSharpness(pi);
  registerWebSearch(pi, speed);
}
