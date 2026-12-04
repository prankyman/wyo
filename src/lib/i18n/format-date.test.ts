import { afterEach, describe, expect, it } from 'vitest';
import {
    DATE_FORMAT,
    DATE_FORMAT_LONG,
    DATE_TIME_FORMAT,
    DEFAULT_ZONE,
    displayZone,
    formatDate,
    formatDateParts,
    formatDateTime,
    formatIsoDay,
    formatIsoDayNumeric,
    setDisplayZone
} from './format-date';

const iso = '2026-09-07T12:05:00.000Z';
const date = new Date(iso);
/** The moment of `iso` in Moscow (UTC+3), the zone wyo counts in until the owner chooses one. */
const MOSCOW = { timeZone: 'Europe/Moscow' };

afterEach(() => setDisplayZone(DEFAULT_ZONE));

// `locale` is required: it used to default to the cold-start language, which printed a page's dates in the wrong one.
describe('format-date', () => {
    it('formats a date with the preset options, from an ISO string or a Date alike', () => {
        expect(formatDate(iso, 'ru')).toBe(date.toLocaleDateString('ru', { ...DATE_FORMAT, ...MOSCOW }));
        expect(formatDate(date, 'ru')).toBe(formatDate(iso, 'ru'));
    });

    it('formats a date-time with the preset options', () => {
        expect(formatDateTime(iso, 'ru')).toBe(date.toLocaleString('ru', { ...DATE_TIME_FORMAT, ...MOSCOW }));
    });

    it('takes the options it is given instead of the preset', () => {
        expect(formatDate(iso, 'ru', DATE_FORMAT_LONG)).toBe(
            date.toLocaleDateString('ru', { ...DATE_FORMAT_LONG, ...MOSCOW })
        );
    });

    it('dates the same instant differently in two languages', () => {
        expect(formatDate(iso, 'en')).not.toBe(formatDate(iso, 'ru'));
    });

    it('cuts a date into the pieces the language writes, in its own order', () => {
        const kinds = (locale: string) =>
            formatDateParts(iso, locale, { day: '2-digit', month: '2-digit', year: 'numeric', timeZone: 'UTC' })
                .filter((part) => part.type !== 'literal')
                .map((part) => part.type);

        expect(kinds('ru')).toEqual(['day', 'month', 'year']);
        expect(kinds('en')).toEqual(['month', 'day', 'year']);
    });

    it('writes a calendar day the same in every time zone', () => {
        expect(formatIsoDay('2026-09-07', 'ru')).toBe(
            new Date('2026-09-07T00:00:00.000Z').toLocaleDateString('ru', { ...DATE_FORMAT, timeZone: 'UTC' })
        );
        expect(formatIsoDay('2026-09-07', 'ru')).toContain('07');
    });

    it('writes a calendar day in digits, «11.09.2024», in the order the language writes them, whatever zone is chosen', () => {
        expect(formatIsoDayNumeric('2024-09-11', 'ru')).toBe('11.09.2024');
        setDisplayZone('Pacific/Kiritimati');
        expect(formatIsoDayNumeric('2024-09-11', 'ru')).toBe('11.09.2024');
    });

    it('writes every moment in Moscow until a zone is chosen, and in the chosen zone afterwards', () => {
        expect(displayZone()).toBe('Europe/Moscow');
        expect(formatDateTime(iso, 'ru')).toContain('15:05');

        setDisplayZone('Asia/Novosibirsk');
        expect(displayZone()).toBe('Asia/Novosibirsk');
        expect(formatDateTime(iso, 'ru')).toContain('19:05');
        expect(
            formatDateParts(iso, 'ru', { hour: '2-digit', minute: '2-digit' }).find((part) => part.type === 'hour')
                ?.value
        ).toBe('19');
    });

    it('moves the day of a moment late in the evening of one zone to the next day of a zone further east', () => {
        const lateEvening = '2026-09-07T20:30:00.000Z';
        expect(formatDate(lateEvening, 'ru', { day: '2-digit', month: '2-digit' })).toBe('07.09');

        setDisplayZone('Asia/Vladivostok');
        expect(formatDate(lateEvening, 'ru', { day: '2-digit', month: '2-digit' })).toBe('08.09');
    });

    it('lets a time zone named by the caller win over the chosen one', () => {
        setDisplayZone('Asia/Novosibirsk');

        expect(formatDateTime(iso, 'ru', { ...DATE_TIME_FORMAT, timeZone: 'UTC' })).toContain('12:05');
        expect(
            formatDateParts(iso, 'ru', { hour: '2-digit', timeZone: 'UTC' }).find((part) => part.type === 'hour')?.value
        ).toBe('12');
    });

    it('keeps a calendar day the day it is, whatever zone is chosen', () => {
        const before = formatIsoDay('2026-09-07', 'ru');
        setDisplayZone('Pacific/Honolulu');
        expect(formatIsoDay('2026-09-07', 'ru')).toBe(before);
        setDisplayZone('Pacific/Kiritimati');
        expect(formatIsoDay('2026-09-07', 'ru')).toBe(before);
    });

    it('keeps the zone it had when it is given a name no zone has, so that no page stops drawing', () => {
        setDisplayZone('Asia/Novosibirsk');
        setDisplayZone('Not/AZone');

        expect(displayZone()).toBe('Asia/Novosibirsk');
        expect(formatDateTime(iso, 'ru')).toContain('19:05');
    });
});
