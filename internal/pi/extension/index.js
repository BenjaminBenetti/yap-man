/**
 * What yap-man adds to Pi: tools for the desktop and the web, and how fast to answer.
 *
 *   model ─► Pi ─► computer ─► yap-man ─► GNOME      looks, clicks, types
 *              └─► web_search ─► OpenAI              looks something up
 */
import {registerComputer} from "./computer.js";
import {registerForgetting} from "./forgetting.js";
import {registerSharpness} from "./sharpness.js";
import {registerSpeed} from "./speed.js";
import {registerWebSearch} from "./web-search.js";

/**
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export default function yapMan(pi) {
  const speed = registerSpeed(pi);
  registerComputer(pi);
  registerForgetting(pi);
  registerSharpness(pi);
  registerWebSearch(pi, speed);
}
