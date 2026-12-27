import Adw from 'gi://Adw';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

/** What yap-man calls the devices that are no graphics card; see internal/local/device.go. */
const AUTOMATIC = '';
const PROCESSOR = 'processor';

/**
 * @param {string} card - the name of a graphics card
 * @returns {string} it as people say it
 */
function nameOf(card) {
    return `GPU: ${card.replace(/\((R|TM|C)\)/gi, '')}`;
}

/**
 * Lists the choices of a row with their whole names. The list that comes with a
 * row cuts them off, and cards can differ only at the end.
 *
 * @param {Adw.ComboRow} row - whose choices they are
 * @returns {Gtk.ListItemFactory} what makes the entries of its list
 */
function listWhole(row) {
    const factory = new Gtk.SignalListItemFactory();
    const showMark = item => {
        item.child.get_last_child().opacity = item.item === row.selected_item ? 1 : 0;
    };
    const watched = new Map();
    factory.connect('setup', (_factory, item) => {
        item.child = new Gtk.Box({spacing: 12});
        item.child.append(new Gtk.Label({xalign: 0, hexpand: true}));
        item.child.append(new Gtk.Image({icon_name: 'object-select-symbolic'}));
    });
    factory.connect('bind', (_factory, item) => {
        item.child.get_first_child().label = item.item.string;
        watched.set(item, row.connect('notify::selected-item', () => showMark(item)));
        showMark(item);
    });
    factory.connect('unbind', (_factory, item) => {
        row.disconnect(watched.get(item));
        watched.delete(item);
    });
    return factory;
}

/** The choice of what the models run on: a graphics card, or the processor. */
export const DeviceRow = GObject.registerClass({
    // The user chose another one, which is in chosen.
    Signals: {'choose': {}},
}, class YapManDeviceRow extends Adw.ComboRow {
    /**
     * @param {string} device - what is chosen so far
     */
    _init(device) {
        super._init({title: 'Run on', use_subtitle: true});
        this.list_factory = listWhole(this);
        this._device = device;
        this._devices = [];
        this.offer([]);
        this.connect('notify::selected', () => {
            const chosen = this._devices[this.selected];
            if (chosen === undefined || chosen === this._device)
                return;
            this._device = chosen;
            this.emit('choose');
        });
    }

    /** @returns {string} what is chosen; empty to leave it to yap-man */
    get chosen() {
        return this._device;
    }

    /**
     * @returns {boolean} whether it is the processor, even if there is a graphics card
     */
    get isProcessor() {
        return this._device === PROCESSOR;
    }

    /**
     * Shows a choice without telling anyone.
     *
     * @param {string} device - what is chosen
     */
    showChosen(device) {
        this._device = device;
        this.selected = this._devices.indexOf(device);
    }

    /**
     * @param {string[]} cards - the names of the graphics cards that there are
     */
    offer(cards) {
        const names = new Map([[AUTOMATIC, 'Automatic'], ...cards.map(card => [card, nameOf(card)]), [PROCESSOR, 'CPU']]);
        // It may only be unplugged. Until it is back, yap-man does as with Automatic.
        if (!names.has(this._device))
            names.set(this._device, `${nameOf(this._device)} (not there now)`);
        // An open list would lose its place.
        if (`${[...names.keys()]}` === `${this._devices}` && this._devices.length)
            return;
        // The new list selects its first entry, which nobody chose.
        this._devices = [];
        this.model = Gtk.StringList.new([...names.values()]);
        this._devices = [...names.keys()];
        this.selected = this._devices.indexOf(this._device);
    }
});
