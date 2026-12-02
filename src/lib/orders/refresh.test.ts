import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { accountsToRefresh, minutesUntil, rereadAfterRefresh } from './refresh';

describe('the minutes until «Обновить» may be pressed again', () => {
    it.each([
        ['no time is given', undefined, 0],
        ['the time has passed', '2026-11-18T11:59:00', 0],
        ['it is the very time', '2026-11-18T12:00:00', 0],
        ['10 seconds are left, rounded up to a whole minute', '2026-11-18T12:00:10', 1],
        ['exactly 4 minutes are left', '2026-11-18T12:04:00', 4],
        ['4 minutes and a second are left', '2026-11-18T12:04:01', 5]
    ])('is right when %s', (_case, next, minutes) => {
        expect(minutesUntil(next, new Date('2026-11-18T12:00:00'))).toBe(minutes);
    });
});

describe('whether «Обновить» has an account to read', () => {
    it.each([
        ['an account that works', ['working'], true],
        ['an account whose key is about to expire', ['disabled', 'key_expiring'], true],
        ['an account that cannot connect, which wyo keeps trying', ['no_connection'], true],
        ['only accounts that are switched off or whose key was refused', ['disabled', 'key_refused'], false],
        ['no account', [], false]
    ])('is %s: %s', (_case, states, expected) => {
        expect(accountsToRefresh(states.map((state) => ({ state })))).toBe(expected);
    });
});

describe('reading a page again after «Обновить»', () => {
    beforeEach(() => vi.useFakeTimers());
    afterEach(() => vi.useRealTimers());

    it('reads again 3 and 10 seconds after the press, when the first answers of the jobs are in, and not before', () => {
        const reread = vi.fn();
        rereadAfterRefresh(reread);

        vi.advanceTimersByTime(2_999);
        expect(reread).not.toHaveBeenCalled();
        vi.advanceTimersByTime(1);
        expect(reread).toHaveBeenCalledTimes(1);
        vi.advanceTimersByTime(7_000);
        expect(reread).toHaveBeenCalledTimes(2);
        vi.advanceTimersByTime(60_000);
        expect(reread).toHaveBeenCalledTimes(2);
    });

    it('reads no more when the page is left: the function it returns cancels the readings still to come', () => {
        const reread = vi.fn();
        const cancel = rereadAfterRefresh(reread);

        vi.advanceTimersByTime(3_000);
        cancel();
        vi.advanceTimersByTime(60_000);

        expect(reread).toHaveBeenCalledTimes(1);
    });
});
