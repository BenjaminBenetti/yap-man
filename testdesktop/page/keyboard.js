/** Linux input codes of keys, by the browser's names for their places on the keyboard. */
const CODES = {
    Escape: 1, Minus: 12, Equal: 13, Backspace: 14, Tab: 15, BracketLeft: 26, BracketRight: 27,
    Enter: 28, ControlLeft: 29, Semicolon: 39, Quote: 40, Backquote: 41, ShiftLeft: 42,
    Backslash: 43, Comma: 51, Period: 52, Slash: 53, ShiftRight: 54, NumpadMultiply: 55,
    AltLeft: 56, Space: 57, CapsLock: 58, NumLock: 69, ScrollLock: 70, NumpadSubtract: 74,
    NumpadAdd: 78, NumpadDecimal: 83, IntlBackslash: 86, F11: 87, F12: 88, NumpadEnter: 96,
    ControlRight: 97, NumpadDivide: 98, AltRight: 100, Home: 102, ArrowUp: 103, PageUp: 104,
    ArrowLeft: 105, ArrowRight: 106, End: 107, ArrowDown: 108, PageDown: 109, Insert: 110,
    Delete: 111, Pause: 119, MetaLeft: 125, MetaRight: 126, ContextMenu: 127,
};
[...'1234567890'].forEach((key, n) => { CODES[`Digit${key}`] = 2 + n; });
[...'QWERTYUIOP'].forEach((key, n) => { CODES[`Key${key}`] = 16 + n; });
[...'ASDFGHJKL'].forEach((key, n) => { CODES[`Key${key}`] = 30 + n; });
[...'ZXCVBNM'].forEach((key, n) => { CODES[`Key${key}`] = 44 + n; });
[...'7894561230'].forEach((key, n) => { CODES[`Numpad${key}`] = [71, 72, 73, 75, 76, 77, 79, 80, 81, 82][n]; });
for (let n = 1; n <= 10; n++)
    CODES[`F${n}`] = 58 + n;

/** Sends keys to the test desktop as they go down and up. The desktop repeats held keys itself. */
export class Keyboard {
    /**
     * @param {Connection} connection - where to send keys
     */
    constructor(connection) {
        this._connection = connection;
        window.addEventListener('keydown', event => this._handle(event, true), true);
        window.addEventListener('keyup', event => this._handle(event, false), true);
        window.addEventListener('blur', () => connection.send({type: 'release'}));
    }

    /**
     * Presses keys together and lets go of them.
     *
     * @param {...string} names - the browser's names for the keys
     */
    press(...names) {
        for (const name of names)
            this._send(name, true);
        for (const name of names.reverse())
            this._send(name, false);
    }

    /**
     * @param {KeyboardEvent} event - the key
     * @param {boolean} down - whether it went down
     */
    _handle(event, down) {
        if (!(event.code in CODES))
            return;
        event.preventDefault();
        event.stopPropagation();
        if (!event.repeat)
            this._send(event.code, down);
    }

    /**
     * @param {string} name - the browser's name for the key
     * @param {boolean} down - whether it went down
     */
    _send(name, down) {
        this._connection.send({type: 'key', code: CODES[name], down});
    }
}
