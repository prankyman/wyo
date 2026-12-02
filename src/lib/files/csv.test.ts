import { describe, expect, it } from 'vitest';
import { toCsv } from './csv';

describe('toCsv', () => {
    it('writes a BOM, CRLF line endings and a trailing newline', () => {
        const csv = toCsv(['id', 'slug'], [['c1', 'charcoal']]);

        expect(csv).toBe('\ufeffid,slug\r\nc1,charcoal\r\n');
    });

    it.each([
        ['plain', 'charcoal', 'charcoal'],
        ['comma', 'grey, dark', '"grey, dark"'],
        ['quote', 'say "hi"', '"say ""hi"""'],
        ['newline', 'line1\nline2', '"line1\nline2"'],
        ['cyrillic', 'Тёмно-синий', 'Тёмно-синий']
    ])('quotes a %s value as %s', (_label, value, expected) => {
        expect(toCsv(['name'], [[value]])).toBe(`\ufeffname\r\n${expected}\r\n`);
    });

    it.each([
        ['null', null, ''],
        ['undefined', undefined, ''],
        ['number', 3, '3'],
        ['boolean', false, 'false'],
        ['date', new Date('2026-09-05T10:00:00.000Z'), '2026-09-05T10:00:00.000Z']
    ])('serialises a %s cell', (_label, value, expected) => {
        expect(toCsv(['v'], [[value]])).toBe(`\ufeffv\r\n${expected}\r\n`);
    });

    it('splits by `;` when asked, quoting a value that holds a semicolon and leaving a comma bare', () => {
        const csv = toCsv(['name', 'quantity'], [['a;b', '1,5']], ';');

        expect(csv).toBe('\ufeffname;quantity\r\n"a;b";1,5\r\n');
    });

    it('emits only the header when there are no rows', () => {
        expect(toCsv(['id'], [])).toBe('\ufeffid\r\n');
    });
});
