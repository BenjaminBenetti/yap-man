import {getMixerControl} from 'resource:///org/gnome/shell/ui/status/volume.js';

/** What headphones say they are, if they are not just plugged into the computer. */
const FORM_FACTORS = ['headphone', 'headset'];

/**
 * @param {Gvc.MixerSink} sink - what plays the sound
 * @returns {boolean} whether that is headphones, going by what GNOME picks its icon by
 */
function isHeadphones(sink) {
    if (FORM_FACTORS.includes(sink.get_form_factor()))
        return true;
    return sink.get_ports().length > 0 && sink.get_port().port.toLowerCase().includes('headphone');
}

/** Tells whether the sound goes to headphones, where no microphone hears it. */
export class SoundOutput {
    /**
     * @param {Function} onChange - called when that changes, and not for how it is now
     */
    constructor(onChange) {
        this._isHeadphones = false;
        this._control = getMixerControl();
        this._control.connectObject(
            'state-changed', () => this._follow(),
            'default-sink-changed', () => this._follow(), this);
        this._follow();
        this._onChange = onChange;
    }

    /** @returns {boolean} whether the sound goes to headphones */
    get isHeadphones() {
        return this._isHeadphones;
    }

    /** Stops watching. */
    destroy() {
        this._sink?.disconnectObject(this);
        this._sink = null;
        this._control.disconnectObject(this);
    }

    /** Watches what plays the sound now. Something can be plugged into it later. */
    _follow() {
        this._sink?.disconnectObject(this);
        this._sink = this._control.get_default_sink();
        this._sink?.connectObject('notify::port', () => this._check(), this);
        this._check();
    }

    /** Reports a change, if there is one. */
    _check() {
        const areHeadphones = Boolean(this._sink) && isHeadphones(this._sink);
        if (areHeadphones === this._isHeadphones)
            return;
        this._isHeadphones = areHeadphones;
        this._onChange?.();
    }
}
