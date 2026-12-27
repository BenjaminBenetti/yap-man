/**
 * The shortcuts that can be chosen: the setting with the keys, what they are called, and
 * what they do.
 */
export const SHORTCUTS = [
    {
        name: 'hands-free-shortcut',
        title: 'Hands-free',
        subtitle: 'Types what you say without a key being held. Mutes the microphone during computer control.',
    },
    {
        name: 'edit-shortcut',
        title: 'Edit',
        subtitle: 'Changes the text in a text box the way you say.',
    },
    {
        name: 'control-shortcut',
        title: 'Computer control',
        subtitle: 'Turns it on and off.',
    },
];

/**
 * @param {string} name - the setting with the keys
 * @returns {string|undefined} what the shortcut is called, if there is one
 */
export function titleOf(name) {
    return SHORTCUTS.find(shortcut => shortcut.name === name)?.title;
}
