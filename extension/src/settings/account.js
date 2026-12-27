import Gio from 'gi://Gio';

import {runProgram} from '../engine/runProgram.js';

/** The ChatGPT account that computer control uses. Pi keeps it; see internal/pi. */
export class Account {
    /**
     * Has the user sign in, in their browser.
     *
     * @returns {Promise} rejected with an Error for the user if they did not
     */
    async signIn() {
        this._cancellable = new Gio.Cancellable();
        try {
            await runProgram(['agent', 'login'], '', this._cancellable);
        } finally {
            this._cancellable = null;
        }
    }

    /** Stops waiting for the user to sign in. */
    cancel() {
        this._cancellable?.cancel();
    }

    /**
     * @returns {Promise} done when the account is forgotten
     */
    signOut() {
        return runProgram(['agent', 'logout']);
    }

    /**
     * @returns {Promise<object[]>} the models that the account can use, each with what can be
     *     chosen for it: efforts and speeds. Rejected with an Error for the user without an account.
     */
    async loadModels() {
        return JSON.parse(await runProgram(['agent', 'models']));
    }
}
