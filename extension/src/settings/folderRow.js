import Adw from 'gi://Adw';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

/** A row about a folder in the home folder, with a button that opens it. */
export const FolderRow = GObject.registerClass(
class YapManFolderRow extends Adw.ActionRow {
    /**
     * @param {string} path - the folder, from the home folder
     * @param {object} looks - properties of the row, such as its title
     */
    _init(path, looks) {
        super._init(looks);
        const button = new Gtk.Button({label: 'Open folder', valign: Gtk.Align.CENTER});
        button.connect('clicked', () => {
            const folder = GLib.build_filenamev([GLib.get_home_dir(), path]);
            // It is made the first time that the agent runs, which may be still to come.
            GLib.mkdir_with_parents(folder, 0o750);
            new Gtk.FileLauncher({file: Gio.File.new_for_path(folder)}).launch(this.get_root(), null, null);
        });
        this.add_suffix(button);
    }
});
