/**
 * @returns {number} the monitor with the focused window, or else the one with the mouse
 */
export function monitorInUse() {
    // It is -1 for a window that is on no monitor.
    const monitor = global.display.focus_window?.get_monitor() ?? -1;
    return monitor < 0 ? global.display.get_current_monitor() : monitor;
}
