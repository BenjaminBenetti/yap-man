import Adw from 'gi://Adw';
import Gio from 'gi://Gio';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

const WIDTH = 230;

/** Room for the name of the last mark, which is wider than the end of the slider. */
const MARGIN = 12;

/** What to call some of the paces. */
const MARKS = [[0.4, 'Quick'], [1, 'Usual'], [2, 'Relaxed']];

/**
 * Leaves scrolling to the window. Or going through the settings would change this one.
 *
 * @param {Gtk.Widget} widget - what would scroll otherwise
 */
function ignoreScrolling(widget) {
    const controllers = widget.observe_controllers();
    for (let i = 0; i < controllers.get_n_items(); i++) {
        const controller = controllers.get_item(i);
        if (controller instanceof Gtk.EventControllerScroll)
            controller.propagation_phase = Gtk.PropagationPhase.NONE;
    }
}

/** The part of the settings window about listening without a key being held. */
export const ListeningGroup = GObject.registerClass(
class YapManListeningGroup extends Adw.PreferencesGroup {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     */
    _init(settings) {
        super._init({title: 'Hands-free and computer control'});
        this._addPace(settings);
        this._addEcho(settings);
    }

    /**
     * Adds when something that was said is submitted.
     *
     * @param {Gio.Settings} settings - the extension's settings
     */
    _addPace(settings) {
        const row = new Adw.ActionRow({
            title: 'Submit delay',
            subtitle: 'How long it waits after you stop talking, in case there is more.',
        });
        const adjustment = new Gtk.Adjustment({lower: 0.4, upper: 2, step_increment: 0.1, page_increment: 0.2});
        const scale = new Gtk.Scale({
            adjustment, digits: 1, round_digits: 1, draw_value: false, width_request: WIDTH, margin_end: MARGIN,
        });
        for (const [pace, name] of MARKS)
            scale.add_mark(pace, Gtk.PositionType.BOTTOM, name);
        ignoreScrolling(scale);
        row.add_suffix(scale);
        this.add(row);
        settings.bind('pace', adjustment, 'value', Gio.SettingsBindFlags.DEFAULT);
    }

    /**
     * Adds whether it listens to what the computer plays.
     *
     * @param {Gio.Settings} settings - the extension's settings
     */
    _addEcho(settings) {
        const row = new Adw.SwitchRow({
            title: 'Echo cancellation',
            subtitle: 'Leaves out videos and music that this computer plays. Off by itself with headphones.',
        });
        this.add(row);
        settings.bind('cancel-echo', row, 'active', Gio.SettingsBindFlags.DEFAULT);
    }
});
