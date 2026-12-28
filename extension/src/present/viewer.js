/**
 * Shows HTML pages, each in a window without a frame. Run by the extension with gjs,
 * as GNOME Shell itself cannot show a page. JSON lines, both ways:
 *
 *   {command: show, id, isNote, page, room, colors}  ─►  {event: shown, id, width, height, isCut}
 *   {command: fit, id, room}                             {event: failed, id, message}
 *   {command: color, id, colors}                         {event: link, id, uri}
 *   {command: hide, id}                                  {event: click, id}
 *                                                        {event: close, id}
 *
 * A page is {html}, or {program, every} for a program that prints it. The room for it is {width,
 * maxHeight}, and also height for a sheet that has a size of its own, and isFull for one that is
 * all of the monitor. The colors are those of the theme, see theme/colors.js.
 */
import Gdk from 'gi://Gdk?version=4.0';
import Gio from 'gi://Gio';
import GioUnix from 'gi://GioUnix';
import GLib from 'gi://GLib';
import Gtk from 'gi://Gtk?version=4.0';
import WebKit from 'gi://WebKit?version=6.0';

import {dress, recolor, SCRIPT} from './page.js';
import {PageProgram} from './pageProgram.js';

// Pictures with file:// addresses only show in a page that is from a file itself.
// Even then the page cannot read them, or any other file.
const ADDRESS = 'file:///yap-man/page';

// Before the page has said how high it is.
const FIRST_HEIGHT = 420;

const HAS_SCRIPT = /<script\b/i;

// How often in a row a program may fail before its page counts as out of date.
const FAILURES = 2;

// The corners are as round as those of the plate; see stylesheet.css.
const WINDOW_STYLE = `
    window, .page { background: transparent; box-shadow: none; }
    .page { border-radius: 5px; }
`;

/** One window with one page. */
class Page {
    /**
     * @param {string} id - what the extension calls it; it knows the window by it
     * @param {boolean} isNote - whether it is as narrow as what is in it, and not a sheet
     * @param {Function} report - called with each event
     */
    constructor(id, isNote, report) {
        this._isNote = isNote;
        this._report = event => report({...event, id});
        this._window = new Gtk.Window({title: id, decorated: false, resizable: false});
        this._view = new WebKit.WebView({
            network_session: WebKit.NetworkSession.new_ephemeral(),
            user_content_manager: this._createContent(),
            settings: new WebKit.Settings({
                enable_developer_extras: false,
                allow_file_access_from_file_urls: false,
                allow_universal_access_from_file_urls: false,
            }),
            css_classes: ['page'],
            overflow: Gtk.Overflow.HIDDEN,
        });
        this._view.set_background_color(new Gdk.RGBA({red: 0, green: 0, blue: 0, alpha: 0}));
        this._view.connect('decide-policy', (_view, decision, type) => this._decide(decision, type));
        this._view.connect('context-menu', () => true);
        this._view.connect('load-changed', (_view, event) => {
            if (event === WebKit.LoadEvent.COMMITTED)
                this._isLoading = false;
        });
        this._window.set_child(this._view);
    }

    /**
     * @param {object} page - what to show: html, or program and every
     * @param {object} room - how large it may be, see above
     * @param {object} colors - those of the theme
     */
    show({html, program, every}, room, colors) {
        this._program?.stop();
        this._program = null;
        this._failures = 0;
        this._html = null;
        this._room = room;
        this._colors = colors;
        this._isNew = true;
        if (!program) {
            this._load(html);
            return;
        }
        this._program = new PageProgram(program, every, {
            onPage: printed => this._refresh(printed),
            onFailure: message => this._doubt(message),
        });
        this._program.start();
    }

    /**
     * Gives the page that is there another size.
     *
     * @param {object} room - how large it may be, see above
     */
    fit(room) {
        this._room = room;
        this._isNew = true;
        if (this._html === null)
            return;
        this._resize(room.width, room.height ?? this._window.default_height);
        this._run(`document.documentElement.className = ${JSON.stringify(['sheet', ...this._classes].join(' '))};
            yapMan.report();`);
    }

    /**
     * Gives the page that is there other colors.
     *
     * @param {object} colors - those of the theme
     */
    color(colors) {
        this._colors = colors;
        if (this._html === null)
            return;
        if (this._isLoading)
            this._load(this._html);
        else
            this._run(recolor(colors));
    }

    /** Closes the window. */
    destroy() {
        this._program?.stop();
        this._window.destroy();
    }

    /**
     * @returns {string[]} what the style has to know about the room, see sheetStyle.js
     */
    get _classes() {
        const {height, isFull} = this._room;
        return [height && 'fills', isFull && 'full'].filter(Boolean);
    }

    /**
     * Loads a page.
     *
     * @param {string} html - the page
     */
    _load(html) {
        const {width, height, maxHeight} = this._room;
        // Until then, it is the page before that says how large it is.
        this._isLoading = true;
        const before = this._window.visible ? this._window.default_height : FIRST_HEIGHT;
        this._resize(width, height ?? Math.min(before, maxHeight));
        this._html = html;
        this._view.load_html(dress(html, this._isNote, this._colors, this._classes), ADDRESS);
        // The page is only laid out in a window that is there.
        this._window.set_visible(true);
    }

