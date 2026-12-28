import GLib from 'gi://GLib';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';

import {monitorInUse} from '../ui/monitorInUse.js';
import {arrange, CENTER, FULL, isOverlapping, isPlace, roomFor} from './arrangement.js';
import {Dismissal} from './dismissal.js';
import {Panels} from './panels.js';
import {ABOVE} from './sheetStyle.js';

const ID = 'yap-man-sheet';

// The title of the page is on the frame, half above it.
const LOOK = {above: ABOVE};

// What a sheet is called that got no name.
const UNNAMED = 'page';

// How many are still a help.
const MOST_SHEETS = 12;

/**
 * Shows pages that the agent wrote, on sheets anywhere on the monitors.
 *
 *   present ─► load all of them ─► arrange each monitor ─► let people see them
 *
 * A sheet either stays until someone closes it, or it goes with the next click beside it,
 * with Escape, or when another one of that kind is shown. People can drag it by its title. Then
 * it stays where they left it until the agent is asked for another place.
 */
export class Presenter {
    /**
     * @param {string} viewer - path of viewer.js
     * @param {object} options - what it has to know
     * @param {Function} options.isAgent - tells whether it was the agent that pressed a mouse
     *     button, given the event
     * @param {Function} options.mayRun - tells whether the agent may run programs
     */
    constructor(viewer, {isAgent, mayRun}) {
        this._mayRun = mayRun;
        this._panels = new Panels(viewer, LOOK);
        this._dismissal = new Dismissal(
            (x, y) => this._all().some(({id}) => this._panels.get(id)?.contains(x, y)), isAgent,
            () => this._closeAll(sheet => !sheet.stay));
        this._sheets = new Map();
        this._count = 0;
        this._isResting = false;
        Main.layoutManager.connectObject('monitors-changed', () => this._refit(), this);
        global.display.connectObject('workareas-changed', () => this._refit(), this);
    }

    /**
     * Shows sheets, or changes those that are there.
     *
     * @param {object} request - what to do
     * @param {object[]} [request.panels] - for each sheet: name, html or program and every, place
     *     or area, width, height, monitor, stay and seconds. What is left out stays as it was.
     * @param {string[]} [request.close] - the names of those to close; all of them if there are none
     * @returns {Promise<{text: string}|{error: string}>} what came of it, for the agent
     */
    async present({panels = [], close}) {
        if (close)
            return this._closeNamed(close);
        this._isResting = false;
        try {
            const wanted = panels.map(panel => this._plan(panel));
            if (wanted.length === 0)
                throw new Error('There is nothing to show.');
            if (new Set([...this._sheets.keys(), ...wanted.map(({name}) => name)]).size > MOST_SHEETS)
                throw new Error(`That is too much to look at. Show ${MOST_SHEETS} panels at most.`);
            if (wanted.some(sheet => !sheet.stay))
                this._closeAll(sheet => !sheet.stay && !wanted.some(({name}) => name === sheet.name));
            const failures = (await Promise.all(wanted.map(sheet => this._load(sheet)))).filter(Boolean);
            this._arrange();
            wanted.forEach(sheet => this._reveal(sheet));
            this._watch();
            const shown = wanted.filter(sheet => this._isThere(sheet));
            if (!shown.length)
                return {error: failures.join('\n')};
            return {text: ['They see now:', ...shown.map(sheet => this._describe(sheet)), ...failures].join('\n')};
        } catch (error) {
            return {error: error.message};
        }
    }

    /**
     * @returns {string} what there is to see, for the agent; empty if that is nothing
     */
    describe() {
        const sheets = this._all().filter(({size}) => size);
        return sheets.length ? `Panels that you show:\n${sheets.map(sheet => this._describe(sheet)).join('\n')}` : '';
    }

    /** Closes what does not stay. The program that shows the others ends with the last of them. */
    rest() {
        this._isResting = true;
        this._closeAll(sheet => !sheet.stay);
        this._watch();
    }

    /** Stops everything. */
    destroy() {
        this._closeAll();
        this._dismissal.disable();
        this._panels.destroy();
        Main.layoutManager.disconnectObject(this);
        global.display.disconnectObject(this);
    }

    // ===========================================
    // Showing
    // ===========================================

