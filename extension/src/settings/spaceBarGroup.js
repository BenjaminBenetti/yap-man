import Adw from 'gi://Adw';
import Gio from 'gi://Gio';
import GObject from 'gi://GObject';

/** The part of the settings window about holding the space bar. */
export const SpaceBarGroup = GObject.registerClass(
class YapManSpaceBarGroup extends Adw.PreferencesGroup {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     */
    _init(settings) {
        super._init({title: 'Space bar'});
        const hold = new Adw.SwitchRow({title: 'Hold space to talk'});
        const spaces = Adw.SpinRow.new_with_range(1, 20, 1);
        spaces.set({
            title: 'Spaces before it listens',
            subtitle: 'How many spaces holding the key types first. They are taken back.',
        });
        const echo = new Adw.SwitchRow({
            title: 'Echo cancellation',
            subtitle: 'Leaves out videos and music, so there is no need to pause them.',
        });
        this.add(hold);
        this.add(spaces);
        this.add(echo);
        settings.bind('hold-to-talk', hold, 'active', Gio.SettingsBindFlags.DEFAULT);
        settings.bind('hold-to-talk', spaces, 'sensitive', Gio.SettingsBindFlags.GET);
        settings.bind('hold-to-talk', echo, 'sensitive', Gio.SettingsBindFlags.GET);
        settings.bind('hold-spaces', spaces, 'value', Gio.SettingsBindFlags.DEFAULT);
        settings.bind('cancel-echo-hold', echo, 'active', Gio.SettingsBindFlags.DEFAULT);
    }
});
