import Clutter from 'gi://Clutter';

/**
 * @returns {Clutter.Actor} all windows and the wallpaper, for glass that is on top of them
 */
export function allWindows() {
    return new Clutter.Clone({source: global.window_group});
}