    /**
     * Shows the next page of a program, if it is not the same as before.
     *
     * @param {string} html - the page
     */
    _refresh(html) {
        if (this._failures >= FAILURES)
            this._run('yapMan.setOld(false)');
        this._failures = 0;
        if (html === this._html)
            return;
        // Scripts only run in a page that is loaded.
        if (this._html === null || this._isLoading || [html, this._html].some(each => HAS_SCRIPT.test(each))) {
            this._load(html);
            return;
        }
        this._html = html;
        this._run(`yapMan.update(${JSON.stringify(dress(html, this._isNote, this._colors))})`);
    }

    /**
     * Has the page say that it is out of date, if that goes on.
     *
     * @param {string} message - why there is no other
     */
    _doubt(message) {
        if (this._html === null)
            this._report({event: 'failed', message});
        else if (++this._failures === FAILURES)
            this._run('yapMan.setOld(true)');
    }

    /**
     * @param {string} script - what to run in the page
     */
    _run(script) {
        this._view.evaluate_javascript(script, -1, null, null, null, null);
    }

    /**
     * @returns {WebKit.UserContentManager} what is added to each page
     */
    _createContent() {
        const content = new WebKit.UserContentManager();
        content.add_script(new WebKit.UserScript(SCRIPT,
            WebKit.UserContentInjectedFrames.TOP_FRAME, WebKit.UserScriptInjectionTime.END, null, null));
        content.register_script_message_handler('page', null);
        content.connect('script-message-received::page', (_content, value) => {
            const {isClick, isClose, isDrag, width, height} = JSON.parse(value.to_string());
            if (isDrag)
                this._drag();
            else if (isClick || isClose)
                this._report({event: isClose ? 'close' : 'click'});
            else
                this._fit(width, height);
        });
        return content;
    }

    /** Has the window go along with the mouse until the button is up. GNOME does that. */
    _drag() {
        const pointer = this._window.get_display().get_default_seat().get_pointer();
        this._window.get_surface().begin_move(pointer, Gdk.BUTTON_PRIMARY, 0, 0, Gdk.CURRENT_TIME);
    }

    /**
     * Makes the window as large as the page.
     *
     * @param {number} width - of what is in the page
     * @param {number} height - see width
     */
    _fit(width, height) {
        if (this._isLoading || !(width > 0 && height > 0))
            return;
        const room = this._room;
        const size = {
            width: this._isNote ? Math.min(Math.ceil(width), room.width) : room.width,
            height: room.height ?? Math.min(Math.ceil(height), room.maxHeight),
        };
        this._resize(size.width, size.height);
        if (this._isNew)
            this._report({event: 'shown', ...size, isCut: height > room.maxHeight + 1});
        this._isNew = false;
    }

    /**
     * @param {number} width - of the window
     * @param {number} height - see width
     */
    _resize(width, height) {
        this._view.set_size_request(width, height);
        this._window.set_default_size(width, height);
    }

    /**
     * Has links open in the browser, and not here.
     *
     * @param {WebKit.PolicyDecision} decision - where to say yes or no
     * @param {WebKit.PolicyDecisionType} type - what it is about
     * @returns {boolean} whether it was decided
     */
    _decide(decision, type) {
        if (type === WebKit.PolicyDecisionType.RESPONSE)
            return false;
        const action = decision.get_navigation_action();
        const uri = action.get_request().get_uri();
        const isHere = uri === ADDRESS || uri.startsWith(`${ADDRESS}#`);
        const isInFrame = action.get_navigation_type() !== WebKit.NavigationType.LINK_CLICKED &&
            !action.is_user_gesture();
        if (type === WebKit.PolicyDecisionType.NAVIGATION_ACTION && (isHere || isInFrame))
            return false;
        decision.ignore();
        this._report({event: 'link', uri});
        return true;
    }
}

/** All pages. */
class Viewer {
    /**
     * @param {Function} report - called with each event
     */
    constructor(report) {
        this._report = report;
        this._pages = new Map();
    }

    /**
     * @param {object} command - show, fit, color or hide
     */
    carryOut({command, id, isNote, page, room, colors}) {
        switch (command) {
        case 'show':
            if (!this._pages.has(id))
                this._pages.set(id, new Page(id, Boolean(isNote), this._report));
            this._pages.get(id).show(page, room, colors);
            break;
        case 'fit':
            this._pages.get(id)?.fit(room);
            break;
        case 'color':
            this._pages.get(id)?.color(colors);
            break;
        case 'hide':
            this._pages.get(id)?.destroy();
            this._pages.delete(id);
            break;
        }
    }
}

/**
 * Carries out each command from the extension, until there are no more.
 *
 * @param {Viewer} viewer - what carries them out
 * @param {GLib.MainLoop} loop - ends with them
 */
async function readCommands(viewer, loop) {
    Gio._promisify(Gio.DataInputStream.prototype, 'read_line_async', 'read_line_finish_utf8');
    const input = new Gio.DataInputStream({base_stream: new GioUnix.InputStream({fd: 0, close_fd: false})});
    for (;;) {
        const [line] = await input.read_line_async(GLib.PRIORITY_DEFAULT, null);
        if (line === null)
            break;
        viewer.carryOut(JSON.parse(line));
    }
    loop.quit();
}

GLib.set_prgname('yap-man-present');
Gtk.init();
const provider = new Gtk.CssProvider();
provider.load_from_string(WINDOW_STYLE);
Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(), provider,
    Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION);
const loop = new GLib.MainLoop(null, false);
readCommands(new Viewer(event => print(JSON.stringify(event))), loop).catch(error => {
    logError(error);
    loop.quit();
});
loop.run();
