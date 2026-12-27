import GObject from 'gi://GObject';
import Shell from 'gi://Shell';

// All sizes are in pixels of the stage. A monitor with a scale has smaller ones: glass_pixel.
const SHAPE = `
uniform sampler2D glass_behind;
uniform vec2 glass_size;
uniform float glass_margin;
uniform float glass_radius;
uniform float glass_pixel;

// How far a place is from the edge of the pane: below 0 is inside.
float glass_distance(vec2 place) {
    vec2 corner = abs(place) - (glass_size * 0.5 - glass_margin - glass_radius);
    return length(max(corner, 0.0)) + min(max(corner.x, corner.y), 0.0) - glass_radius;
}
`;

/**
 * Cuts a pane with round corners out of what it is put on, with room around it for a
 * shadow. What the pane is made of is up to those that extend this.
 */
export const Pane = GObject.registerClass({
    GTypeFlags: GObject.TypeFlags.ABSTRACT,
}, class YapManPane extends Shell.GLSLEffect {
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
     * Suits it to the color of the text on it. Not every kind has to change for that.
     *
     * @param {boolean} _isLight - whether it is for black text, and not for white text
     */
    setLight(_isLight) {
    }

    /**
     * @returns {{hook: Cogl.SnippetHook, declarations: string, code: string}} draws it: sets
     *     cogl_color_out, and can use what is in SHAPE
     */
    _getShader() {
        throw new Error('Each kind of pane has its own.');
    }

    /** Called once for each kind, as all of a kind share the shader. */
    vfunc_build_pipeline() {
        const {hook, declarations, code} = this._getShader();
        this.add_glsl_snippet(hook, `${SHAPE}${declarations}`, code, true);
    }

    /**
     * @param {string} name - a uniform
     * @param {...number} values - its value
     */
    _set(name, ...values) {
        this.set_uniform_float(this.get_uniform_location(name), values.length, values);
    }
});
