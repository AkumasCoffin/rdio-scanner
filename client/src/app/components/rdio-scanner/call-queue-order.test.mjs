/*
 * Copyright (C) 2019-2026 Chrystian Huot <chrystian.huot@saubeo.solutions>
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>
 */

/*
 * Run with: npm test
 *
 * The live queue plays calls in the order they happened, not the order they
 * were received. A regression here is silent: everything still plays, only
 * shuffled.
 */

import assert from 'node:assert/strict';
import test from 'node:test';

import { mergeNewestFirst, queuePosition } from './call-queue-order.ts';

test('a call received late joins the list where its time puts it', () => {
    const at = (seconds, id) => ({ id, dateTime: new Date(Date.UTC(2026, 0, 1, 12, 0, seconds)) });

    // Loaded newest first; then a batch holding one newer call and one that
    // began before a row already showing.
    const merged = mergeNewestFirst([at(40, 5), at(15, 4)], [at(30, 3), at(20, 2), at(10, 1)]);

    assert.deepEqual(merged.map((c) => c.id), [5, 3, 2, 4, 1]);
});

test('calls at the same time are listed by id, newest first', () => {
    const at = (id) => ({ id, dateTime: '2026-01-01T12:00:00Z' });

    assert.deepEqual(mergeNewestFirst([at(3)], [at(4), at(2)]).map((c) => c.id), [4, 3, 2]);
});

test('a batch that is all newer simply goes on top', () => {
    const at = (seconds, id) => ({ id, dateTime: new Date(Date.UTC(2026, 0, 1, 12, 0, seconds)) });

    assert.deepEqual(mergeNewestFirst([at(50, 3), at(40, 2)], [at(30, 1)]).map((c) => c.id), [3, 2, 1]);
    assert.deepEqual(mergeNewestFirst([at(50, 3)], []).map((c) => c.id), [3]);
});

const at = (seconds, id) => ({ id, dateTime: new Date(Date.UTC(2026, 0, 1, 12, 0, seconds)) });

function enqueue(queue, call, pinned) {
    queue.splice(queuePosition(queue, call, pinned), 0, call);
    return queue;
}

test('a call that started earlier goes ahead of the ones waiting', () => {
    const queue = [at(10, 1), at(20, 2)];

    enqueue(queue, at(5, 3));
    enqueue(queue, at(15, 4));
    enqueue(queue, at(30, 5));

    assert.deepEqual(queue.map((c) => c.id), [3, 1, 4, 2, 5]);
});

test('calls with the same time keep the order they arrived in', () => {
    const queue = [at(10, 1)];

    enqueue(queue, at(10, 2));
    enqueue(queue, at(10, 3));

    assert.deepEqual(queue.map((c) => c.id), [1, 2, 3]);
});

test('times sent as text are read as times', () => {
    const queue = [{ id: 1, dateTime: '2026-01-01T12:00:20Z' }];

    enqueue(queue, { id: 2, dateTime: '2026-01-01T12:00:05.500Z' });

    assert.deepEqual(queue.map((c) => c.id), [2, 1]);
});

test('a call without a usable time goes last and is not overtaken', () => {
    const queue = [at(10, 1)];

    enqueue(queue, { id: 2 });
    enqueue(queue, { id: 3, dateTime: 'not a date' });
    enqueue(queue, at(5, 4));

    assert.deepEqual(queue.map((c) => c.id), [1, 2, 3, 4]);
});

test('a call the listener asked for next is never overtaken', () => {
    const asked = at(50, 1);
    const queue = [asked, at(20, 2)];

    enqueue(queue, at(5, 3), (c) => c === asked);

    assert.deepEqual(queue.map((c) => c.id), [1, 3, 2]);
});
