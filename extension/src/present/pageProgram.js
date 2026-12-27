import Gio from 'gi://Gio';
import GLib from 'gi://GLib';

// How long it may take to print a page.
const TIMEOUT_S = 30;

const LONGEST_COMPLAINT = 300;

Gio._promisify(Gio.Subprocess.prototype, 'communicate_utf8_async', 'communicate_utf8_finish');

/**
 * A program that prints a page, for one that keeps up with something:
 *
 *   start ─► run it ─► onPage ─► wait ─► run it ─► onPage ─► ... ─► stop
 */
export class PageProgram {
    /**
     * @param {string} path - the program
     * @param {number} [every] - how many seconds to wait before it runs again; without that, it
     *     runs once
     * @param {object} report - what to call
     * @param {Function} report.onPage - with each page
     * @param {Function} report.onFailure - with a message, for each time that there was none
     */
    constructor(path, every, {onPage, onFailure}) {
        this._path = path;
        this._every = every;
        this._onPage = onPage;
        this._onFailure = onFailure;
        this._timer = 0;
        this._isStopped = false;
    }

    /** Runs it, now and then again and again. */
    async start() {
        let page = null, failure = null;
        try {
            page = await this._run();
        } catch (error) {
            failure = error.message;
        }
        if (this._isStopped)
            return;
        // Before it is told, as that may be a reason to stop.
        if (this._every) {
            this._timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, Math.round(this._every * 1000), () => {
                this._timer = 0;
                this.start();
                return GLib.SOURCE_REMOVE;
            });
        }
        if (failure === null)
            this._onPage(page);
        else
            this._onFailure(failure);
    }

    /** Ends it, for good. */
    stop() {
        this._isStopped = true;
        if (this._timer)
            GLib.source_remove(this._timer);
        this._timer = 0;
        this._process?.force_exit();
    }

    /**
     * Runs it once.
     *
     * @returns {Promise<string>} the page
     */
    async _run() {
        const launcher = new Gio.SubprocessLauncher({
            flags: Gio.SubprocessFlags.STDOUT_PIPE | Gio.SubprocessFlags.STDERR_PIPE,
        });
        launcher.set_cwd(GLib.path_get_dirname(this._path));
        const process = launcher.spawnv([this._path]);
        this._process = process;
        let isLate = false;
        const timer = GLib.timeout_add_seconds(GLib.PRIORITY_DEFAULT, TIMEOUT_S, () => {
            isLate = true;
            process.force_exit();
            return GLib.SOURCE_CONTINUE;
        });
        try {
            const [page, complaint] = await process.communicate_utf8_async(null, null);
            if (isLate)
                throw new Error(`The program took longer than ${TIMEOUT_S} seconds.`);
            if (!process.get_successful())
                throw new Error(`The program failed. ${complaint.trim().slice(-LONGEST_COMPLAINT)}`.trim());
            if (!page.trim())
                throw new Error('The program printed nothing.');
            return page;
        } finally {
            GLib.source_remove(timer);
            this._process = null;
        }
    }
}
