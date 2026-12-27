import {ProgramProcess, yapMan} from '../engine/programProcess.js';
import {runProgram} from '../engine/runProgram.js';

/**
 * The models that turn speech into text on this computer. The yap-man program
 * downloads and runs them; see cmd/yap-man/local.go.
 */
export class LocalAI {
    /**
     * @returns {Promise<{installed: boolean, total: number, missing: number, card: boolean}>}
     *     what is downloaded, in bytes, and whether there is a graphics card to run it on
     */
    async loadStatus() {
        return JSON.parse(await runProgram(['local', 'status']));
    }

    /**
     * Downloads what is missing, tries it, and turns it on.
     *
     * @param {Function} onProgress - called with how many bytes there are, and of how many;
     *     without any once everything is there and is being tried
     * @returns {Promise} rejected with an Error for the user if it does not work out; never
     *     settled after cancel
     */
    install(onProgress) {
        return new Promise((resolve, reject) => {
            const steps = {
                progress: ({done = 0, total}) => onProgress(done, total),
                trying: () => onProgress(),
                ready: () => resolve(),
                error: ({message}) => reject(new Error(message)),
                ended: () => reject(new Error('the download stopped')),
            };
            this._process = new ProgramProcess(yapMan('local', 'install'), event => steps[event.event]?.(event));
            this._process.start();
        });
    }

    /** Stops a download. What has arrived is kept for the next time. */
    cancel() {
        this._process?.stop();
        this._process = null;
    }

    /**
     * @param {boolean} isOn - whether to use this computer instead of the server
     * @returns {Promise} rejected with an Error for the user if it cannot be changed
     */
    turn(isOn) {
        return runProgram(['local', isOn ? 'on' : 'off']);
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
