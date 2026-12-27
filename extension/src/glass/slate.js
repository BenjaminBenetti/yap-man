import Cogl from 'gi://Cogl';
import GObject from 'gi://GObject';

import {Pane} from './pane.js';

/*
 * Nearly black, so that text is as easy to read on top of a white page as anywhere. What
 * is behind only shines through a little. The frame is one line, as in a terminal.
 */
const CODE = `
vec2 uv = cogl_tex_coord_in[0].xy;
vec2 place = (uv - 0.5) * glass_size;
float edge = glass_distance(place);
float soft = 0.5 * glass_pixel;

vec3 color = mix(texture2D(glass_behind, uv).rgb, vec3(0.051, 0.051, 0.047), 0.92);
float line = smoothstep(-1.0 - soft, -1.0 + soft, edge);
color = mix(color, vec3(0.392, 0.365, 0.294), line);

// Around that, a thin dark line that sets it off from what is light, and a wide shadow.
float inside = 1.0 - smoothstep(-soft, soft, edge);
float rim = 0.8 * (1.0 - smoothstep(1.0 - soft, 1.0 + soft, edge));
float away = glass_distance(place - vec2(0.0, glass_margin * 0.2)) / (glass_margin * 0.75);
float shade = 1.0 - smoothstep(-0.45, 1.0, away);
float shadow = 0.4 * shade * shade;
float alpha = inside + (1.0 - inside) * max(rim, shadow);
cogl_color_out = vec4(color * inside, alpha) * cogl_color_in.a;
`;

/** Dark glass with a thin frame, like the window of a terminal. It is the same on anything. */
export const Slate = GObject.registerClass(
class YapManSlate extends Pane {
    /**
     * @returns {object} see Pane
     */
    _getShader() {
        return {hook: Cogl.SnippetHook.FRAGMENT, declarations: '', code: CODE};
    }
});
