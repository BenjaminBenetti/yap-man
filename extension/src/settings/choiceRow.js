import Adw from 'gi://Adw';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

/** A setting with a list of values to choose from, which can change. */
export const ChoiceRow = GObject.registerClass({
    Signals: {
        // One of the choices is on now. Unlike notify::selected, this is not said
        // while the list is being replaced, when an entry is on that nobody chose.
        'chosen': {},
    },
}, class YapManChoiceRow extends Adw.ComboRow {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     * @param {string} key - the text setting that is chosen
     * @param {object} looks - properties of the row, such as its title
     */
    _init(settings, key, looks) {
        super._init({...looks, sensitive: false});
        this._settings = settings;
        this._key = key;
        this._choices = [];
        this.connect('notify::selected', () => {
            const chosen = this._choices[this.selected];
            if (!chosen)
                return;
            settings.set_string(key, chosen.id);
            this.emit('chosen');
        });
    }

    /**
     * @param {{id: string, name: string}[]} choices - what there is
     * @param {string} [fallback] - the ID to choose if the one from before is not there; the
     *     first one if left out
     */
    offer(choices, fallback) {
        const find = id => choices.findIndex(choice => choice.id === id);
        const chosen = Math.max([this._settings.get_string(this._key), fallback].map(find).find(at => at >= 0) ?? 0, 0);
        // The new list selects its first entry, which nobody chose.
        this._choices = [];
        this.model = Gtk.StringList.new(choices.map(choice => choice.name));
        this._choices = choices;
        this.selected = chosen;
        if (choices.length)
            this._settings.set_string(this._key, choices[chosen].id);
        this.sensitive = choices.length > 0;
    }
});
