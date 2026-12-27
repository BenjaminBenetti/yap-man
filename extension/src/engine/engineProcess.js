import Gio from 'gi://Gio';
import GLib from 'gi://GLib';

const PROGRAM = GLib.build_filenamev([GLib.get_home_dir(), '.local', 'bin', 'yap-man']);

/**
 * Runs `yap-man engine`, which records and talks to the server, and exchanges
 * JSON lines with it. See internal/engine/protocol.go for what they hold.
 */
export class EngineProcess {
    /**
     * @param {Function} onEvent - called with each event from the engine, and with an "ended"
     *     event if the engine ends by itself
     */
    constructor(onEvent) {
        this._onEvent = onEvent;
    }

    /**
     * Sends a command, starting the engine if it is not running.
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
            this._onEvent({event: 'error', message: `Yap Man cannot start: ${error.message}`});
            this.stop();
        }
    }

    /** Stops the engine; what it is working on is dropped. */
    stop() {
        this._cancellable?.cancel();
        this._process?.force_exit();
        this._process = null;
        this._input = null;
        this._cancellable = null;
    }

    /** Starts the engine and begins reading its events. */
    _start() {
        this._process = Gio.Subprocess.new([PROGRAM, 'engine'],
            Gio.SubprocessFlags.STDIN_PIPE | Gio.SubprocessFlags.STDOUT_PIPE);
        this._input = this._process.get_stdin_pipe();
        this._cancellable = new Gio.Cancellable();
        const output = new Gio.DataInputStream({
            base_stream: this._process.get_stdout_pipe(),
            close_base_stream: true,
        });
        this._read(output, this._process, this._cancellable);
    }

    /**
     * Reads one event, then the next, until the engine ends.
     *
     * @param {Gio.DataInputStream} output - the engine's output
     * @param {Gio.Subprocess} process - the engine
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
                console.error('yap-man: reading from the engine failed', error);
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
