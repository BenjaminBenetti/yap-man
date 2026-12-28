import {Connection} from './connection.js';

// What the desktop sends, in 16-bit mono samples a second.
const RATE = 48000;

/** How much sound is kept ready, in seconds, so that a late piece is not a gap. */
const READY = 0.04;

/** The most that may be ready. More would only be a delay. */
const MOST_READY = 0.2;

/** Plays the sound of the test desktop. */
export class Speakers {
    /** @returns {boolean} whether the sound is on */
    get isOn() {
        return Boolean(this._output);
    }

    /** Turns the sound on. Browsers only allow that after a click. */
    start() {
        this._output = new AudioContext({sampleRate: RATE, latencyHint: 'interactive'});
        this._end = 0;
        this._connection = new Connection('/speakers', {onMessage: sound => this._play(new Int16Array(sound))});
    }

    /** Turns the sound off. */
    stop() {
        this._connection.close();
        this._output.close();
        this._output = null;
    }

    /**
     * Plays a piece of sound right after the last one.
     *
     * @param {Int16Array} samples - the sound
     */
    _play(samples) {
        const now = this._output.currentTime;
        if (this._end < now)
            this._end = now + READY;
        if (this._end > now + MOST_READY)
            return;
        const buffer = this._output.createBuffer(1, samples.length, RATE);
        buffer.copyToChannel(Float32Array.from(samples, sample => sample / 32768), 0);
        const piece = new AudioBufferSourceNode(this._output, {buffer});
        piece.connect(this._output.destination);
        piece.start(this._end);
        this._end += buffer.duration;
    }
}
