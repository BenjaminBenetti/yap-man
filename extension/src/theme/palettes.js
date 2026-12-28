/**
 * The color themes there are to choose from. The colors are those of the projects they are
 * named after. What is not here is worked out in colors.js.
 *
 *   dim     less important text
 *   accent  titles, links and whatever is on
 *   red     listening, and errors
 *   yellow  working
 */

const AMBER = {
    background: '#0d0d0c', text: '#e8e4da', dim: '#aca591', accent: '#e9b949',
    red: '#f0806c', yellow: '#e9b949', green: '#a3c983', blue: '#8dbbe0',
    title: '#11100f', raised: '#161513', track: '#3d3a32', line: '#4a463b', frame: '#645d4b',
    heading: '#c9c1ac', code: '#f0d596', onAccent: '#11100f',
};

const GRUVBOX_DARK = {
    text: '#ebdbb2', dim: '#a89984', accent: '#fabd2f',
    red: '#fb4934', yellow: '#fabd2f', green: '#b8bb26', blue: '#83a598',
};
const GRUVBOX_LIGHT = {
    text: '#3c3836', dim: '#7c6f64', accent: '#af3a03',
    red: '#9d0006', yellow: '#b57614', green: '#79740e', blue: '#076678',
};
const MATERIAL_DARK = {
    text: '#d4be98', dim: '#a89984', accent: '#d8a657',
    red: '#ea6962', yellow: '#d8a657', green: '#a9b665', blue: '#7daea3',
};
const MATERIAL_LIGHT = {
    text: '#654735', dim: '#7c6f64', accent: '#c35e0a',
    red: '#c14a4a', yellow: '#b47109', green: '#6c782e', blue: '#45707a',
};
const BABY = {
    text: '#ebdbb2', dim: '#a89984', accent: '#eebd35',
    red: '#fb4934', yellow: '#eebd35', green: '#98971a', blue: '#7fa2ac',
};
const EVERFOREST_DARK = {
    text: '#d3c6aa', dim: '#9da9a0', accent: '#a7c080',
    red: '#e67e80', yellow: '#dbbc7f', green: '#a7c080', blue: '#7fbbb3',
};
const EVERFOREST_LIGHT = {
    text: '#5c6a72', dim: '#829181', accent: '#8da101',
    red: '#f85552', yellow: '#dfa000', green: '#8da101', blue: '#3a94c5',
};

/** What is used if none is chosen, or one that is not there anymore. */
export const DEFAULT_THEME = 'amber';

