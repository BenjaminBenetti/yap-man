import Clutter from 'gi://Clutter';

/** What people and models call keys that Clutter has other names for. */
const NAMES = {
    ctrl: 'Control_L', control: 'Control_L', alt: 'Alt_L', option: 'Alt_L', shift: 'Shift_L',
    super: 'Super_L', win: 'Super_L', windows: 'Super_L', meta: 'Super_L', cmd: 'Super_L',
    enter: 'Return', esc: 'Escape', del: 'Delete', ins: 'Insert', backspace: 'BackSpace',
    pageup: 'Page_Up', pagedown: 'Page_Down', pgup: 'Page_Up', pgdn: 'Page_Down',
    arrowup: 'Up', arrowdown: 'Down', arrowleft: 'Left', arrowright: 'Right',
    printscreen: 'Print', capslock: 'Caps_Lock',
};

/**
 * @param {string} text - keys to press together, such as "ctrl+shift+t" or "Return"
 * @returns {number[]} their Clutter.KEY_* values, in the order to press them
 */
export function parseKeys(text) {
    // The last plus of "ctrl++" is a key.
    const names = text.trim().replace(/(^|\+)\+$/, '$1plus').split('+').map(name => name.trim());
    return names.map(name => {
        const key = findKey(name);
        if (!key)
            throw new Error(`There is no key "${name}".`);
        return key;
    });
}

/**
 * @param {string} name - the name of one key, or a character
 * @returns {number|undefined} its Clutter.KEY_* value
 */
function findKey(name) {
    if ([...name].length === 1)
        return Clutter.unicode_to_keysym(name.codePointAt(0));
    const known = NAMES[name.toLowerCase()];
    if (known)
        return Clutter[`KEY_${known}`];
    const titled = name.toLowerCase().replace(/(^|_)[a-z]/g, letter => letter.toUpperCase());
    return Clutter[`KEY_${name}`] ?? Clutter[`KEY_${titled}`] ?? Clutter[`KEY_${name.toLowerCase()}`];
}
