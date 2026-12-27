const BLOCKS = [...'▂▃▄▅▆▇█'];
const SPINNER = [...'⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏'];

// The loudness of a quiet room and of a clear voice, as powers of ten.
const QUIET = -2.5;
const LOUD = -0.9;

// How many blocks it goes down at a time. It goes up at once.
const FALL = 2;

/** Draws loudness as a block that grows, and waiting as a spinner, with letters. */
export class Meter {
    /** Starts out quiet. */
    constructor() {
        this._height = 0;
        this._turn = 0;
    }

    /**
     * @param {number} level - how loud it is, from 0 to 1
     */
    hear(level) {
        const share = (Math.log10(Math.max(level, 1e-5)) - QUIET) / (LOUD - QUIET);
        const height = Math.round(Math.min(Math.max(share, 0), 1) * (BLOCKS.length - 1));
        this._height = Math.max(height, this._height - FALL);
    }

    /** Turns the spinner a bit further. */
    spin() {
        this._turn = (this._turn + 1) % SPINNER.length;
    }

    /**
     * @returns {string} the block for how loud it is
     */
    get block() {
        return BLOCKS[this._height];
    }

    /**
     * @returns {string} the spinner as it is now
     */
    get spinner() {
        return SPINNER[this._turn];
    }
}
