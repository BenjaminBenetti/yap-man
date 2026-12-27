import Clutter from 'gi://Clutter';
import Shell from 'gi://Shell';

import * as Apps from './apps.js';
import {parseKeys} from './keys.js';
import {Mouse} from './mouse.js';
import {Stopped, Waiter} from './waiter.js';

// Between two actions, for the focus to follow a click and such.
const BETWEEN_MS = 100;

// Before a picture, for the screen to show what came of it.
const SETTLE_MS = 350;

// How long an app may take to show a window, and then to draw it.
const OPEN_MS = 6000;
const DRAW_MS = 600;

const LONGEST_WAIT_MS = 10000;
const NOTCHES = 5;
const MOST_NOTCHES = 50;

const CLICKS = {
    click: [Clutter.BUTTON_PRIMARY, 1],
    double_click: [Clutter.BUTTON_PRIMARY, 2],
    triple_click: [Clutter.BUTTON_PRIMARY, 3],
    right_click: [Clutter.BUTTON_SECONDARY, 1],
    middle_click: [Clutter.BUTTON_MIDDLE, 1],
};

/** Does what the agent asks for with the mouse, the keyboard and the apps, and shows it the screen. */
export class Computer {
    /**
     * @param {object} options - what it uses
     * @param {VirtualKeyboard} options.keyboard - presses keys
     * @param {Typist} options.typist - types text
     * @param {Screen} options.screen - takes pictures
     * @param {Function} options.onPress - called with the place where a mouse button goes down
     */
    constructor({keyboard, typist, screen, onPress}) {
        this._keyboard = keyboard;
        this._typist = typist;
        this._screen = screen;
        this._waiter = new Waiter();
        this._mouse = new Mouse(ms => this._waiter.wait(ms), onPress);
    }

    /**
     * @param {Clutter.Event} event - a mouse button that went down
     * @returns {boolean} whether it was the agent, and not a person
     */
    isMine(event) {
        return this._mouse.isMine(event);
    }

    /**
     * Does some actions, then looks. If one does not work, the ones after it are
     * left out. See internal/pi/extension/computer.js for what there is.
     *
     * @param {object} request - the actions, the monitor they are on and to look at, and zoom
     * @returns {Promise<object|null>} what came of it: text, error and screenshot; null if stopped
     */
    async perform({actions = [], monitor, zoom}) {
        try {
            const error = await this._doAll(actions, monitor);
            if (actions.length > 0)
                await this._waiter.wait(SETTLE_MS);
            const {path, text} = await this._screen.take({monitor, zoom});
            return {text: `${text}\n${Apps.describeWindows()}`, error, screenshot: path};
        } catch (error) {
            if (error instanceof Stopped)
                return null;
            throw error;
        }
    }

    /**
     * Looks at everything there is, for the agent to know what someone talks about.
     *
     * @returns {Promise<{text: string, pictures: string[]}>} what the pictures are of, and their files
     */
    async lookAround() {
        const {text, paths} = await this._screen.takeAll();
        return {text: `${text}\n${Apps.describeWindows()}`, pictures: paths};
    }

    /** Expects the next places to be in the pictures of lookAround, and not in earlier ones. */
    startOver() {
        this._screen.forget();
    }

    /** Drops what it is doing. */
    stop() {
        this._waiter.stop();
    }

    /** Drops what it is doing, for good. */
    destroy() {
        this.stop();
        this._mouse.destroy();
    }

    /**
     * @param {object[]} actions - what to do, in order
     * @param {number} [monitor] - where the places in them are
     * @returns {Promise<string|undefined>} what did not work
     */
    async _doAll(actions, monitor) {
        const toStage = (x, y) => this._screen.toStage(x, y, monitor);
        for (const [index, action] of actions.entries()) {
            if (index > 0)
                await this._waiter.wait(BETWEEN_MS);
            try {
                await this._do(action, toStage);
            } catch (error) {
                if (error instanceof Stopped)
                    throw error;
                return `action ${index + 1} of ${actions.length} (${action.type}): ${error.message}`;
            }
        }
        return undefined;
    }

    /**
     * @param {object} action - one action
     * @param {Function} toStage - finds a place in a picture on the stage
     */
    async _do(action, toStage) {
        if (action.type in CLICKS) {
            await this._mouse.click(toStage(action.x, action.y), ...CLICKS[action.type]);
            return;
        }
        switch (action.type) {
        case 'move':
            await this._mouse.move(toStage(action.x, action.y));
            break;
        case 'drag':
            await this._mouse.drag(toStage(action.x, action.y), toStage(action.to_x, action.to_y));
            break;
        case 'scroll':
            await this._mouse.scroll(toStage(action.x, action.y), action.direction ?? 'down',
                Math.min(Math.max(Math.round(action.amount ?? NOTCHES), 1), MOST_NOTCHES));
            break;
        case 'type':
            await this._typist.type(action.text ?? '', false);
            break;
        case 'keys':
            this._keyboard.press(...parseKeys(action.keys ?? ''));
            break;
        case 'wait':
            await this._waiter.wait(Math.min(Math.max(action.ms ?? SETTLE_MS, 0), LONGEST_WAIT_MS));
            break;
        case 'open':
            await this._open(action.name ?? '');
            break;
        case 'focus':
            Apps.focusWindow(action.name ?? '');
            break;
        default:
            throw new Error('there is no such action');
        }
    }

    /**
     * Opens something and waits until it is there.
     *
     * @param {string} name - an app, an address or a file
     */
    async _open(name) {
        const app = Apps.open(name);
        if (app)
            await this._waiter.waitUntil(() => Shell.WindowTracker.get_default().focus_app === app, OPEN_MS);
        await this._waiter.wait(DRAW_MS);
    }
}
