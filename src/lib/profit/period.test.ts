import { describe, expect, it } from 'vitest';
import { PERIOD_PRESETS, dayText, periodOf, presetOf } from './period';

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
