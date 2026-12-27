/** The models that take pictures in their full size. */
const SHARP = /^gpt-([6-9]|\d\d)/;

/**
 * Has the model see screenshots in full, as small text and places on the screen
 * get lost otherwise.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 */
export function registerSharpness(pi) {
  pi.on("before_provider_request", ({payload}) => {
    if (!SHARP.test(payload.model) || !Array.isArray(payload.input))
      return undefined;
    const sharpen = part => part.type === "input_image" ? {...part, detail: "original"} : part;
    return {
      ...payload,
      input: payload.input.map(item =>
        Array.isArray(item.output) ? {...item, output: item.output.map(sharpen)} : item),
    };
  });
}
