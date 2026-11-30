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
