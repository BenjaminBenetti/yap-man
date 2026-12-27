/** Changes the sample rate of a stream of sound, piece by piece without clicks in between. */
export class Resampler {
    /**
     * @param {number} from - samples a second that come in
     * @param {number} to - samples a second that go out
     */
    constructor(from, to) {
        this._step = from / to;
        this._at = 0;
        this._last = 0;
    }

    /**
     * @param {Float32Array} samples - the next piece
     * @returns {Float32Array} the same sound at the new rate
     */
    convert(samples) {
        const out = [];
        // Place 0 is the last sample of the piece before; this piece starts at 1.
        for (; this._at < samples.length; this._at += this._step) {
            const before = Math.floor(this._at);
            const left = before === 0 ? this._last : samples[before - 1];
            out.push(left + (samples[before] - left) * (this._at - before));
        }
        this._at -= samples.length;
        this._last = samples[samples.length - 1];
        return Float32Array.from(out);
    }
}
