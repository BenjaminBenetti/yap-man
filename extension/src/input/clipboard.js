import GLib from 'gi://GLib';
import Meta from 'gi://Meta';
import St from 'gi://St';

const {CLIPBOARD, PRIMARY} = St.ClipboardType;

/** What the rest of GNOME calls them. */
const SELECTIONS = new Map([
    [CLIPBOARD, Meta.SelectionType.SELECTION_CLIPBOARD],
    [PRIMARY, Meta.SelectionType.SELECTION_PRIMARY],
]);

// What file managers put there: there is text in it as well, but it means the files.
const FILES = ['text/uri-list', 'x-special/gnome-copied-files'];

/** What was copied last, which is borrowed to pass text from and to apps. */
export class Clipboard {
    /**
     * @param {St.ClipboardType} type - the usual one, or PRIMARY for the text that was
     *     selected last
     */
    constructor(type = CLIPBOARD) {
        this._type = type;
        this._clipboard = St.Clipboard.get_default();
    }

    /**
     * @returns {boolean} whether there is text on it
     */
    get hasText() {
        const types = this._clipboard.get_mimetypes(this._type);
        return types.some(type => type.startsWith('text/plain') || type === 'UTF8_STRING') &&
            !types.some(type => FILES.includes(type));
    }

    /**
     * @returns {Promise<string|null>} the text on it
     */
    read() {
        return new Promise(resolve =>
            this._clipboard.get_text(this._type, (_clipboard, text) => resolve(text)));
    }

    /**
     * @param {string} text - what to put there
     */
    write(text) {
        this._clipboard.set_text(this._type, text);
    }

    /**
     * @returns {Promise<Function>} puts back what is on it now
     */
    remember() {
        const types = this._clipboard.get_mimetypes(this._type);
        if (types.length === 0)
            return Promise.resolve(() => this.write(''));
        if (types.some(type => type.startsWith('text/plain') || type === 'UTF8_STRING'))
            return this.read().then(old => () => this.write(old ?? ''));
        return new Promise(resolve => {
            this._clipboard.get_content(this._type, types[0], (_clipboard, old) => {
                // GNOME frees the old content after this call, and crashes if it is used later.
                const copy = old && GLib.Bytes.new(old.toArray());
                resolve(() => copy && this._clipboard.set_content(this._type, types[0], copy));
            });
        });
    }

    /**
     * Waits until an app puts something on it.
     *
     * @param {number} ms - how long to wait at most
     * @returns {{done: Promise<boolean>, stop: Function}} whether one did, and how to wait no more
     */
    change(ms) {
        const selection = global.display.get_selection();
        let finish;
        const done = new Promise(resolve => (finish = resolve));
        const id = selection.connect('owner-changed', (_selection, type) => {
            if (type === SELECTIONS.get(this._type))
                finish(true);
        });
        const timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, ms, () => {
            finish(false);
            return GLib.SOURCE_CONTINUE;
        });
        return {
            done: done.finally(() => {
                selection.disconnect(id);
                GLib.source_remove(timer);
            }),
            stop: () => finish(false),
        };
    }
}