/** All themes, by family. Each has the ID that is in the settings, a name and a palette. */
export const FAMILIES = [
    {name: 'Yap Man', themes: [{id: 'amber', name: 'Amber', palette: AMBER}]},
    {name: 'Gruvbox', themes: [
        {id: 'gruvbox-dark-hard', name: 'Dark, hard', palette: {...GRUVBOX_DARK, background: '#1d2021'}},
        {id: 'gruvbox-dark', name: 'Dark, medium', palette: {...GRUVBOX_DARK, background: '#282828'}},
        {id: 'gruvbox-dark-soft', name: 'Dark, soft', palette: {...GRUVBOX_DARK, background: '#32302f'}},
        {id: 'gruvbox-light-hard', name: 'Light, hard', palette: {...GRUVBOX_LIGHT, background: '#f9f5d7'}},
        {id: 'gruvbox-light', name: 'Light, medium', palette: {...GRUVBOX_LIGHT, background: '#fbf1c7'}},
        {id: 'gruvbox-light-soft', name: 'Light, soft', palette: {...GRUVBOX_LIGHT, background: '#f2e5bc'}},
    ]},
    {name: 'Gruvbox Material', themes: [
        {id: 'gruvbox-material-dark-hard', name: 'Dark, hard', palette: {...MATERIAL_DARK, background: '#1d2021'}},
        {id: 'gruvbox-material-dark', name: 'Dark, medium', palette: {...MATERIAL_DARK, background: '#282828'}},
        {id: 'gruvbox-material-dark-soft', name: 'Dark, soft', palette: {...MATERIAL_DARK, background: '#32302f'}},
        {id: 'gruvbox-material-light-hard', name: 'Light, hard', palette: {...MATERIAL_LIGHT, background: '#f9f5d7'}},
        {id: 'gruvbox-material-light', name: 'Light, medium', palette: {...MATERIAL_LIGHT, background: '#fbf1c7'}},
        {id: 'gruvbox-material-light-soft', name: 'Light, soft', palette: {...MATERIAL_LIGHT, background: '#f2e5bc'}},
    ]},
    {name: 'Gruvbox Baby', themes: [
        {id: 'gruvbox-baby-dark', name: 'Dark', palette: {...BABY, background: '#1d2021'}},
        {id: 'gruvbox-baby', name: 'Medium', palette: {...BABY, background: '#282828'}},
        {id: 'gruvbox-baby-soft', name: 'Soft', palette: {...BABY, background: '#32302f'}},
    ]},
    {name: 'Catppuccin', themes: [
        {id: 'catppuccin-mocha', name: 'Mocha', palette: {
            background: '#1e1e2e', text: '#cdd6f4', dim: '#a6adc8', accent: '#cba6f7',
            red: '#f38ba8', yellow: '#f9e2af', green: '#a6e3a1', blue: '#89b4fa',
        }},
        {id: 'catppuccin-macchiato', name: 'Macchiato', palette: {
            background: '#24273a', text: '#cad3f5', dim: '#a5adcb', accent: '#c6a0f6',
            red: '#ed8796', yellow: '#eed49f', green: '#a6da95', blue: '#8aadf4',
        }},
        {id: 'catppuccin-frappe', name: 'Frappé', palette: {
            background: '#303446', text: '#c6d0f5', dim: '#a5adce', accent: '#ca9ee6',
            red: '#e78284', yellow: '#e5c890', green: '#a6d189', blue: '#8caaee',
        }},
        {id: 'catppuccin-latte', name: 'Latte', palette: {
            background: '#eff1f5', text: '#4c4f69', dim: '#6c6f85', accent: '#8839ef',
            red: '#d20f39', yellow: '#df8e1d', green: '#40a02b', blue: '#1e66f5',
        }},
    ]},
    {name: 'Tokyo Night', themes: [
        {id: 'tokyo-night', name: 'Night', palette: {
            background: '#1a1b26', text: '#c0caf5', dim: '#737aa2', accent: '#7aa2f7',
            red: '#f7768e', yellow: '#e0af68', green: '#9ece6a', blue: '#7aa2f7',
        }},
        {id: 'tokyo-night-storm', name: 'Storm', palette: {
            background: '#24283b', text: '#c0caf5', dim: '#737aa2', accent: '#7aa2f7',
            red: '#f7768e', yellow: '#e0af68', green: '#9ece6a', blue: '#7aa2f7',
        }},
        {id: 'tokyo-night-moon', name: 'Moon', palette: {
            background: '#222436', text: '#c8d3f5', dim: '#737aa2', accent: '#82aaff',
            red: '#ff757f', yellow: '#ffc777', green: '#c3e88d', blue: '#82aaff',
        }},
        {id: 'tokyo-night-day', name: 'Day', palette: {
            background: '#e1e2e7', text: '#3760bf', dim: '#68709a', accent: '#2e7de9',
            red: '#f52a65', yellow: '#8c6c3e', green: '#587539', blue: '#2e7de9',
        }},
    ]},
    {name: 'Dracula', themes: [
        {id: 'dracula', name: 'Dracula', palette: {
            background: '#282a36', text: '#f8f8f2', dim: '#6272a4', accent: '#bd93f9',
            red: '#ff5555', yellow: '#f1fa8c', green: '#50fa7b', blue: '#8be9fd',
        }},
        {id: 'alucard', name: 'Alucard (light)', palette: {
            background: '#fffbeb', text: '#1f1f1f', dim: '#6c664b', accent: '#644ac9',
            red: '#cb3a2a', yellow: '#846e15', green: '#14710a', blue: '#036a96',
        }},
    ]},
    {name: 'Nord', themes: [
        {id: 'nord', name: 'Nord', palette: {
            background: '#2e3440', text: '#d8dee9', dim: '#4c566a', accent: '#88c0d0',
            red: '#bf616a', yellow: '#ebcb8b', green: '#a3be8c', blue: '#81a1c1',
        }},
    ]},
    {name: 'Solarized', themes: [
        {id: 'solarized-dark', name: 'Dark', palette: {
            background: '#002b36', text: '#93a1a1', dim: '#586e75', accent: '#268bd2',
            red: '#dc322f', yellow: '#b58900', green: '#859900', blue: '#268bd2',
        }},
        {id: 'solarized-light', name: 'Light', palette: {
            background: '#fdf6e3', text: '#586e75', dim: '#93a1a1', accent: '#268bd2',
            red: '#dc322f', yellow: '#b58900', green: '#859900', blue: '#268bd2',
        }},
    ]},
    {name: 'One', themes: [
        {id: 'one-dark', name: 'One Dark', palette: {
            background: '#282c34', text: '#abb2bf', dim: '#5c6370', accent: '#61afef',
            red: '#e06c75', yellow: '#e5c07b', green: '#98c379', blue: '#61afef',
        }},
        {id: 'one-light', name: 'One Light', palette: {
            background: '#fafafa', text: '#383a42', dim: '#a0a1a7', accent: '#4078f2',
            red: '#e45649', yellow: '#c18401', green: '#50a14f', blue: '#4078f2',
        }},
    ]},
    {name: 'Rosé Pine', themes: [
        {id: 'rose-pine', name: 'Main', palette: {
            background: '#191724', text: '#e0def4', dim: '#908caa', accent: '#c4a7e7',
            red: '#eb6f92', yellow: '#f6c177', green: '#95b1ac', blue: '#9ccfd8',
        }},
        {id: 'rose-pine-moon', name: 'Moon', palette: {
            background: '#232136', text: '#e0def4', dim: '#908caa', accent: '#c4a7e7',
            red: '#eb6f92', yellow: '#f6c177', green: '#95b1ac', blue: '#9ccfd8',
        }},
        {id: 'rose-pine-dawn', name: 'Dawn', palette: {
            background: '#faf4ed', text: '#464261', dim: '#797593', accent: '#907aa9',
            red: '#b4637a', yellow: '#ea9d34', green: '#6d8f89', blue: '#56949f',
        }},
    ]},
    {name: 'Everforest', themes: [
        {id: 'everforest-dark-hard', name: 'Dark, hard', palette: {...EVERFOREST_DARK, background: '#272e33'}},
        {id: 'everforest-dark', name: 'Dark, medium', palette: {...EVERFOREST_DARK, background: '#2d353b'}},
        {id: 'everforest-dark-soft', name: 'Dark, soft', palette: {...EVERFOREST_DARK, background: '#333c43'}},
        {id: 'everforest-light-hard', name: 'Light, hard', palette: {...EVERFOREST_LIGHT, background: '#fffbef'}},
        {id: 'everforest-light', name: 'Light, medium', palette: {...EVERFOREST_LIGHT, background: '#fdf6e3'}},
        {id: 'everforest-light-soft', name: 'Light, soft', palette: {...EVERFOREST_LIGHT, background: '#f3ead3'}},
    ]},
    {name: 'Kanagawa', themes: [
        {id: 'kanagawa-wave', name: 'Wave', palette: {
            background: '#1f1f28', text: '#dcd7ba', dim: '#727169', accent: '#7e9cd8',
            red: '#e46876', yellow: '#e6c384', green: '#98bb6c', blue: '#7fb4ca',
        }},
        {id: 'kanagawa-dragon', name: 'Dragon', palette: {
            background: '#181616', text: '#c5c9c5', dim: '#737c73', accent: '#8ba4b0',
            red: '#c4746e', yellow: '#c4b28a', green: '#8a9a7b', blue: '#8ba4b0',
        }},
        {id: 'kanagawa-lotus', name: 'Lotus (light)', palette: {
            background: '#f2ecbc', text: '#545464', dim: '#716e61', accent: '#4d699b',
            red: '#c84053', yellow: '#77713f', green: '#6f894e', blue: '#4d699b',
        }},
    ]},
    {name: 'Ayu', themes: [
        {id: 'ayu-dark', name: 'Dark', palette: {
            background: '#0b0e14', text: '#bfbdb6', dim: '#5c6773', accent: '#e6b450',
            red: '#f07178', yellow: '#ffb454', green: '#aad94c', blue: '#59c2ff',
        }},
        {id: 'ayu-mirage', name: 'Mirage', palette: {
            background: '#1f2430', text: '#cccac2', dim: '#707a8c', accent: '#ffcc66',
            red: '#f28779', yellow: '#ffd173', green: '#d5ff80', blue: '#73d0ff',
        }},
        {id: 'ayu-light', name: 'Light', palette: {
            background: '#f8f9fa', text: '#5c6166', dim: '#8a9199', accent: '#fa8d3e',
            red: '#f07171', yellow: '#f2ae49', green: '#6cbf49', blue: '#399ee6',
        }},
    ]},
    {name: 'GitHub', themes: [
        {id: 'github-dark', name: 'Dark', palette: {
            background: '#0d1117', text: '#f0f6fc', dim: '#9198a1', accent: '#58a6ff',
            red: '#ff7b72', yellow: '#d29922', green: '#3fb950', blue: '#58a6ff',
        }},
        {id: 'github-light', name: 'Light', palette: {
            background: '#ffffff', text: '#1f2328', dim: '#59636e', accent: '#0969da',
            red: '#cf222e', yellow: '#9a6700', green: '#116329', blue: '#0969da',
        }},
    ]},
    {name: 'Night Owl', themes: [
        {id: 'night-owl', name: 'Night Owl', palette: {
            background: '#011627', text: '#d6deeb', dim: '#637777', accent: '#7fdbca',
            red: '#ef5350', yellow: '#ecc48d', green: '#22da6e', blue: '#82aaff',
        }},
        {id: 'light-owl', name: 'Light Owl', palette: {
            background: '#fbfbfb', text: '#403f53', dim: '#989fb1', accent: '#994cc3',
            red: '#de3d3b', yellow: '#e0af02', green: '#08916a', blue: '#288ed7',
        }},
    ]},
    {name: 'Flexoki', themes: [
        {id: 'flexoki-dark', name: 'Dark', palette: {
            background: '#100f0f', text: '#cecdc3', dim: '#878580', accent: '#3aa99f',
            red: '#d14d41', yellow: '#d0a215', green: '#879a39', blue: '#4385be',
        }},
        {id: 'flexoki-light', name: 'Light', palette: {
            background: '#fffcf0', text: '#100f0f', dim: '#6f6e69', accent: '#24837b',
            red: '#af3029', yellow: '#ad8301', green: '#66800b', blue: '#205ea6',
        }},
    ]},
    {name: 'More', themes: [
        {id: 'monokai', name: 'Monokai', palette: {
            background: '#272822', text: '#e8e8e3', dim: '#75715e', accent: '#a6e22d',
            red: '#f92772', yellow: '#e6db74', green: '#a6e22d', blue: '#66d9ef',
        }},
        {id: 'nightfox', name: 'Nightfox', palette: {
            background: '#192330', text: '#cdcecf', dim: '#738091', accent: '#719cd6',
            red: '#c94f6d', yellow: '#dbc074', green: '#81b29a', blue: '#719cd6',
        }},
        {id: 'palenight', name: 'Palenight', palette: {
            background: '#292d3e', text: '#bfc7d5', dim: '#697098', accent: '#c792ea',
            red: '#ff5370', yellow: '#ffcb6b', green: '#c3e88d', blue: '#82b1ff',
        }},
        {id: 'synthwave-84', name: 'Synthwave ’84', palette: {
            background: '#262335', text: '#ffffff', dim: '#848bbd', accent: '#ff7edb',
            red: '#fe4450', yellow: '#fede5d', green: '#72f1b8', blue: '#03edf9',
        }},
        {id: 'zenburn', name: 'Zenburn', palette: {
            background: '#3f3f3f', text: '#dcdccc', dim: '#9fafaf', accent: '#f0dfaf',
            red: '#e37170', yellow: '#efef8f', green: '#7f9f7f', blue: '#8cd0d3',
        }},
    ]},
];

/**
 * @param {string} id - as it is in the settings
 * @returns {{id: string, name: string, palette: object}} that theme, or the usual one if there is none
 */
export function themeOf(id) {
    const all = FAMILIES.flatMap(({themes}) => themes);
    return all.find(theme => theme.id === id) ?? all.find(theme => theme.id === DEFAULT_THEME);
}
