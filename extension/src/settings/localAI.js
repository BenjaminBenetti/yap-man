import {ProgramProcess, yapMan} from '../engine/programProcess.js';
import {runProgram} from '../engine/runProgram.js';

/**
 * @param {string} command - what to do about the models
 * @param {boolean} isSmall - whether it is about the smaller ones
 * @returns {string[]} the arguments for the yap-man program
 */
function argumentsFor(command, isSmall) {
    return ['local', command, ...isSmall ? ['-small'] : []];
}

/**
 * The models that turn speech into text on this computer. The yap-man program
 * downloads and runs them; see cmd/yap-man/local.go.
 */
export class LocalAI {
    /**
     * @param {boolean} isSmall - whether it is about the smaller models
     * @returns {Promise<{installed: boolean, total: number, missing: number, used: number, card: boolean}>}
     *     what is downloaded of them, in bytes, what all downloads take up, and whether there is a
     *     graphics card to run it on
     */
    async loadStatus(isSmall) {
        return JSON.parse(await runProgram(argumentsFor('status', isSmall)));
    }

    /**
     * Downloads what is missing, tries it, and turns it on.
     *
     * @param {boolean} isSmall - whether to use the smaller models
     * @param {Function} onProgress - called with how many bytes there are, and of how many;
     *     without any once everything is there and is being tried
     * @returns {Promise} rejected with an Error for the user if it does not work out; never
     *     settled after cancel
     */
    install(isSmall, onProgress) {
        return new Promise((resolve, reject) => {
            const steps = {
                progress: ({done = 0, total}) => onProgress(done, total),
                trying: () => onProgress(),
                ready: () => resolve(),
                error: ({message}) => reject(new Error(message)),
                ended: () => reject(new Error('the download stopped')),
            };
            this._process = new ProgramProcess(yapMan(...argumentsFor('install', isSmall)), event => steps[event.event]?.(event));
            this._process.start();
        });
    }

    /** Stops a download. What has arrived is kept for the next time. */
    cancel() {
        this._process?.stop();
        this._process = null;
    }

    /**
     * Uses this computer instead of the server.
     *
     * @param {boolean} isSmall - whether with the smaller models
     * @returns {Promise} rejected with an Error for the user if it cannot be changed
     */
    turnOn(isSmall) {
        return runProgram(argumentsFor('on', isSmall));
    }

    /**
     * Uses the server.
     *
     * @returns {Promise} rejected with an Error for the user if it cannot be changed
     */
    turnOff() {
        return runProgram(['local', 'off']);
    }

    /**
     * Deletes the downloads.
     *
     * @returns {Promise} rejected with an Error for the user if they cannot be deleted
     */
    remove() {
        return runProgram(['local', 'remove']);
    }
}
