import assert from 'node:assert/strict';
import {test} from 'node:test';

import {arrange} from '../../src/present/arrangement.js';

// The second monitor, with a top bar of 40 pixels.
const MONITOR = {
    whole: {x: 1000, y: 0, width: 1600, height: 900},
    free: {x: 1000, y: 40, width: 1600, height: 860},
};

/**
 * @param {string} place - where it goes by name
 * @param {{x: number, y: number}} [dropped] - where someone dragged it
 * @returns {object} a panel of 400 by 200 pixels
 */
function panel(place, dropped) {
    return {place, size: {width: 400, height: 200}, dropped};
}

test('panels with the same place are one below the other', () => {
    assert.deepEqual(arrange([panel('top right'), panel('top right')], MONITOR),
        [{x: 2184, y: 56}, {x: 2184, y: 272}]);
});

test('a panel stays where someone dragged it, and the others close up', () => {
    assert.deepEqual(arrange([panel('top right', {x: 100, y: 500}), panel('top right')], MONITOR),
        [{x: 1100, y: 500}, {x: 2184, y: 56}]);
});

test('the others do not move below a panel that was only dragged a little', () => {
    assert.deepEqual(arrange([panel('top right', {x: 1100, y: 80}), panel('top right')], MONITOR),
        [{x: 2100, y: 80}, {x: 2184, y: 272}]);
});

test('a panel that was dragged over the edge comes back', () => {
    assert.deepEqual(arrange([panel('center', {x: -50, y: 0})], MONITOR), [{x: 1000, y: 40}]);
    assert.deepEqual(arrange([panel('center', {x: 1500, y: 880})], MONITOR), [{x: 2200, y: 700}]);
});

test('one with an area of its own can be dragged too', () => {
    const half = {area: [0, 0, 50, 100], size: {width: 776, height: 828}};
    assert.deepEqual(arrange([half], MONITOR), [{x: 1016, y: 56}]);
    assert.deepEqual(arrange([{...half, dropped: {x: 300, y: 50}}], MONITOR), [{x: 1300, y: 50}]);
});
