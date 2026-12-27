import Gio from 'gi://Gio';
import GLib from 'gi://GLib';

const PROGRAM = GLib.build_filenamev([GLib.get_home_dir(), '.local', 'bin', 'yap-man']);
const FILE = GLib.build_filenamev([GLib.get_user_config_dir(), 'yap-man', 'config.json']);

/**
 * The server that Yap Man uses. The yap-man program saves it and tries it, so
 * that there is one place that knows how; see cmd/yap-man.
 */
export class Connection {
    /**
     * @returns {{server: string, key: string}} what is saved; empty if nothing is
     */
    load() {
        try {
            const [, data] = GLib.file_get_contents(FILE);
            return {server: '', key: '', ...JSON.parse(new TextDecoder().decode(data))};
        } catch {
            return {server: '', key: ''};
        }
    }

    /**
     * @param {string} server - the server's address
     * @param {string} key - its API key
     * @returns {Promise} rejected with an Error for the user if it cannot be saved
     */
    save(server, key) {
        // The key is not an argument, because every program can see those.
        return this._run(['setup', '-server', server], `${key}\n`);
    }

    /**
     * @returns {Promise} rejected with an Error for the user if the saved server does not let us in
     */
    check() {
        return this._run(['check'], '');
    }

    /**
     * @param {string[]} command - what the program should do
     * @param {string} input - what it reads
     * @returns {Promise} done when the program is
     */
    _run(command, input) {
        return new Promise((resolve, reject) => {
            const process = Gio.Subprocess.new([PROGRAM, ...command], Gio.SubprocessFlags.STDIN_PIPE |
                Gio.SubprocessFlags.STDOUT_SILENCE | Gio.SubprocessFlags.STDERR_PIPE);
            process.communicate_utf8_async(input, null, (_process, result) => {
                try {
                    const [, , problem] = process.communicate_utf8_finish(result);
                    if (process.get_successful())
                        resolve();
                    else
                        reject(new Error(problem.trim().replace(/^yap-man: /, '')));
                } catch (error) {
                    reject(error);
                }
            });
        });
    }
}
