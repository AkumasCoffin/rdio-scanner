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
 * Where a call goes among the calls waiting to play.
 *
 * Calls reach a listener in the order the server received them, and that is
 * not the order they happened in: a recorder uploads a transmission when it
 * ends, several at a time, so a long one lands after the short replies that
 * began later. Played as received, the reply comes before the question, and
 * the call marked as playing in the search list — which is ordered by time —
 * hops up and down it.
 *
 * So a waiting call is placed by its own time. It costs nothing: only calls
 * that were going to wait anyway are moved, and the one already playing is
 * never touched.
 */

export interface TimedCall {
    dateTime?: Date | string | number | null;
}

function timeOf(call: TimedCall): number {
    const at = call?.dateTime;

    if (at instanceof Date) {
        return at.getTime();
    }

    return at === undefined || at === null ? NaN : new Date(at).getTime();
}

/**
 * Joins newly received calls onto a newest-first list, each where its time
 * puts it.
 *
 * The search list is ordered by time, newest first, and so is each batch the
 * live update brings. Putting a batch on top of the list is only right when
 * everything in it is newer than everything loaded, and it often is not: a
 * long transmission is received after shorter ones that began later, so it
 * turns up in a later batch than they did and belongs below them. Stacked on
 * top instead, the list stops being in time order, and whatever plays through
 * it appears to jump around.
 *
 * Ordered as the server orders a page: by time, then by id, both descending.
 * A call with no usable time stays at the end it was given.
 */
export function mergeNewestFirst<T extends TimedCall & { id?: number }>(arrived: T[], loaded: T[]): T[] {
    const merged: T[] = [];

    const before = (a: T, b: T): boolean => {
        const ta = timeOf(a);
        const tb = timeOf(b);

        if (ta !== tb) {
            return ta > tb;
        }

        return (a.id ?? 0) > (b.id ?? 0);
    };

    let i = 0;
    let j = 0;

    while (i < arrived.length && j < loaded.length) {
        // An unreadable time compares false both ways; the arrival goes first,
        // which is where it went before any of this.
        merged.push(before(loaded[j], arrived[i]) ? loaded[j++] : arrived[i++]);
    }

    return merged.concat(arrived.slice(i), loaded.slice(j));
}

/**
 * The index at which `call` belongs in `queue`.
 *
 * Walks back from the end past every waiting call that started later. A call
 * with the same time as one already waiting goes after it, so calls that tie
 * keep the order they arrived in. A call with no usable time goes last, and
 * one already waiting without a time is never overtaken.
 *
 * `pinned` says which waiting calls must not be overtaken at all — the ones a
 * listener asked to hear next.
 */
export function queuePosition<T extends TimedCall>(queue: T[], call: T, pinned?: (waiting: T) => boolean): number {
    const at = timeOf(call);

    let index = queue.length;

    while (index > 0) {
        const waiting = queue[index - 1];

        if (pinned?.(waiting) || !(timeOf(waiting) > at)) {
            break;
        }

        index--;
    }

    return index;
}
