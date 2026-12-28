import Cogl from 'gi://Cogl';
import GObject from 'gi://GObject';
import Shell from 'gi://Shell';

import {shares} from '../theme/color.js';

// How dark the line around the frame is. Around a light pane, it would be a second frame.
const RIM = 0.8;
const LIGHT_RIM = 0.2;

// All sizes are in pixels of the stage. A monitor with a scale has smaller ones: glass_pixel.
const DECLARATIONS = `
uniform sampler2D glass_behind;
uniform vec2 glass_size;
uniform float glass_margin;
uniform float glass_radius;
uniform float glass_pixel;
uniform vec3 glass_color;
uniform vec3 glass_line;
uniform float glass_rim;

// How far a place is from the edge of the pane: below 0 is inside.
float glass_distance(vec2 place) {
    vec2 corner = abs(place) - (glass_size * 0.5 - glass_margin - glass_radius);
    return length(max(corner, 0.0)) + min(max(corner.x, corner.y), 0.0) - glass_radius;
}
`;

/*
 * Nearly one color, so that text is as easy to read on top of one page as of another. What
 * is behind only shines through a little. The frame is one line, as in a terminal.
 */
const CODE = `
vec2 uv = cogl_tex_coord_in[0].xy;
vec2 place = (uv - 0.5) * glass_size;
float edge = glass_distance(place);
float soft = 0.5 * glass_pixel;

vec3 color = mix(texture2D(glass_behind, uv).rgb, glass_color, 0.92);
float line = smoothstep(-1.0 - soft, -1.0 + soft, edge);
color = mix(color, glass_line, line);

// Around that, a thin dark line that sets it off from what is light, and a wide shadow.
float inside = 1.0 - smoothstep(-soft, soft, edge);
float rim = glass_rim * (1.0 - smoothstep(1.0 - soft, 1.0 + soft, edge));
float away = glass_distance(place - vec2(0.0, glass_margin * 0.2)) / (glass_margin * 0.75);
float shade = 1.0 - smoothstep(-0.45, 1.0, away);
float shadow = 0.4 * shade * shade;
float alpha = inside + (1.0 - inside) * max(rim, shadow);
cogl_color_out = vec4(color * inside, alpha) * cogl_color_in.a;
`;

/**
 * Cuts a pane with a thin frame out of what it is put on, like the window of a
 * terminal, with room around it for a shadow. It looks the same on anything.
 */
export const Pane = GObject.registerClass(
class YapManPane extends Shell.GLSLEffect {
    /**
     * @param {number} margin - how much room there is around the pane
     */
    _init(margin) {
        super._init();
        this._set('glass_margin', margin);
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

    /**
     * @param {object} colors - those of the theme
     */
    setColors({background, frame, isDark}) {
        this._set('glass_color', ...shares(background));
        this._set('glass_line', ...shares(frame));
        this._set('glass_rim', isDark ? RIM : LIGHT_RIM);
        this.queue_repaint();
    }

    /** Called once, as all of them share the shader. */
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
