import Cogl from 'gi://Cogl';
import GObject from 'gi://GObject';
import Shell from 'gi://Shell';

// All sizes are in pixels.
const DECLARATIONS = `
uniform sampler2D glass_behind;
uniform vec2 glass_size;
uniform float glass_margin;
uniform float glass_radius;

// How far a place is from the edge of the pane: below 0 is inside.
float glass_distance(vec2 place) {
    vec2 corner = abs(place) - (glass_size * 0.5 - glass_margin - glass_radius);
    return length(max(corner, 0.0)) + min(max(corner.x, corner.y), 0.0) - glass_radius;
}
`;

const CODE = `
vec2 uv = cogl_tex_coord_in[0].xy;
vec2 place = (uv - 0.5) * glass_size;
float edge = glass_distance(place);
float depth = max(-edge, 0.0);

// The rim is round, so it bends what is behind it, and each color a bit differently.
vec2 outward = vec2(
    glass_distance(place + vec2(1.0, 0.0)) - glass_distance(place - vec2(1.0, 0.0)),
    glass_distance(place + vec2(0.0, 1.0)) - glass_distance(place - vec2(0.0, 1.0)));
outward /= max(length(outward), 0.001);
float slope = pow(clamp(1.0 - depth / 20.0, 0.0, 1.0), 2.2);
vec2 bend = -outward * slope * 34.0 / glass_size;
vec3 light = vec3(
    texture2D(glass_behind, uv + bend * 1.16).r,
    texture2D(glass_behind, uv + bend).g,
    texture2D(glass_behind, uv + bend * 0.84).b);

// Livelier colors, but dark enough for white text on anything.
float luma = dot(light, vec3(0.2126, 0.7152, 0.0722));
light = max(mix(vec3(luma), light, 1.45), 0.0);
light *= mix(1.0, 0.46, clamp(luma, 0.0, 1.0));
light = mix(light, vec3(0.075, 0.075, 0.105), 0.36);

// Light falls on it from the top left, and leaves at the bottom right.
float height = place.y / max(glass_size.y * 0.5 - glass_margin, 1.0);
light += 0.055 * (1.0 - smoothstep(-1.0, 0.35, height));
float facing = pow(abs(dot(outward, vec2(-0.5547, -0.8321))), 1.6);
light += slope * (0.03 + 0.13 * facing);
light += (1.0 - smoothstep(0.4, 1.9, depth)) * (0.10 + 0.52 * facing);

// The shadow lies a bit lower than the pane.
float inside = 1.0 - smoothstep(-0.7, 0.7, edge);
float away = max(glass_distance(place - vec2(0.0, 5.0)), 0.0) / (glass_margin * 0.42);
float shadow = 0.36 * exp(-away * away);
float alpha = inside + (1.0 - inside) * shadow;
cogl_color_out = vec4(clamp(light, 0.0, 1.0) * inside, alpha) * cogl_color_in.a;
`;

/** Makes a pane of glass of what it is put on: with a round, shining rim, and a shadow. */
export const Lens = GObject.registerClass(
class YapManLens extends Shell.GLSLEffect {
    /**
     * @param {number} margin - how much room there is around the pane for the shadow
     */
    _init(margin) {
        super._init();
        this._set('glass_margin', margin);
    }

    /**
     * @param {number} width - of the pane and its margins
     * @param {number} height - see width
     * @param {number} radius - of the corners
     */
    setShape(width, height, radius) {
        this._set('glass_size', width, height);
        this._set('glass_radius', radius);
        this.queue_repaint();
    }

    /** Called once for all of them, as they share the shader. */
    vfunc_build_pipeline() {
        this.add_glsl_snippet(Cogl.SnippetHook.FRAGMENT, DECLARATIONS, CODE, true);
    }

    /**
     * @param {string} name - a uniform
     * @param {...number} values - its value
     */
    _set(name, ...values) {
        this.set_uniform_float(this.get_uniform_location(name), values.length, values);
    }
});
