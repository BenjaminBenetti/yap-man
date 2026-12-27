import Gio from 'gi://Gio';
import GLib from 'gi://GLib';

import {PROGRAM} from './program.js';

/**
 * Prepares a command of the yap-man program:
 *
 *   engine:     records and talks to the server; see internal/engine/protocol.go
 *   agent run:  controls the computer; see internal/agent/protocol.go
 *
 * @param {...string} args - the command
 * @returns {Function} starts it, for a ProgramProcess
 */
export function yapMan(...args) {
    return () => Gio.Subprocess.new([PROGRAM, ...args],
        Gio.SubprocessFlags.STDIN_PIPE | Gio.SubprocessFlags.STDOUT_PIPE);
}

/** Runs a program and exchanges JSON lines with it. */
export class ProgramProcess {
    /**
     * @param {Function} launch - starts the program and returns its Gio.Subprocess, with pipes
     *     for its input and output
     * @param {Function} onEvent - called with each event from the program, and with an "ended"
     *     event if it ends by itself
     */
    constructor(launch, onEvent) {
        this._launch = launch;
        this._onEvent = onEvent;
    }

    /**
     * @returns {boolean} whether the program is running
     */
    get isRunning() {
        return Boolean(this._process);
    }

    /** Starts the program, unless it is running. */
    start() {
        try {
            if (!this._process)
                this._start();
        } catch (error) {
            this._fail(error);
        }
    }

    /**
     * Sends a command, starting the program if it is not running.
     *
     * @param {object} command - what to send
     */
    send(command) {
        try {
            if (!this._process)
                this._start();
            const line = new TextEncoder().encode(`${JSON.stringify(command)}\n`);
            this._input.write_all(line, null);
        } catch (error) {
            this._fail(error);
        }
    }

    /** Stops the program; what it is working on is dropped. */
    stop() {
        this._cancellable?.cancel();
        this._process?.force_exit();
        this._process = null;
        this._input = null;
        this._cancellable = null;
    }

    /**
     * @param {Error} error - why the program does not run
     */
    _fail(error) {
        this._onEvent({event: 'error', message: `Yap Man cannot start: ${error.message}`});
        this.stop();
    }

    /** Starts the program and begins reading its events. */
    _start() {
        this._process = this._launch();
        this._input = this._process.get_stdin_pipe();
        this._cancellable = new Gio.Cancellable();
        const output = new Gio.DataInputStream({
            base_stream: this._process.get_stdout_pipe(),
            close_base_stream: true,
        });
        this._read(output, this._process, this._cancellable);
    }

    /**
     * Reads one event, then the next, until the program ends.
     *
     * @param {Gio.DataInputStream} output - the program's output
     * @param {Gio.Subprocess} process - the program
     * @param {Gio.Cancellable} cancellable - ends the reading
     */
    _read(output, process, cancellable) {
        output.read_line_async(GLib.PRIORITY_DEFAULT, cancellable, (stream, result) => {
            let line = null;
            try {
                [line] = stream.read_line_finish_utf8(result);
            } catch (error) {
                if (error.matches(Gio.IOErrorEnum, Gio.IOErrorEnum.CANCELLED))
                    return;
                console.error('yap-man: reading from the program failed', error);
            }
            if (process !== this._process)
                return;
            if (line === null) {
                this.stop();
                this._onEvent({event: 'ended'});
                return;
            }
            try {
                this._onEvent(JSON.parse(line));
            } catch (error) {
                console.error('yap-man: handling an event failed', error);
            }
            this._read(output, process, cancellable);
        });
    }
}
