import GLib from 'gi://GLib';

import {runProgram} from '../engine/runProgram.js';

const FILE = GLib.build_filenamev([GLib.get_user_config_dir(), 'yap-man', 'config.json']);

const EMPTY = {local: false, small: false, device: '', server: '', key: ''};

/**
 * The server that Yap Man uses. The yap-man program saves it and tries it, so
 * that there is one place that knows how; see cmd/yap-man.
 */
export class Connection {
    /**
     * @returns {{local: boolean, small: boolean, device: string, server: string, key: string}} what is
     *     saved: whether to do without the server, whether with smaller models, what those run on, and
     *     what the server is; empty if nothing is
     */
    load() {
        try {
            const [, data] = GLib.file_get_contents(FILE);
            return {...EMPTY, ...JSON.parse(new TextDecoder().decode(data))};
        } catch {
            return EMPTY;
        }
    }

    /**
     * @param {string} server - the server's address
     * @param {string} key - its API key
     * @returns {Promise} rejected with an Error for the user if it cannot be saved
     */
    save(server, key) {
        // The key is not an argument, because every program can see those.
        return runProgram(['setup', '-server', server], `${key}\n`);
    }

    /**
     * @returns {Promise} rejected with an Error for the user if the saved server does not let us in
     */
    check() {
        return runProgram(['check']);
    }
}