    /**
     * @param {object} panel - what the agent asked for
     * @returns {object} the sheet that comes of it, with what it was before where nothing else is
     *     asked for
     */
    _plan({name = UNNAMED, html, program, every, ...asked}) {
        const before = this._sheets.get(name);
        if (!before && !html && !program)
            throw new Error(`There is no panel "${name}", so give html or file for it.`);
        if (program && !this._mayRun())
            throw new Error('The person has turned running commands off, so a panel cannot have a program.');
        if (asked.place && !isPlace(asked.place))
            throw new Error(`There is no place "${asked.place}".`);
        if (asked.monitor && !Main.layoutManager.monitors[asked.monitor - 1])
            throw new Error(`There is no monitor ${asked.monitor}.`);
        const given = Object.fromEntries(Object.entries(asked).filter(([, value]) => value !== undefined));
        const isMoved = given.place || given.area || given.monitor;
        return {
            place: CENTER, monitor: monitorInUse() + 1, stay: false,
            ...before, seconds: undefined, area: given.place ? undefined : before?.area,
            dropped: isMoved ? undefined : before?.dropped, ...given,
            name, id: before?.id ?? `${ID}-${++this._count}`, size: before?.size ?? null, timer: 0,
            page: html || program ? {html, program, every} : null,
        };
    }

    /**
     * Loads a sheet, which stays hidden for now, or changes one.
     *
     * @param {object} sheet - the sheet
     * @returns {Promise<string|undefined>} what went wrong
     */
    async _load(sheet) {
        const {id, name, page} = sheet;
        sheet.isLoading = true;
        const before = this._sheets.get(name);
        this._forgetTime(before);
        // Where it goes now, it comes after those that are there already.
        if (before?.place !== sheet.place || before?.monitor !== sheet.monitor)
            this._sheets.delete(name);
        this._sheets.set(name, sheet);
        const room = this._roomFor(sheet);
        try {
            sheet.size = await (page ? this._panels.show(id, {page, room}, {
                getPlace: () => this._sheets.get(name)?.spot ?? {x: 0, y: 0},
                onResize: size => this._resize(name, size),
                onDrop: spot => this._drop(name, spot),
                isLasting: sheet.stay,
                onClose: () => this._close(name),
            }) : this._panels.fit(id, room));
            return undefined;
        } catch (error) {
            if (this._isThere(sheet))
                this._close(name);
            return `"${name}" is not shown: ${error.message}`;
        } finally {
            sheet.isLoading = false;
        }
    }

    /**
     * Makes room for a page that grew or shrank by itself.
     *
     * @param {string} name - its sheet
     * @param {object} size - its width and height now
     */
    _resize(name, {width, height}) {
        const sheet = this._sheets.get(name);
        if (!sheet?.size || sheet.isLoading || sheet.size.width === width && sheet.size.height === height)
            return;
        sheet.size = {...sheet.size, width, height};
        this._arrange();
    }

    /**
     * Has a sheet stay where someone dragged it.
     *
     * @param {string} name - the sheet
     * @param {object} where - its monitor, from 0, and where it is on the stage: x and y
     */
    _drop(name, {x, y, monitor}) {
        const sheet = this._sheets.get(name);
        const corner = Main.layoutManager.monitors[monitor];
        if (!sheet?.spot || sheet.spot.isFull || !corner || sheet.spot.x === x && sheet.spot.y === y)
            return;
        const isOther = monitor !== this._monitorOf(sheet);
        sheet.dropped = {x: x - corner.x, y: y - corner.y};
        sheet.monitor = monitor + 1;
        this._arrange();
        if (isOther)
            this._refit([sheet]);
    }

