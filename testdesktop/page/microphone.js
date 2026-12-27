import {Connection} from './connection.js';

/** Sends the sound of the browser's microphone to the test desktop. Needs Chrome or a relative of it. */
export class Microphone {
    /**
     * @param {Function} onLevel - called with how loud it is, from 0 to 1
     */
    constructor(onLevel) {
        this._onLevel = onLevel;
    }

    /** @returns {boolean} whether the microphone is on */
    get isOn() {
        return Boolean(this._track);
    }

    /** Turns the microphone on; the browser asks for permission the first time. */
    async start() {
        if (!('MediaStreamTrackProcessor' in window))
            throw new Error('this page needs Chrome for the microphone');
        // The sound is left as it is, because yap-man gets it like that on a real desktop.
        const stream = await navigator.mediaDevices.getUserMedia({
            audio: {echoCancellation: false, noiseSuppression: false, autoGainControl: false},
        });
        [this._track] = stream.getAudioTracks();
        this._send(this._track);
    }

    /** Turns the microphone off. */
    stop() {
        this._track?.stop();
        this._track = null;
    }

    /**
     * Passes sound on until the track is stopped.
     *
     * @param {MediaStreamTrack} track - the microphone
     */
    async _send(track) {
        const reader = new MediaStreamTrackProcessor({track}).readable.getReader();
        let connection = null;
        for (;;) {
            const {value: piece, done} = await reader.read();
            if (done)
                break;
            connection ??= new Connection(`/microphone?rate=${piece.sampleRate}`, {});
            const {sound, level} = this._convert(piece);
            piece.close();
            connection.send(sound);
            this._onLevel(level);
        }
        connection?.close();
        this._onLevel(0);
    }

    /**
     * @param {AudioData} piece - some sound; of a stereo microphone, the left side is used
     * @returns {{sound: ArrayBuffer, level: number}} it as 16-bit samples, and how loud it is
     */
    _convert(piece) {
        const samples = new Float32Array(piece.numberOfFrames);
        piece.copyTo(samples, {planeIndex: 0, format: 'f32-planar'});
        const sound = Int16Array.from(samples, sample => Math.max(-1, Math.min(1, sample)) * 32767);
        const energy = samples.reduce((sum, sample) => sum + sample * sample, 0);
        return {sound: sound.buffer, level: Math.sqrt(energy / samples.length)};
    }
}
