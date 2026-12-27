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
     */
    constructor({keyboard, typist, screen}) {
        this._keyboard = keyboard;
        this._typist = typist;
        this._screen = screen;
        this._waiter = new Waiter();
        this._mouse = new Mouse(ms => this._waiter.wait(ms));
    }

    /**
     * Does some actions, then looks. If one does not work, the ones after it are
     * left out. See internal/pi/extension/computer.js for what there is.
     *
     * @param {object} request - the actions, and what to look at: monitor and zoom
     * @returns {Promise<object|null>} what came of it: text, error and screenshot; null if stopped
     */
    async perform({actions = [], monitor, zoom}) {
        try {
            const error = await this._doAll(actions);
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
     * @returns {Promise<string|undefined>} what did not work
     */
    async _doAll(actions) {
        for (const [index, action] of actions.entries()) {
            if (index > 0)
                await this._waiter.wait(BETWEEN_MS);
            try {
                await this._do(action);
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
     */
    async _do(action) {
        if (action.type in CLICKS) {
            await this._mouse.click(this._screen.toStage(action.x, action.y), ...CLICKS[action.type]);
            return;
        }
        switch (action.type) {
        case 'move':
            this._mouse.move(this._screen.toStage(action.x, action.y));
            break;
        case 'drag':
            await this._mouse.drag(this._screen.toStage(action.x, action.y),
                this._screen.toStage(action.to_x, action.to_y));
            break;
        case 'scroll':
            await this._mouse.scroll(this._screen.toStage(action.x, action.y), action.direction ?? 'down',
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