    /**
     * Lets people see a sheet, for as long as it was asked for.
     *
     * @param {object} sheet - the sheet
     */
    _reveal(sheet) {
        if (!this._isThere(sheet))
            return;
        this._panels.get(sheet.id)?.appear();
        if (!sheet.seconds)
            return;
        sheet.timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, Math.round(sheet.seconds * 1000), () => {
            sheet.timer = 0;
            this._close(sheet.name);
            return GLib.SOURCE_REMOVE;
        });
    }

    /** Puts all sheets where they belong now. */
    _arrange() {
        Main.layoutManager.monitors.forEach((_monitor, index) => {
            const sheets = this._all().filter(sheet => sheet.size && this._monitorOf(sheet) === index);
            arrange(sheets, areasOf(index)).forEach((spot, which) => {
                const sheet = sheets[which];
                sheet.spot = {...spot, isFull: isFull(sheet)};
                this._panels.get(sheet.id)?.place();
            });
        });
    }

    /**
     * Gives sheets the size for the monitors that there are now.
     *
     * @param {object[]} [sheets] - which ones; all of them without it
     */
    async _refit(sheets = this._all()) {
        await Promise.all(sheets.filter(({size, isLoading}) => size && !isLoading).map(async sheet => {
            try {
                sheet.size = await this._panels.fit(sheet.id, this._roomFor(sheet));
            } catch (error) {
                console.debug(`yap-man: a panel kept its size: ${error.message}`);
            }
        }));
        this._arrange();
    }

    // ===========================================
    // Closing
    // ===========================================

    /**
     * @param {string[]} names - which ones to close; all of them if there are none
     * @returns {{text: string}|{error: string}} what came of it, for the agent
     */
    _closeNamed(names) {
        const unknown = names.filter(name => !this._sheets.has(name));
        if (unknown.length) {
            const quoted = unknown.map(name => `"${name}"`).join(' or ');
            return {error: `There is no panel ${quoted}. ${this.describe()}`.trim()};
        }
        const count = this._closeAll(({name}) => !names.length || names.includes(name));
        if (!count)
            return {text: 'There was nothing to close.'};
        return {text: `Closed. ${this.describe() || 'There are no panels now.'}`};
    }

    /**
     * @param {Function} [isMeant] - tells whether to close a sheet; all of them without it
     * @returns {number} how many that were
     */
    _closeAll(isMeant = () => true) {
        const sheets = this._all().filter(isMeant);
        sheets.forEach(({name}) => this._close(name));
        return sheets.length;
    }

    /**
     * Closes a sheet, and has the others make use of the room.
     *
     * @param {string} name - which one
     */
    _close(name) {
        const sheet = this._sheets.get(name);
        if (!sheet)
            return;
        this._sheets.delete(name);
        this._forgetTime(sheet);
        this._panels.hide(sheet.id);
        this._arrange();
        this._watch();
    }

    /** Pays attention to clicks and Escape for as long as something goes with them. */
    _watch() {
        if (this._all().some(({stay, size}) => size && !stay))
            this._dismissal.enable();
        else
            this._dismissal.disable();
        if (this._isResting && !this._sheets.size)
            this._panels.stop();
    }

    /**
     * @param {object|undefined} sheet - a sheet that does not go by itself any more
     */
    _forgetTime(sheet) {
        if (!sheet?.timer)
            return;
        GLib.source_remove(sheet.timer);
        sheet.timer = 0;
    }

    // ===========================================
    // What there is
    // ===========================================

    /**
     * @returns {object[]} all sheets, the oldest first
     */
    _all() {
        return [...this._sheets.values()];
    }

    /**
     * @param {object} sheet - a sheet
     * @returns {boolean} whether it was neither closed nor replaced
     */
    _isThere(sheet) {
        return this._sheets.get(sheet.name) === sheet;
    }

    /**
     * @param {object} sheet - a sheet
     * @returns {number} its monitor, from 0; another one if that was unplugged
     */
    _monitorOf({monitor}) {
        return Main.layoutManager.monitors[monitor - 1] ? monitor - 1 : Main.layoutManager.primaryIndex;
    }

    /**
     * @param {object} sheet - a sheet
     * @returns {object} how large it may be, see viewer.js
     */
    _roomFor(sheet) {
        return {...roomFor(sheet, areasOf(this._monitorOf(sheet))), isFull: isFull(sheet)};
    }

    /**
     * @param {object} sheet - a sheet
     * @returns {string} what it is, in one line
     */
    _describe(sheet) {
        const {name, size, spot, stay, seconds} = sheet;
        const covered = this._all().filter(other => other !== sheet && other.size && other.spot &&
            isOverlapping({...spot, ...size}, {...other.spot, ...other.size})).map(other => `"${other.name}"`);
        return [
            `- "${name}": ${this._whereIs(sheet)} of monitor ${this._monitorOf(sheet) + 1}, ` +
                `${size.width}×${size.height} pixels`,
            stay ? 'stays' : 'goes with a click beside it',
            seconds && `goes after ${seconds} seconds`,
            size.isCut && 'the page is higher than that, so they have to scroll',
            covered.length && `overlaps with ${covered.join(', ')}`,
        ].filter(Boolean).join('; ');
    }

    /**
     * @param {object} sheet - a sheet
     * @returns {string} where on its monitor it is, for the agent
     */
    _whereIs(sheet) {
        const {place, area, dropped, spot} = sheet;
        if (!dropped)
            return area ? `area ${area.join(', ')}` : place;
        const {free} = areasOf(this._monitorOf(sheet));
        const right = Math.round((spot.x - free.x) / free.width * 100);
        const down = Math.round((spot.y - free.y) / free.height * 100);
        return `where they dragged it, ${right}% from the left and ${down}% from the top`;
    }
}

/**
 * @param {object} sheet - a sheet
 * @returns {boolean} whether it is all of a monitor
 */
function isFull({place, area}) {
    return !area && place === FULL;
}

/**
 * @param {number} index - a monitor, from 0
 * @returns {{whole: object, free: object}} all of it, and the part without the top bar
 */
function areasOf(index) {
    const {x, y, width, height} = Main.layoutManager.monitors[index];
    return {whole: {x, y, width, height}, free: Main.layoutManager.getWorkAreaForMonitor(index)};
}
