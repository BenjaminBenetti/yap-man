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
 * The part of the settings window about doing without a server: a switch, another
 * one for smaller models, the download that they need the first time, and a way to
 * get the space back.
 *
 *   switch ─► downloaded? ─ yes ─► on
 *             └ no: download, try ─► on, or back to how it was with what went wrong
 */
export const LocalGroup = GObject.registerClass({
    Properties: {
        // Whether the server is not needed. False while the download goes on.
        'is-on': GObject.ParamSpec.boolean('is-on', null, null, GObject.ParamFlags.READWRITE, false),
    },
}, class YapManLocalGroup extends Adw.PreferencesGroup {
    /**
     * @param {boolean} isOn - whether it is on
     * @param {boolean} isSmall - whether that is with the smaller models
     */
    _init(isOn, isSmall) {
        super._init({
            title: 'Local AI',
            description: 'Turns what you say into text on this computer, so you need no server. It takes about ' +
                '6 GB of memory while you use it, and gives that back after 15 minutes without a word.',
        });
        this.isOn = isOn;
        this._isSmall = isSmall;
        this._ai = new LocalAI();
        this._switch = new Adw.SwitchRow({title: 'Use Local AI', active: isOn});
        this._size = new Adw.SwitchRow({
            title: 'Smaller models', active: isSmall,
            subtitle: 'For a weaker computer: about 3.5 GB of memory, a few more mistakes.',
        });
        // Messages can hold characters that mean something in markup.
        this._download = new Adw.ActionRow({title: 'Downloading', use_markup: false, visible: false});
        this._bar = new Gtk.ProgressBar({valign: Gtk.Align.CENTER, width_request: 140});
        this._cancel = new Gtk.Button({label: 'Cancel', valign: Gtk.Align.CENTER});
        this._download.add_suffix(this._bar);
        this._download.add_suffix(this._cancel);
        this._files = new Adw.ActionRow({title: 'Downloaded models', visible: false});
        this._delete = new Gtk.Button({label: 'Delete', valign: Gtk.Align.CENTER});
        this._files.add_suffix(this._delete);
        for (const row of [this._switch, this._size, this._download, this._files])
            this.add(row);

        for (const row of [this._switch, this._size])
            row.connect('notify::active', () => this._change());
        this._cancel.connect('clicked', () => this._stop(''));
        this._delete.connect('clicked', () => this._remove());
        this.connect('unrealize', () => this._ai.cancel());
        this._showStatus();
    }

    /** Does what the switches say, if that is not how it is already. */
    async _change() {
        const [isOn, isSmall] = [this._switch.active, this._size.active];
        if (this._isChanging)
            return;
        if (isOn === this.isOn && (isSmall === this._isSmall || !isOn)) {
            await this._showStatus();
            return;
        }
        this._setChanging(true);
        try {
            if (!isOn)
                await this._ai.turnOff();
            else if ((await this._ai.loadStatus(isSmall)).installed)
                await this._ai.turnOn(isSmall);
            else
                await this._install(isSmall);
        } catch (error) {
            this._stop(error.message);
            return;
        }
        this._download.visible = false;
        this.isOn = isOn;
        this._isSmall = isSmall;
        this._setChanging(false);
        await this._showStatus();
    }

    /**
     * @param {boolean} isChanging - whether the switches have to wait for something
     */
    _setChanging(isChanging) {
        this._isChanging = isChanging;
        this._switch.sensitive = !isChanging;
        this._size.sensitive = !isChanging;
    }

    /**
     * Downloads the models, and shows how far that is.
     *
     * @param {boolean} isSmall - whether the smaller ones
     */
    async _install(isSmall) {
        this._download.visible = true;
        this._switch.subtitle = 'Until it is there, everything stays as it was. Keep this window open.';
        await this._ai.install(isSmall, (done, total) => {
            const isDone = done === undefined;
            this._download.title = isDone ? 'Trying it' : 'Downloading';
            this._download.subtitle = isDone ? 'This can take a minute.' : `${gigabytes(done)} of ${gigabytes(total)}`;
            this._bar.fraction = isDone ? 1 : done / total;
        });
    }

    /**
     * Puts the switches back.
     *
     * @param {string} problem - why; empty if the user wanted it
     */
    _stop(problem) {
        this._ai.cancel();
        this._download.visible = false;
        this._switch.active = this.isOn;
        // While it is off, the choice does nothing yet, and may as well stay.
        if (this.isOn)
            this._size.active = this._isSmall;
        this._setChanging(false);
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
        const {installed, missing, used, card} = await this._ai.loadStatus(this._size.active);
        if (this._isChanging)
            return;
        this._files.visible = used > 0 && !this.isOn;
        this._files.subtitle = gigabytes(used);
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
