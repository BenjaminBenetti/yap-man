import Gio from 'gi://Gio';

import {PROGRAM} from '../engine/program.js';

/**
 * Runs one command of the yap-man program until it is done.
 *
 * @param {string[]} command - what the program should do
 * @param {string} [input] - what it reads
 * @param {Gio.Cancellable} [cancellable] - ends it early
 * @returns {Promise<string>} what it prints; rejected with an Error for the user if it fails
 */
export function runProgram(command, input = '', cancellable = null) {
    return new Promise((resolve, reject) => {
        const process = Gio.Subprocess.new([PROGRAM, ...command], Gio.SubprocessFlags.STDIN_PIPE |
            Gio.SubprocessFlags.STDOUT_PIPE | Gio.SubprocessFlags.STDERR_PIPE);
        // Interrupted, as by Ctrl+C, so that it can end what it started.
        cancellable?.connect(() => process.send_signal(2));
        process.communicate_utf8_async(input, null, (_process, result) => {
            try {
                const [, output, problem] = process.communicate_utf8_finish(result);
                if (process.get_successful())
                    resolve(output);
                else
                    reject(new Error(problem.trim().replace(/^yap-man: /, '')));
            } catch (error) {
                reject(error);
            }
        });
    });
}
