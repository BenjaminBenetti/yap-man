import assert from 'node:assert/strict';
import {test} from 'node:test';

import {contrast, fade, mix, readable} from '../../src/theme/color.js';
import {colorsOf} from '../../src/theme/colors.js';
import {DEFAULT_THEME, FAMILIES, themeOf} from '../../src/theme/palettes.js';

const THEMES = FAMILIES.flatMap(({themes}) => themes);
const NAMES = ['background', 'text', 'dim', 'accent', 'red', 'yellow', 'green', 'blue'];

test('colors are mixed, faded and compared', () => {
    assert.equal(mix('#000000', '#ffffff', 0.5), '#808080');
    assert.equal(mix('#0d0d0c', '#aca591', 0), '#0d0d0c');
    assert.equal(fade('#e9b949', 0.2), 'rgba(233, 185, 73, 0.2)');
    assert.equal(Math.round(contrast('#000000', '#ffffff')), 21);
    assert.equal(contrast('#282828', '#282828'), 1);
});

test('a color only changes if it cannot be read', () => {
    assert.equal(readable('#fabd2f', '#282828', '#ffffff', 3), '#fabd2f');
    const clearer = readable('#4c566a', '#2e3440', '#d8dee9', 4);
    assert.notEqual(clearer, '#4c566a');
    assert.ok(contrast(clearer, '#2e3440') >= 4);
});

test('each theme has an ID of its own and all of its colors', () => {
    assert.equal(new Set(THEMES.map(({id}) => id)).size, THEMES.length);
    for (const {id, name, palette} of THEMES) {
        assert.match(id, /^[a-z0-9-]+$/);
        assert.ok(name, id);
        for (const each of NAMES)
            assert.match(palette[each] ?? '', /^#[0-9a-f]{6}$/, `${each} of ${id}`);
    }
});

test('everything can be read with each theme', () => {
    for (const {id, palette} of THEMES) {
        const colors = colorsOf(palette);
        const check = (color, background, least) => assert.ok(contrast(colors[color], background) >= least,
            `${color} of ${id}: ${contrast(colors[color], background).toFixed(2)}`);
        check('text', colors.raised, 4.2);
        check('dim', colors.background, 4);
        for (const color of ['accent', 'red', 'yellow', 'green', 'blue', 'code'])
            check(color, colors.background, 3);
        check('onAccent', colors.accent, 3);
        check('barRed', '#000000', 4.5);
        check('barYellow', '#000000', 4.5);
    }
});

test('Gruvbox is there dark and light, in each contrast', () => {
    const backgrounds = ['dark-hard', 'dark', 'dark-soft', 'light-hard', 'light', 'light-soft']
        .map(variant => themeOf(`gruvbox-${variant}`).palette.background);
    assert.deepEqual(backgrounds, ['#1d2021', '#282828', '#32302f', '#f9f5d7', '#fbf1c7', '#f2e5bc']);
});

test('a theme that is not there is the usual one', () => {
    assert.equal(themeOf('no-such-theme').id, DEFAULT_THEME);
    assert.equal(themeOf('').id, DEFAULT_THEME);
});
