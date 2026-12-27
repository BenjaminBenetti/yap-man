import Cogl from 'gi://Cogl';
import GObject from 'gi://GObject';
import Shell from 'gi://Shell';

// All sizes are in pixels of the stage. A monitor with a scale has smaller ones: glass_pixel.
const DECLARATIONS = `
uniform sampler2D glass_behind;
uniform vec2 glass_size;
uniform float glass_margin;
uniform float glass_radius;
uniform float glass_pixel;
uniform float glass_thickness;
uniform float glass_light;

// How far a place is from the edge of the pane: below 0 is inside.
float glass_distance(vec2 place) {
    vec2 corner = abs(place) - (glass_size * 0.5 - glass_margin - glass_radius);
    return length(max(corner, 0.0)) + min(max(corner.x, corner.y), 0.0) - glass_radius;
}
`;

/*
 * The pane from the side. Its edge is round, so light that comes from behind is bent
 * towards the middle there, more the closer it is to the edge:
 *
 *      ╭──────────────╮   ◄─ bevel, then flat
 *      ╰──────────────╯
 *       ↘    ↓    ↓  ↙
 */
const CODE = `
vec2 uv = cogl_tex_coord_in[0].xy;
vec2 place = (uv - 0.5) * glass_size;
float edge = glass_distance(place);
vec2 outward = vec2(
    glass_distance(place + vec2(1.0, 0.0)) - glass_distance(place - vec2(1.0, 0.0)),
    glass_distance(place + vec2(0.0, 1.0)) - glass_distance(place - vec2(0.0, 1.0)));
outward /= max(length(outward), 0.001);

// Snell's law, for glass that bends light 1.5 times as much as air.
float bevel = min(glass_radius, 28.0);
float inwards = clamp(-edge / bevel, 0.0, 1.0);
float tilt = 1.0 - inwards;
float rise = sqrt(inwards * (2.0 - inwards));
float turn = asin(tilt) - asin(tilt / 1.5);
vec2 bend = -outward * tan(turn) * (rise * bevel + glass_thickness) / glass_size;
vec3 light = vec3(
    texture2D(glass_behind, uv + bend * 1.08).r,
    texture2D(glass_behind, uv + bend).g,
    texture2D(glass_behind, uv + bend * 0.92).b);

// Livelier colors. For white text, only what is bright gets darker; for black text,
// everything gets lighter.
float luma = dot(light, vec3(0.2126, 0.7152, 0.0722));
light = max(mix(vec3(luma), light, 1.35), 0.0);
vec3 for_white = light * mix(1.0, 0.5, smoothstep(0.35, 1.0, luma)) + 0.025;
vec3 for_black = mix(light, vec3(1.0), 0.32);
light = mix(for_white, for_black, glass_light);

// Lamps at the top left and, weaker, at the bottom right shine on the edge.
float lamp = dot(outward, vec2(-0.5547, -0.8321));
float shine = pow(max(lamp, 0.0), 1.5) + 0.7 * pow(max(-lamp, 0.0), 2.0);
float line = 1.0 - smoothstep(1.15 - 0.65 * glass_pixel, 1.15 + 0.65 * glass_pixel, -edge);
light += line * (0.16 + 0.6 * shine);
light += tilt * tilt * tilt * (0.05 + 0.16 * shine);
float height = place.y / max(glass_size.y * 0.5 - glass_margin, 1.0);
light += 0.035 * (1.0 - smoothstep(-1.0, 0.2, height));

// A soft shadow a bit lower than the pane, and a thin one right at its edge.
float inside = 1.0 - smoothstep(-0.7 * glass_pixel, 0.7 * glass_pixel, edge);
float away = max(glass_distance(place - vec2(0.0, 6.0)), 0.0) / (glass_margin * 0.45);
float shadow = 0.17 * exp(-away * away) + 0.13 * exp(-max(edge, 0.0) / 2.0);
float alpha = inside + (1.0 - inside) * shadow;
cogl_color_out = vec4(clamp(light, 0.0, 1.0) * inside, alpha) * cogl_color_in.a;
`;

/** Makes a pane of glass of what it is put on: it bends light at its round edge, shines, and has a shadow. */
export const Lens = GObject.registerClass({
    Properties: {
        // From 0, for white text, to 1, for black text.
        'light': GObject.ParamSpec.double('light', null, null, GObject.ParamFlags.READWRITE, 0, 1, 0),
    },
}, class YapManLens extends Shell.GLSLEffect {
    /**
     * @param {object} options - how it looks
     * @param {number} options.margin - how much room there is around the pane for the shadow
     * @param {number} options.thickness - how thick it is: more bends more
     */
    _init({margin, thickness}) {
        super._init({name: 'lens'});
        this._light = 0;
        this._set('glass_margin', margin);
        this._set('glass_thickness', thickness);
        this._set('glass_light', 0);
    }

    /**
     * @returns {number} how light the glass is, from 0 to 1
     */
    get light() {
        return this._light;
    }

    /**
     * @param {number} value - see the getter
     */
    set light(value) {
        if (value === this._light)
            return;
        this._light = value;
        this._set('glass_light', value);
        this.queue_repaint();
        this.notify('light');
    }

    /**
     * @param {number} width - of the pane and its margins
     * @param {number} height - see width
     * @param {number} radius - of the corners
     * @param {number} scale - how many pixels of the monitor there are to one of the stage
     */
    setShape(width, height, radius, scale) {
        this._set('glass_size', width, height);
        this._set('glass_radius', radius);
        this._set('glass_pixel', 1 / scale);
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
