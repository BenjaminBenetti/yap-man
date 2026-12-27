/** The tool that runs commands. */
const SHELL = "bash";

const REFUSAL = "The person has turned off running commands, in the settings of Yap Man.";

/**
 * Lets the model run commands, or not. yap-man chooses it with the command "/shell on"
 * or "/shell off". Until then none are run.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerShell(pi) {
  let isOn = false;
  pi.registerCommand("shell", {
    description: "Whether commands can be run: on or off",
    handler: async choice => {
      isOn = choice.trim() === "on";
      const tools = pi.getActiveTools();
      if (tools.includes(SHELL) !== isOn)
        pi.setActiveTools(isOn ? [...tools, SHELL] : tools.filter(name => name !== SHELL));
    },
  });
  // A script can also call tools that the model has not been given.
  pi.on("tool_call", ({toolName}) => toolName === SHELL && !isOn ? {block: true, reason: REFUSAL} : undefined);
}
