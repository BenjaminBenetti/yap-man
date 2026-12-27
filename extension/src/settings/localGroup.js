import Adw from 'gi://Adw';
import GObject from 'gi://GObject';
import Gtk from 'gi://Gtk';

import {LocalAI} from './localAI.js';

/**
 * @param {number} bytes - a size
 * @returns {string} it as people say it
 */
function gigabytes(bytes) {
    return `${(bytes / 1e9).toFixed(1)} GB`;
}

/**
 * The part of the settings window about doing without a server: a switch, the
 * download that it needs the first time, and a way to get the space back.
 *
 *   off ─► on ─► downloaded? ─ yes ─► on
 *                └ no: download, try ─► on, or off again with what went wrong
 */
export const LocalGroup = GObject.registerClass({
    Properties: {
        // Whether the server is not needed. False while the download goes on.
        'is-on': GObject.ParamSpec.boolean('is-on', null, null, GObject.ParamFlags.READWRITE, false),
    },
}, class YapManLocalGroup extends Adw.PreferencesGroup {
    /**
     * @param {boolean} isOn - whether it is on
     */
    _init(isOn) {
        super._init({
            title: 'Local AI',
            description: 'Turns what you say into text on this computer, so you need no server. It takes about ' +
                '6 GB of memory while you use it, and gives that back after 15 minutes without a word.',
        });
        this.isOn = isOn;
        this._ai = new LocalAI();
        this._switch = new Adw.SwitchRow({title: 'Use Local AI', active: isOn});
        // Messages can hold characters that mean something in markup.
        this._download = new Adw.ActionRow({title: 'Downloading', use_markup: false, visible: false});
        this._bar = new Gtk.ProgressBar({valign: Gtk.Align.CENTER, width_request: 140});
        this._cancel = new Gtk.Button({label: 'Cancel', valign: Gtk.Align.CENTER});
        this._download.add_suffix(this._bar);
        this._download.add_suffix(this._cancel);
        this._files = new Adw.ActionRow({title: 'Downloaded models', visible: false});
        this._delete = new Gtk.Button({label: 'Delete', valign: Gtk.Align.CENTER});
        this._files.add_suffix(this._delete);
        for (const row of [this._switch, this._download, this._files])
            this.add(row);

        this._switch.connect('notify::active', () => this._change());
        this._cancel.connect('clicked', () => this._stop(''));
        this._delete.connect('clicked', () => this._remove());
        this.connect('unrealize', () => this._ai.cancel());
        this._showStatus();
    }

    /** Does what the switch says, if that is not how it is already. */
    async _change() {
        const isOn = this._switch.active;
        if (isOn === this.isOn || this._download.visible)
            return;
        try {
            if (isOn && !(await this._ai.loadStatus()).installed)
                await this._install();
            else
                await this._ai.turn(isOn);
        } catch (error) {
            this._stop(error.message);
            return;
        }
        this._download.visible = false;
        this.isOn = isOn;
        await this._showStatus();
    }

    /** Downloads the models, and shows how far that is. */
    async _install() {
        this._download.visible = true;
        this._switch.subtitle = 'Until it is there, everything stays as it was. Keep this window open.';
        await this._ai.install((done, total) => {
            const isDone = done === undefined;
            this._download.title = isDone ? 'Trying it' : 'Downloading';
            this._download.subtitle = isDone ? 'This can take a minute.' : `${gigabytes(done)} of ${gigabytes(total)}`;
            this._bar.fraction = isDone ? 1 : done / total;
        });
    }

    /**
     * Puts the switch back.
     *
     * @param {string} problem - why; empty if the user wanted it
     */
    _stop(problem) {
        this._ai.cancel();
        this._download.visible = false;
        this._switch.active = this.isOn;
        this._showStatus(problem);
    }

    /** Deletes the models. */
    async _remove() {
        this._delete.sensitive = false;
        let problem = '';
        try {
            await this._ai.remove();
        } catch (error) {
            problem = error.message;
        }
        this._delete.sensitive = true;
        await this._showStatus(problem);
    }

    /**
     * Shows how things are.
     *
     * @param {string} [problem] - what went wrong, to show instead
     */
    async _showStatus(problem = '') {
        const {installed, total, missing, card} = await this._ai.loadStatus();
        if (this._download.visible)
            return;
        this._files.visible = installed && !this.isOn;
        this._files.subtitle = gigabytes(total);
        if (problem)
            this._switch.subtitle = problem.charAt(0).toUpperCase() + problem.slice(1);
        else if (!installed)
            this._switch.subtitle = `The first time, this downloads ${gigabytes(missing)}.`;
        else if (card)
            this._switch.subtitle = 'Uses your graphics card.';
        else
            this._switch.subtitle = 'Uses the processor, because there is no graphics card that it can use. Tidying up takes a few seconds.';
    }
});
