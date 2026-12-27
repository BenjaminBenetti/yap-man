/** The service tiers that OpenAI calls by other names than people do. */
const TIERS = {fast: "priority"};

/**
 * Asks OpenAI for the chosen speed with each request. yap-man chooses it with
 * the command "/speed NAME"; "standard" asks for nothing.
 *
 * @param {import("@earendil-works/pi-coding-agent").ExtensionAPI} pi - the harness
 * @returns {{addTo: (payload: object) => object}} adds the speed to a request
 */
export function registerSpeed(pi) {
  let tier;
  const speed = {
    addTo: payload => tier ? {...payload, service_tier: tier} : payload,
  };
  pi.registerCommand("speed", {
    description: "How fast to answer: standard, or a service tier of OpenAI",
    handler: async name => {
      const chosen = name.trim();
      tier = !chosen || chosen === "standard" ? undefined : TIERS[chosen] ?? chosen;
    },
  });
  pi.on("before_provider_request", event => speed.addTo(event.payload));
  return speed;
}
