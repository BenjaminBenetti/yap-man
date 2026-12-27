/**
 * Shows HTML pages, each in a window without a frame. Run by the extension with gjs,
 * as GNOME Shell itself cannot show a page. JSON lines, both ways:
 *
 *   {command: show, id, html, isNote, width, maxHeight}  ─►  {event: shown, id, width, height, isCut}
 *   {command: suit, id, isLight}                             {event: link, id, uri}
 *   {command: hide, id}                                      {event: click, id}
 */
import Gdk from 'gi://Gdk?version=4.0';
import Gio from 'gi://Gio';
import GioUnix from 'gi://GioUnix';
import GLib from 'gi://GLib';
import Gtk from 'gi://Gtk?version=4.0';
import WebKit from 'gi://WebKit?version=6.0';

import {dress, REPORT} from './page.js';

// Pictures with file:// addresses only show in a page that is from a file itself.
// Even then the page cannot read them, or any other file.
const ADDRESS = 'file:///yap-man/page';

// Before the page has said how high it is.
const FIRST_HEIGHT = 420;

// The corners are as round as those of the glass; see presenter.js and annotator.js.
const WINDOW_STYLE = `
    window, .sheet, .note { background: transparent; box-shadow: none; }
    .sheet { border-radius: 5px; }
    .note { border-radius: 20px; }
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
            css_classes: [isNote ? 'note' : 'sheet'],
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
     * @param {object} page - what to show: html, and the most room there is: width and maxHeight
     */
    show({html, width, maxHeight}) {
        this._width = width;
        this._maxHeight = maxHeight;
        this._isNew = true;
        // Until then, it is the page before that says how large it is.
        this._isLoading = true;
        this._resize(width, Math.min(FIRST_HEIGHT, maxHeight));
        this._view.load_html(dress(html, this._isNote), ADDRESS);
        // The page is only laid out in a window that is there.
        this._window.set_visible(true);
    }

    /**
     * @param {boolean} isLight - whether it is on light glass, for black text
     */
    suit(isLight) {
        this._view.evaluate_javascript(`document.documentElement.classList.toggle('light', ${Boolean(isLight)})`,
            -1, null, null, null, null);
    }

    /** Closes the window. */
    destroy() {
        this._window.destroy();
    }

    /**
     * @returns {WebKit.UserContentManager} what is added to each page
     */
    _createContent() {
        const content = new WebKit.UserContentManager();
        content.add_script(new WebKit.UserScript(REPORT,
            WebKit.UserContentInjectedFrames.TOP_FRAME, WebKit.UserScriptInjectionTime.END, null, null));
        content.register_script_message_handler('page', null);
        content.connect('script-message-received::page', (_content, value) => {
            const {isClick, width, height} = JSON.parse(value.to_string());
            if (isClick)
                this._report({event: 'click'});
            else
                this._fit(width, height);
        });
        return content;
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
        const size = {
            width: this._isNote ? Math.min(Math.ceil(width), this._width) : this._width,
            height: Math.min(Math.ceil(height), this._maxHeight),
        };
        this._resize(size.width, size.height);
        if (this._isNew)
            this._report({event: 'shown', ...size, isCut: height > this._maxHeight + 1});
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
     * @param {object} command - show, suit or hide
     */
    carryOut({command, id, isNote, isLight, ...page}) {
        if (command === 'hide') {
            this._pages.get(id)?.destroy();
            this._pages.delete(id);
            return;
        }
        if (command === 'suit') {
            this._pages.get(id)?.suit(isLight);
            return;
        }
        if (!this._pages.has(id))
            this._pages.set(id, new Page(id, Boolean(isNote), this._report));
        this._pages.get(id).show(page);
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
