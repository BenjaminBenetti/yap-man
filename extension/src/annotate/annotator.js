import Meta from 'gi://Meta';
import Mtk from 'gi://Mtk';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {Panels} from '../present/panels.js';
import {placeNotes} from './placement.js';
import {Pointer} from './pointer.js';

// The radius is as in viewer.js.
const LOOK = {radius: 20};

const WIDEST = 340;

// How much of the height of the monitor one may take.
const HIGHEST = 0.5;

const MOST_NOTES = 12;

// Room between the notes and the edge of the monitor.
const MARGIN = 16;

/**
 * Notes on glass, each beside the thing on the screen that it is about. They move
 * and go with the window that this thing is in.
 */
export class Annotator {
    /**
     * @param {string} viewer - path of viewer.js
     * @param {Function} toArea - finds a thing on the stage: takes x, y, width and height in a
     *     picture and the monitor, and returns x, y, width and height
     */
    constructor(viewer, toArea) {
        this._panels = new Panels(viewer, LOOK);
        this._toArea = toArea;
        this._notes = new Map();
        this._count = 0;
        global.workspace_manager.connectObject('active-workspace-changed', () => this._dropHidden(), this);
    }

    /**
     * Shows notes, instead of those that are there.
     *
     * @param {object} request - what to show
     * @param {object[]} [request.notes] - for each, html, and what it is about: x and y of the
     *     middle, width and height
     * @param {number} [request.monitor] - which monitor that is on
     * @returns {Promise<{text: string}|{error: string}>} what came of it, for the agent
     */
    async annotate({notes = [], monitor}) {
        this.clear();
        if (!notes.length)
            return {text: 'There are no notes on the screen now.'};
        if (notes.length > MOST_NOTES)
            return {error: `That is too much to look at. Show ${MOST_NOTES} notes at most.`};
        try {
            const targets = notes.map(note => this._toArea(note, monitor));
            const shown = await Promise.all(notes.map(({html}, index) => this._load(html, targets[index])));
            await this._arrange(shown);
            return {text: notes.length === 1 ? 'They see the note now.' : `They see the ${notes.length} notes now.`};
        } catch (error) {
            this.clear();
            return {error: error.message};
        }
    }

    /** Removes all notes. */
    clear() {
        [...this._notes.keys()].forEach(id => this._remove(id));
    }

    /** Removes all notes, and the program that showed them. */
    stop() {
        this.clear();
        this._panels.stop();
    }

    /** Stops everything. */
    destroy() {
        this.stop();
        this._panels.destroy();
        global.workspace_manager.disconnectObject(this);
    }

    /**
     * Loads a note, which stays hidden for now.
     *
     * @param {string} html - what is in it
     * @param {object} target - what it is about, on the stage
     * @returns {Promise<object>} the note
     */
    async _load(html, target) {
        const id = `yap-man-note-${++this._count}`;
        const area = workAreaAt(target);
        const note = {id, target, area, place: {x: area.x, y: area.y}, pointer: null, window: windowAt(target)};
        this._notes.set(id, note);
        note.size = await this._panels.show(id, {
            page: {html}, isNote: true, room: {width: WIDEST, maxHeight: Math.round(area.height * HIGHEST)},
        }, {
            getPlace: () => note.place,
            onClick: () => this._remove(id),
            onClose: () => this._remove(id),
        });
        return note;
    }

    /**
     * Puts notes where they belong, and lets people see them.
     *
     * @param {object[]} notes - all of them, on the same monitor
     */
    async _arrange(notes) {
        const places = placeNotes(notes, notes[0].area);
        await Promise.all(notes.map(({id, size}, index) =>
            this._panels.suit(id, {...places[index], ...size})));
        notes.forEach((note, index) => {
            // One may have been removed meanwhile.
            if (!this._notes.has(note.id))
                return;
            note.place = places[index];
            this._panels.get(note.id)?.appear();
            note.pointer = new Pointer();
            note.pointer.point(note.target, {...note.place, ...note.size});
            note.pointer.appear();
            this._follow(note);
        });
    }

    /**
     * Keeps a note beside its thing when the window moves, and removes it with the window.
     *
     * @param {object} note - the note
     */
    _follow(note) {
        const {id, window} = note;
        if (!window)
            return;
        let {x, y} = window.get_frame_rect();
        note.handlers = [
            window.connect('position-changed', () => {
                const frame = window.get_frame_rect();
                const [right, down] = [frame.x - x, frame.y - y];
                [x, y] = [frame.x, frame.y];
                note.target = {...note.target, x: note.target.x + right, y: note.target.y + down};
                note.place = {x: note.place.x + right, y: note.place.y + down};
                this._panels.get(id)?.place();
                note.pointer.point(note.target, {...note.place, ...note.size});
            }),
            window.connect('notify::minimized', () => this._remove(id)),
            window.connect('unmanaging', () => this._remove(id)),
        ];
    }

    /** Removes the notes about windows that are on another workspace. */
    _dropHidden() {
        const workspace = global.workspace_manager.get_active_workspace();
        for (const {id, window} of [...this._notes.values()]) {
            if (window && !window.located_on_workspace(workspace))
                this._remove(id);
        }
    }

    /**
     * @param {string} id - the note to remove
     */
    _remove(id) {
        const note = this._notes.get(id);
        if (!note)
            return;
        this._notes.delete(id);
        note.handlers?.forEach(handler => note.window.disconnect(handler));
        note.pointer?.destroy();
        this._panels.hide(id);
    }
}

/**
 * @param {object} target - an area on the stage
 * @returns {object} the part of its monitor where notes may be
 */
function workAreaAt({x, y, width, height}) {
    const monitor = global.display.get_monitor_index_for_rect(new Mtk.Rectangle({
        x: Math.round(x), y: Math.round(y), width: Math.round(width), height: Math.round(height),
    }));
    const area = Main.layoutManager.getWorkAreaForMonitor(monitor);
    return {
        x: area.x + MARGIN, y: area.y + MARGIN,
        width: area.width - 2 * MARGIN, height: area.height - 2 * MARGIN,
    };
}

/**
 * @param {object} target - an area on the stage
 * @returns {Meta.Window|undefined} the window that people see there, but not the desktop
 */
function windowAt({x, y, width, height}) {
    const [middleX, middleY] = [x + width / 2, y + height / 2];
    return global.get_window_actors().reverse().map(actor => actor.meta_window).find(window => {
        const frame = window.get_frame_rect();
        return window.window_type !== Meta.WindowType.DESKTOP && window.showing_on_its_workspace() &&
            window.located_on_workspace(global.workspace_manager.get_active_workspace()) &&
            middleX >= frame.x && middleX < frame.x + frame.width &&
            middleY >= frame.y && middleY < frame.y + frame.height;
    });
}
