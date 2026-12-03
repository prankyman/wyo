import { describe, expect, it } from 'vitest';
import { zoneCity, zoneClockText, zoneLabel, zoneOffsetText } from './zone';

/** 18 November 2026, midday UTC: no change of the clock near it in any zone below. */
const NOON = new Date('2026-11-18T12:00:00.000Z');

describe('zoneOffsetText', () => {
    it.each([
        ['Europe/Moscow', 'UTC+3'],
        ['Asia/Novosibirsk', 'UTC+7'],
        ['Europe/Kaliningrad', 'UTC+2'],
        ['Asia/Kolkata', 'UTC+5:30'],
        ['America/Sao_Paulo', 'UTC-3'],
        ['UTC', 'UTC']
    ])('writes the distance of %s from Greenwich as %s', (zone, text) => {
        expect(zoneOffsetText(zone, NOON)).toBe(text);
    });

    it('is counted for the moment asked, so a zone that changes its clock is followed', () => {
        expect(zoneOffsetText('Europe/London', new Date('2026-01-15T12:00:00.000Z'))).toBe('UTC');
        expect(zoneOffsetText('Europe/London', new Date('2026-07-15T12:00:00.000Z'))).toBe('UTC+1');
    });

    it('writes the name itself for a name no zone has, so that nothing stops drawing', () => {
        expect(zoneOffsetText('Not/AZone', NOON)).toBe('Not/AZone');
    });
});

describe('zoneCity', () => {
    it('is the city wyo has a text for', () => {
        expect(zoneCity('Asia/Omsk', 'ru')).toBe('Омск');
        expect(zoneCity('Europe/Moscow', 'ru')).toBe('Москва');
    });

    it('falls back to the short name Intl gives the zone when wyo has no text for it: the country, or the city in a country of several zones', () => {
        expect(zoneCity('Asia/Tokyo', 'ru')).toBe('Япония');
        expect(zoneCity('Europe/Berlin', 'ru')).toBe('Германия');
        expect(zoneCity('America/Los_Angeles', 'ru')).toBe('Лос-Анджелес');
        expect(zoneCity('Asia/Almaty', 'ru')).toBe('Алматы');
    });

    it('writes the name itself for a name no zone has', () => {
        expect(zoneCity('Not/AZone', 'ru')).toBe('Not/AZone');
    });
});

describe('zoneLabel and zoneClockText', () => {
    it('writes a zone in the drop-down as «city (UTC offset)»', () => {
        expect(zoneLabel('Asia/Krasnoyarsk', 'ru', NOON)).toBe('Красноярск (UTC+7)');
    });

    it("writes the line under the header as «time · city, UTC offset», the time being the zone's own", () => {
        expect(zoneClockText('Asia/Krasnoyarsk', 'ru', new Date('2026-11-18T07:05:00.000Z'))).toBe(
            '14:05 · Красноярск, UTC+7'
        );
        expect(zoneClockText('Europe/Moscow', 'ru', new Date('2026-11-18T21:30:00.000Z'))).toBe(
            '00:30 · Москва, UTC+3'
        );
    });
});
