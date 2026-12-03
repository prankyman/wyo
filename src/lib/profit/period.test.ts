import { afterEach, describe, expect, it } from 'vitest';
import { DEFAULT_ZONE, setDisplayZone } from '$lib/i18n/format-date';
import { PERIOD_PRESETS, dayText, periodOf, presetOf, zoneToday } from './period';

/** 18 November 2026, midday, local time: a Wednesday in the middle of a month. */
const TODAY = new Date('2026-11-18T12:00:00');

describe('dayText', () => {
    it('writes the local calendar day as YYYY-MM-DD, with the month and the day padded', () => {
        expect(dayText(new Date('2026-01-05T12:00:00'))).toBe('2026-01-05');
        expect(dayText(new Date('2026-12-31T12:00:00'))).toBe('2026-12-31');
    });
});

describe('periodOf', () => {
    it.each([
        ['yesterday', { from: '2026-11-17', to: '2026-11-17' }],
        ['week', { from: '2026-11-12', to: '2026-11-18' }],
        ['month30', { from: '2026-10-20', to: '2026-11-18' }],
        ['thisMonth', { from: '2026-11-01', to: '2026-11-18' }],
        ['lastMonth', { from: '2026-10-01', to: '2026-10-31' }]
    ] as const)('counts the period «%s» from today, the 18th of November', (preset, period) => {
        expect(periodOf(preset, TODAY)).toEqual(period);
    });

    it('goes back over the turn of the year, and over a February of 28 days', () => {
        const january = new Date('2027-01-02T12:00:00');
        expect(periodOf('yesterday', january)).toEqual({ from: '2027-01-01', to: '2027-01-01' });
        expect(periodOf('week', january)).toEqual({ from: '2026-12-27', to: '2027-01-02' });
        expect(periodOf('lastMonth', january)).toEqual({ from: '2026-12-01', to: '2026-12-31' });
        expect(periodOf('lastMonth', new Date('2027-03-10T12:00:00'))).toEqual({
            from: '2027-02-01',
            to: '2027-02-28'
        });
    });
});

describe('presetOf', () => {
    it('names the preset a period is, and says custom for any other period', () => {
        expect(presetOf('2026-10-20', '2026-11-18', TODAY)).toBe('month30');
        expect(presetOf('2026-11-17', '2026-11-17', TODAY)).toBe('yesterday');
        expect(presetOf('2026-10-01', '2026-10-31', TODAY)).toBe('lastMonth');
        expect(presetOf('2026-11-01', '2026-11-18', TODAY)).toBe('thisMonth');
        expect(presetOf('2026-11-12', '2026-11-18', TODAY)).toBe('week');
        expect(presetOf('2026-11-02', '2026-11-18', TODAY)).toBe('custom');
    });

    it('lists the presets in the order the picker draws them', () => {
        expect(PERIOD_PRESETS).toEqual(['yesterday', 'week', 'month30', 'thisMonth', 'lastMonth']);
    });
});

describe('zoneToday', () => {
    afterEach(() => setDisplayZone(DEFAULT_ZONE));

    // 18 November 2026, 20:30 UTC: 23:30 on the 18th in Moscow (UTC+3), 22:30 on the 18th in Kaliningrad (UTC+2), but 03:30 on the
    // 19th in Novosibirsk (UTC+7) and 06:30 on the 19th in Vladivostok (UTC+10).
    const LATE = new Date('2026-11-18T20:30:00.000Z');

    it.each([
        ['Europe/Moscow', '2026-11-18'],
        ['Europe/Kaliningrad', '2026-11-18'],
        ['Asia/Novosibirsk', '2026-11-19'],
        ['Asia/Vladivostok', '2026-11-19']
    ])('is the calendar day of the zone %s at the same moment: %s', (zone, day) => {
        setDisplayZone(zone);
        expect(dayText(zoneToday(LATE))).toBe(day);
    });

    it("is Moscow's day until a zone is chosen, and returns midday so the presets count from it as from any day", () => {
        const today = zoneToday(LATE);

        expect(today.getHours()).toBe(12);
        expect(periodOf('week', today)).toEqual({ from: '2026-11-12', to: '2026-11-18' });

        setDisplayZone('Asia/Novosibirsk');
        expect(periodOf('week', zoneToday(LATE))).toEqual({ from: '2026-11-13', to: '2026-11-19' });
        expect(presetOf('2026-11-19', '2026-11-19', zoneToday(LATE))).toBe('custom');
        expect(presetOf('2026-11-18', '2026-11-18', zoneToday(LATE))).toBe('yesterday');
    });

    it('counts from the present moment when it is given none', () => {
        expect(dayText(zoneToday())).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    });
});
