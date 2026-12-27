import Adw from 'gi://Adw';
import Gio from 'gi://Gio';
import GObject from 'gi://GObject';

import {FolderRow} from './folderRow.js';
import {ModelRows} from './modelRows.js';

/** The part of the settings window about the agent that does the work: its model, and what it may use. */
export const ThinkerGroup = GObject.registerClass(
class YapManThinkerGroup extends Adw.PreferencesGroup {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     */
    _init(settings) {
        super._init({
            title: 'Thinking agent',
            description: 'Computer control hands over to it what takes longer: files, commands, code and research. It ' +
                'works in the background, so you can go on talking. A smart model works best here.',
        });
        this._settings = settings;
        this._rows = new ModelRows(settings, 'thinker');
        const shell = new Adw.SwitchRow({
            title: 'Shell', subtitle: 'It can run commands. Counts from the next thing you say.',
        });
        settings.bind('agent-shell', shell, 'active', Gio.SettingsBindFlags.DEFAULT);
        const skills = new FolderRow('yap/skills', {
            title: 'Skills', subtitle: 'A folder with a SKILL.md for each. Counts when you turn computer control on.',
        });
        const servers = new FolderRow('yap/mcp', {
            title: 'MCP servers', subtitle: 'A .json file with "mcpServers" for each. Counts when you turn computer control on.',
        });
        for (const row of [...this._rows.all, shell, skills, servers])
            this.add(row);
    }

    /**
     * @param {object[]} models - the models of the account
     */
    offer(models) {
        this._rows.offer(models, this._settings.get_string('agent-model'));
    }
});
