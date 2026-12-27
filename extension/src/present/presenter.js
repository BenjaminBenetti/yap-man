import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {monitorInUse} from '../ui/monitorInUse.js';
import {Dismissal} from './dismissal.js';
import {Panels} from './panels.js';

const ID = 'yap-man-sheet';

// The radius is as in viewer.js. What is large is thicker and softer.
const LOOK = {radius: 30, blur: 10, thickness: 52};

const WIDTH = 760;
const NARROWEST = 240;

// How much of the monitor it may take.
const MOST = 0.86;

/** Shows a page that the agent wrote, in the middle of the monitor in use. */
export class Presenter {
    /**
     * @param {string} viewer - path of viewer.js
     * @param {Function} isAgent - tells whether it was the agent that pressed a mouse button, given
     *     the event
     */
    constructor(viewer, isAgent) {
        this._panels = new Panels(viewer, LOOK);
        this._dismissal = new Dismissal(
            (x, y) => this._panels.get(ID)?.contains(x, y) ?? true, isAgent, () => this.close());
    }

    /**
     * Shows a page, instead of the one that is there.
     *
     * @param {object} page - what to show; without html, what is there is closed
     * @param {string} [page.html] - the page
     * @param {number} [page.width] - how wide it is
     * @returns {Promise<{text: string}|{error: string}>} what came of it, for the agent
     */
    async present({html, width}) {
        if (!html) {
            const wasThere = Boolean(this._panels.get(ID));
            this.close();
            return {text: wasThere ? 'It is closed.' : 'There was nothing to close.'};
        }
        const area = Main.layoutManager.getWorkAreaForMonitor(monitorInUse());
        const getPlace = panel => ({
            x: area.x + (area.width - panel.width) / 2, y: area.y + (area.height - panel.height) / 2,
        });
        try {
            const size = await this._panels.show(ID, {
                html,
                width: Math.round(Math.min(Math.max(width ?? WIDTH, NARROWEST), area.width * MOST)),
                maxHeight: Math.round(area.height * MOST),
            }, {
                getPlace,
                onClose: () => this._dismissal.disable(),
            });
            // It keeps that: what is large would be a distraction if it changed.
            await this._panels.suit(ID, {...getPlace(size), ...size});
            this._panels.get(ID)?.appear();
            this._dismissal.enable();
            return {text: `They see it now, ${size.width}×${size.height} pixels large.${
                size.isCut ? ' It is higher than their screen, so they have to scroll.' : ''}`};
        } catch (error) {
            return {error: error.message};
        }
    }

    /** Closes what is there. */
    close() {
        this._dismissal.disable();
        this._panels.hide(ID);
    }

    /** Closes what is there, and the program that showed it. */
    stop() {
        this._dismissal.disable();
        this._panels.stop();
    }

    /** Stops everything. */
    destroy() {
        this.stop();
        this._panels.destroy();
    }
}
