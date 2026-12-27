import Shell from 'gi://Shell';

/**
 * @returns {boolean} whether the focused app is a terminal, where some keys mean something else
 */
export function isTerminal() {
    const app = Shell.WindowTracker.get_default().focus_app;
    const categories = app?.get_app_info()?.get_categories() ?? '';
    return categories.split(';').includes('TerminalEmulator');
}
