import Meta from 'gi://Meta';

/**
 * @returns {Meta.Window|undefined} the window of an app that had the keyboard last, or has it now;
 *     the panels do not count
 */
export function lastWindow() {
    const workspace = global.workspace_manager.get_active_workspace();
    return global.display.get_tab_list(Meta.TabList.NORMAL_ALL, workspace)
        .find(window => !window.skip_taskbar && !window.minimized);
}
