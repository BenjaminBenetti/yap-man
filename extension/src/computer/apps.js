import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Meta from 'gi://Meta';
import Shell from 'gi://Shell';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

// How many windows are worth listing.
const MOST_WINDOWS = 15;

/**
 * @returns {Meta.Window[]} the windows that people see as such, the last used first; not our panels
 */
function windows() {
    return global.display.get_tab_list(Meta.TabList.NORMAL_ALL, null).filter(window => !window.skip_taskbar);
}

/**
 * @returns {string} the open windows, in words
 */
export function describeWindows() {
    const tracker = Shell.WindowTracker.get_default();
    const lines = windows().slice(0, MOST_WINDOWS).map(window => {
        const notes = [
            window.has_focus() && 'focused',
            window.minimized && 'minimized',
            !window.located_on_workspace(global.workspace_manager.get_active_workspace()) && 'on another workspace',
            global.display.get_n_monitors() > 1 && `monitor ${window.get_monitor() + 1}`,
        ].filter(Boolean);
        const app = tracker.get_window_app(window)?.get_name() ?? 'unknown app';
        return `- "${window.get_title() ?? ''}" of ${app}${notes.length ? ` (${notes.join(', ')})` : ''}`;
    });
    return lines.length ? `Windows, last used first:\n${lines.join('\n')}` : 'No windows are open.';
}

/**
 * Brings a window to the front.
 *
 * @param {string} title - part of its title
 */
export function focusWindow(title) {
    const wanted = title.toLowerCase();
    const window = windows().find(other => other.get_title()?.toLowerCase().includes(wanted));
    if (!window)
        throw new Error(`No window has "${title}" in its title.`);
    Main.activateWindow(window);
}

/**
 * Starts an app or brings it to the front, or opens an address or a file with
 * the app that is meant for it.
 *
 * @param {string} name - an app's name, a web address or a file's path
 * @returns {Shell.App|null} the app that comes to the front, if it is known
 */
export function open(name) {
    Main.overview.hide();
    const address = /^([a-z][a-z0-9+.-]*:\/\/|mailto:)\S/i.test(name) ? name : fileAddress(name);
    if (address)
        return openAddress(address);
    const app = findApp(name);
    if (app) {
        app.activate();
        return app;
    }
    if (/^(localhost|\d+\.\d+\.\d+\.\d+)(:\d+)?([/?#]\S*)?$/.test(name))
        return openAddress(`http://${name}`);
    if (/^[\w-]+(\.[\w-]+)+(:\d+)?([/?#]\S*)?$/.test(name))
        return openAddress(`https://${name}`);
    throw new Error(`There is no app called "${name}".`);
}

/**
 * @param {string} name - what may be a path
 * @returns {string|null} the address of that file
 */
function fileAddress(name) {
    if (!/^(~?\/|~$)/.test(name))
        return null;
    const path = name.replace(/^~/, GLib.get_home_dir());
    const file = Gio.File.new_for_path(path);
    if (!file.query_exists(null))
        throw new Error(`There is no file ${path}.`);
    return file.get_uri();
}

/**
 * @param {string} address - what to open
 * @returns {Shell.App|null} the app that opens it
 */
function openAddress(address) {
    const file = Gio.File.new_for_uri(address);
    const info = address.startsWith('file:')
        ? file.query_default_handler(null)
        : Gio.AppInfo.get_default_for_uri_scheme(GLib.uri_parse_scheme(address));
    if (!info)
        throw new Error(`No app opens ${address}.`);
    info.launch_uris([address], global.create_app_launch_context(0, -1));
    return Shell.AppSystem.get_default().lookup_app(info.get_id());
}

/**
 * @param {string} name - what someone calls an app
 * @returns {Shell.App|null} the app that is most likely meant
 */
function findApp(name) {
    const system = Shell.AppSystem.get_default();
    const wanted = name.toLowerCase();
    const isWanted = app => app.get_name().toLowerCase() === wanted;
    const exact = system.lookup_app(name) ?? system.lookup_app(`${name}.desktop`) ?? system.get_running().find(isWanted);
    if (exact)
        return exact;
    const found = Shell.AppSystem.search(name).flat()
        .map(id => system.lookup_app(id))
        .filter(app => app?.get_app_info()?.should_show());
    return found.find(isWanted) ?? found[0] ?? null;
}
