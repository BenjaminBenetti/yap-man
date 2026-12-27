import {writeFileSync} from "node:fs";
import {join} from "node:path";

/** The file with the name of the conversation to go on with. See internal/pi/conversation.go. */
const CURRENT = "current";

/**
 * Remembers which conversation this is, for the next time that Pi starts.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerRemembering(pi) {
  pi.on("session_start", (_event, {sessionManager}) => {
    // Without a file nothing is saved, so there is nothing to go on with either.
    if (sessionManager.getSessionFile())
      writeFileSync(join(sessionManager.getSessionDir(), CURRENT), sessionManager.getSessionId(), {mode: 0o600});
  });
}
