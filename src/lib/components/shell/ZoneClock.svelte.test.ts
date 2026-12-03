import { render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ZoneClock from './ZoneClock.svelte';

/**
 * The line under the top bar: the time on the chosen zone's own clock, the zone's city and its distance from Greenwich, changing
 * with the minute; and, while no zone is chosen, a link to the section «Часовой пояс» of «Настройки».
 */

const props = (change: Partial<{ zone: string; chosen: boolean }> = {}) => ({
    lang: 'ru' as const,
    zone: 'Asia/Krasnoyarsk',
    chosen: true,
    ...change
});

beforeEach(() => {
    vi.useFakeTimers();
    // 07:05:20 UTC on 18 November 2026: 14:05 in Krasnoyarsk (UTC+7), 10:05 in Moscow (UTC+3).
    vi.setSystemTime(new Date('2026-11-18T07:05:20.000Z'));
});
afterEach(() => vi.useRealTimers());

describe('ZoneClock', () => {
    it('writes the time of the chosen zone, its city and its distance from Greenwich, with no link', () => {
        render(ZoneClock, { props: props() });

        expect(screen.getByTestId('zone-clock')).toHaveTextContent('14:05 · Красноярск, UTC+7');
        expect(screen.getByTestId('zone-clock')).toHaveAttribute('data-zone', 'Asia/Krasnoyarsk');
        expect(screen.queryByTestId('zone-clock-choose')).toBeNull();
    });

    it('says briefly that no zone was chosen and links to the section «Часовой пояс» of «Настройки»', () => {
        render(ZoneClock, { props: props({ zone: 'Europe/Moscow', chosen: false }) });

        expect(screen.getByTestId('zone-clock')).toHaveTextContent('10:05 · Москва, UTC+3 · часовой пояс не выбран');
        const link = screen.getByTestId('zone-clock-choose');
        expect(link).toHaveTextContent('часовой пояс не выбран');
        expect(link).toHaveAttribute('href', '/settings#settings-time');
    });

    it('changes with the minute, on the minute and not before, and follows a zone that is chosen later', async () => {
        const { rerender } = render(ZoneClock, { props: props() });
        expect(screen.getByTestId('zone-clock')).toHaveTextContent('14:05');

        await vi.advanceTimersByTimeAsync(39_000);
        expect(screen.getByTestId('zone-clock')).toHaveTextContent('14:05');

        await vi.advanceTimersByTimeAsync(1_000);
        expect(screen.getByTestId('zone-clock')).toHaveTextContent('14:06');

        await vi.advanceTimersByTimeAsync(60_000);
        expect(screen.getByTestId('zone-clock')).toHaveTextContent('14:07');

        await rerender(props({ zone: 'Europe/Moscow' }));
        expect(screen.getByTestId('zone-clock')).toHaveTextContent('10:07 · Москва, UTC+3');
    });

    it('stops its timer when it is taken away', () => {
        const { unmount } = render(ZoneClock, { props: props() });
        expect(vi.getTimerCount()).toBe(1);

        unmount();

        expect(vi.getTimerCount()).toBe(0);
    });
});
