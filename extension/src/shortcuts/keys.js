import Clutter from 'gi://Clutter';
import Meta from 'gi://Meta';

const {SHIFT_MASK, CONTROL_MASK, MOD1_MASK, MOD4_MASK, SUPER_MASK} = Clutter.ModifierType;

/** The keys that only change what others do, and those that lock something. */
const MODIFIER_KEYS = new Set([
    Clutter.KEY_Shift_L, Clutter.KEY_Shift_R, Clutter.KEY_Control_L, Clutter.KEY_Control_R,
    Clutter.KEY_Alt_L, Clutter.KEY_Alt_R, Clutter.KEY_Super_L, Clutter.KEY_Super_R,
    Clutter.KEY_Meta_L, Clutter.KEY_Meta_R, Clutter.KEY_Hyper_L, Clutter.KEY_Hyper_R,
    Clutter.KEY_ISO_Level3_Shift, Clutter.KEY_ISO_Level5_Shift,
    Clutter.KEY_Caps_Lock, Clutter.KEY_Num_Lock, Clutter.KEY_Scroll_Lock,
]);

/** The keys for the volume and such, which have a range of their own. */
const FIRST_MEDIA_KEY = 0x10080000;

/** The same modifier has more than one name. */
const MODIFIER_NAMES = {
    primary: 'Ctrl', control: 'Ctrl', ctrl: 'Ctrl', shift: 'Shift',
    alt: 'Alt', mod1: 'Alt', super: 'Super', mod4: 'Super',
};
const MODIFIER_ORDER = ['Ctrl', 'Alt', 'Shift', 'Super'];

/**
 * Reads the keys that are down when one is pressed.
 *
 * @param {Clutter.Event} event - a key press
 * @returns {object|null} the keys as GNOME writes them (accelerator), the last one (symbol),
 *     the others (modifiers), and the two that GNOME looks them up by (code and state). Null
 *     if there are only modifiers yet
 */
export function readKeys(event) {
    const symbol = withoutShift(event.get_key_symbol());
    if (MODIFIER_KEYS.has(symbol))
        return null;
    const state = event.get_state();
    let modifiers = state & (SHIFT_MASK | CONTROL_MASK | MOD1_MASK);
    if (state & (MOD4_MASK | SUPER_MASK))
        modifiers |= SUPER_MASK;
    const accelerator = Meta.accelerator_name(modifiers, symbol);
    return {accelerator, symbol, modifiers, code: event.get_key_code(), state};
}

/**
 * @param {object} keys - what readKeys returned
 * @returns {string|null} why these keys cannot be a shortcut, or null if they can
 */
export function whyNot({symbol, modifiers}) {
    if (modifiers & (SUPER_MASK | MOD1_MASK))
        return null;
    if (symbol >= FIRST_MEDIA_KEY || symbol >= Clutter.KEY_F1 && symbol <= Clutter.KEY_F35)
        return null;
    if (!(modifiers & CONTROL_MASK))
        return 'you need that key to type. Add Super, Ctrl or Alt.';
    // Yap Man itself pastes with these, too.
    return /[\p{L}\p{N}]/u.test(characterOf(symbol)) ? 'apps need that for themselves. Add Super or Alt.' : null;
}

/**
 * @param {string} accelerator - keys as GNOME writes them, such as <Shift><Super>space
 * @returns {string} the same for people, such as Shift+Super+Space
 */
export function describeKeys(accelerator) {
    const {modifiers, key} = split(accelerator);
    return [...modifiers, key.charAt(0).toUpperCase() + key.slice(1)].join('+');
}

/**
 * @param {string} one - keys as GNOME writes them
 * @param {string} other - more of them
 * @returns {boolean} whether they are the same, however they are written
 */
export function areSameKeys(one, other) {
    return describeKeys(one) === describeKeys(other);
}

/**
 * @param {string} accelerator - keys as GNOME writes them
 * @returns {object} its modifiers, in the usual order, and its key
 */
function split(accelerator) {
    const found = [...accelerator.matchAll(/<([^>]+)>/g)]
        .map(match => MODIFIER_NAMES[match[1].toLowerCase()] ?? match[1]);
    const rank = name => (MODIFIER_ORDER.indexOf(name) + MODIFIER_ORDER.length + 1) % (MODIFIER_ORDER.length + 1);
    return {
        modifiers: [...new Set(found)].sort((a, b) => rank(a) - rank(b)),
        key: accelerator.replace(/<[^>]+>/g, ''),
    };
}

/**
 * @param {number} symbol - a key with Shift, maybe
 * @returns {number} the same without: x for X, as Shift is written down on its own
 */
function withoutShift(symbol) {
    if (symbol === Clutter.KEY_ISO_Left_Tab)
        return Clutter.KEY_Tab;
    const character = characterOf(symbol);
    const small = character.toLowerCase();
    return small === character ? symbol : Clutter.unicode_to_keysym(small.codePointAt(0));
}

/**
 * @param {number} symbol - a key
 * @returns {string} what it types, or nothing
 */
function characterOf(symbol) {
    const code = Clutter.keysym_to_unicode(symbol);
    return code ? String.fromCodePoint(code) : '';
}
