import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Meta from 'gi://Meta';

import {ProgramProcess} from '../engine/programProcess.js';
import {isLight} from '../glass/brightness.js';
import {Panel} from './panel.js';

// How long a page may take to show.
const TIMEOUT_MS = 12000;

const LINKS = /^(https?|mailto):/i;

/**
 * Pages on glass, on top of the apps:
 *
 *   show ─► viewer.js, in a process of its own ─► a window ─► Panel
 *
 * A window and the size of its page come in any order; the panel is ready with both.
 */
export class Panels {
    /**
     * @param {string} viewer - path of viewer.js
     * @param {object} look - how the glass looks, see Panel; the radius is as in viewer.js
     */
    constructor(viewer, look) {
        this._viewer = viewer;
        this._look = look;
        this._entries = new Map();
        this._process = new ProgramProcess(() => this._launch(), event => this._handle(event));
        global.display.connectObject('window-created', (_display, window) => this._greet(window), this);
    }

    /**
     * Loads a page. It stays hidden until appear is called.
     *
     * @param {string} id - what to call it; a page with the same one is replaced
     * @param {object} what - what to show, see viewer.js: page, room and isNote
     * @param {object} options - what to do with it
     * @param {Function} options.getPlace - returns where to put it, see Panel
     * @param {Function} [options.onResize] - called with its width and height when they change
     * @param {boolean} [options.isLasting] - whether it is still there after a click on a link in it
     * @param {Function} [options.onClick] - called for a click on nothing in particular
     * @param {Function} options.onClose - called when it is gone and hide was not called
     * @returns {Promise<{width: number, height: number, isCut: boolean}>} how large it is
     */
    show(id, what, options) {
        const entry = {...options, panel: this._entries.get(id)?.panel ?? null};
        this._entries.get(id)?.settle(new Error('Something else was shown instead.'));
        this._entries.set(id, entry);
        return this._ask(entry, {command: 'show', id, ...what});
    }

    /**
     * Gives a page that is there another size.
     *
     * @param {string} id - which one
     * @param {object} room - how large it may be, see viewer.js
     * @returns {Promise<{width: number, height: number, isCut: boolean}>} how large it is
     */
    fit(id, room) {
        const entry = this._entries.get(id);
        entry.settle(new Error('It got another size meanwhile.'));
        return this._ask(entry, {command: 'fit', id, room});
    }

    /**
     * Has the viewer do something with a page, and waits until that is to be seen.
     *
     * @param {object} entry - the page
     * @param {object} command - what to do
     * @returns {Promise<{width: number, height: number, isCut: boolean}>} how large it is then
     */
    _ask(entry, command) {
        return new Promise((resolve, reject) => {
            entry.size = null;
            const timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, TIMEOUT_MS, () => {
                entry.settle(new Error('The page did not show in time.'));
                return GLib.SOURCE_REMOVE;
            });
            entry.settle = error => {
                entry.settle = () => {};
                GLib.source_remove(timer);
                if (error)
                    reject(error);
                else
                    resolve(entry.size);
            };
            this._process.send(command);
        });
    }

    /**
     * @param {string} id - which one
     * @returns {Panel|undefined} its panel, if it is there
     */
    get(id) {
        return this._entries.get(id)?.panel ?? undefined;
    }

    /**
     * Makes a panel and its page light where it is light behind them.
     *
     * @param {string} id - which one
     * @param {object} area - where it goes: x, y, width, height
     */
    async suit(id, area) {
        const light = await isLight(area, null, false);
        this.get(id)?.setLight(light);
        if (this._entries.has(id))
            this._process.send({command: 'suit', id, isLight: light});
    }

    /**
     * @param {string} id - which one to close
     */
    hide(id) {
        const entry = this._entries.get(id);
        if (!entry)
            return;
        this._entries.delete(id);
        this._process.send({command: 'hide', id});
        entry.panel?.destroy();
        entry.settle(new Error('It was closed before it showed.'));
    }

    /** Closes all of them, and the program that shows them. */
    stop() {
        [...this._entries.keys()].forEach(id => this.hide(id));
        this._process.stop();
    }

    /** Stops everything. */
    destroy() {
        this.stop();
        global.display.disconnectObject(this);
    }

    /**
     * Starts the viewer in a way that GNOME knows its windows.
     *
     * @returns {Gio.Subprocess} the viewer
     */
    _launch() {
        const launcher = new Gio.SubprocessLauncher({
            flags: Gio.SubprocessFlags.STDIN_PIPE | Gio.SubprocessFlags.STDOUT_PIPE,
        });
        this._client = Meta.WaylandClient.new_subprocess(global.context, launcher, ['gjs', '-m', this._viewer]);
        return this._client.get_subprocess();
    }

    /**
     * Waits for a window of the viewer to say which one it is.
     *
     * @param {Meta.Window} window - a new window of any app
     */
    _greet(window) {
        if (!this._client?.owns_window(window))
            return;
        if (this._entries.has(window.title))
            this._adopt(window);
        else
            window.connectObject('notify::title', () => this._adopt(window), this);
    }

    /**
     * Makes a window the panel that it is for.
     *
     * @param {Meta.Window} window - a window of the viewer, with its title
     */
    _adopt(window) {
        const id = window.title;
        const entry = this._entries.get(id);
        if (!entry || entry.panel?.isOf(window))
            return;
        window.disconnectObject(this);
        entry.panel?.destroy();
        entry.panel = new Panel(window, this._look, {
            getPlace: () => this._entries.get(id)?.getPlace() ?? {x: 0, y: 0},
            onResize: size => this._entries.get(id)?.onResize?.(size),
        });
        window.connectObject('unmanaging', () => {
            if (this.get(id)?.isOf(window))
                this._lose(id);
        }, this);
        this._check(entry);
    }

    /**
     * @param {object} event - an event from the viewer
     */
    _handle({event, id, uri, message, ...size}) {
        const entry = this._entries.get(id);
        switch (event) {
        case 'shown':
            if (entry) {
                entry.size = size;
                this._check(entry);
            }
            break;
        case 'failed':
            entry?.settle(new Error(message));
            break;
        case 'click':
            entry?.onClick?.();
            break;
        case 'close':
            this._lose(id);
            break;
        case 'link':
            this._follow(id, uri);
            break;
        case 'error':
        case 'ended':
            for (const [each, {settle}] of [...this._entries]) {
                settle(new Error('Pages cannot be shown on this computer. They need WebKitGTK 6.0.'));
                this._lose(each);
            }
            break;
        }
    }

    /**
     * @param {object} entry - a page that may be ready
     */
    _check(entry) {
        if (entry.panel && entry.size)
            entry.settle();
    }

    /**
     * @param {string} id - a page that went away by itself, or has to
     */
    _lose(id) {
        const entry = this._entries.get(id);
        this.hide(id);
        entry?.onClose?.();
    }

    /**
     * Opens a link in the browser. That would be behind the page, unless it is one that lasts:
     * that one is out of the way already.
     *
     * @param {string} id - the page
     * @param {string} uri - where to
     */
    _follow(id, uri) {
        if (!LINKS.test(uri))
            return;
        if (!this._entries.get(id)?.isLasting)
            this._lose(id);
        Gio.AppInfo.launch_default_for_uri(uri, global.create_app_launch_context(0, -1));
    }
}
