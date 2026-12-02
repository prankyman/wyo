import { toCsv } from '$lib/files/csv';
import { CsvParseError, decodeCsv, detectDelimiter, parseCsv } from '$lib/files/csv-parse';
import { describe, expect, it } from 'vitest';

const encoder = new TextEncoder();

describe('decodeCsv', () => {
    it('strips the BOM our own export writes so the first column keeps its name', () => {
        const csv = toCsv(['id', 'slug'], [['clr_1', 'charcoal']]);

        expect(decodeCsv(encoder.encode(csv)).startsWith('id,slug')).toBe(true);
    });

    it('refuses a file that is not UTF-8 rather than storing mojibake', () => {
        // «Графит» in Windows-1251, which is what Excel writes for plain "CSV" on a
        // Russian system: valid bytes, invalid UTF-8.
        const cp1251 = new Uint8Array([0xc3, 0xf0, 0xe0, 0xf4, 0xe8, 0xf2]);

        expect(() => decodeCsv(cp1251)).toThrow(CsvParseError);
        expect(() => decodeCsv(cp1251)).toThrow('files.csv.notUtf8');
    });
});

describe('detectDelimiter', () => {
    it.each([
        ['article,name,size\nDRESS-RED,dress,42', ','],
        ['article;name;size\nDRESS-RED;dress;42', ';'],
        ['id\tslug\themclr\n1\t2\t3', '\t'],
        ['"id,with,commas";slug\n1;2', ';']
    ])('reads the delimiter of %s as %s', (text, expected) => {
        expect(detectDelimiter(text)).toBe(expected);
    });

    it('falls back to a comma for a single-column file', () => {
        expect(detectDelimiter('slug\ncharcoal')).toBe(',');
    });
});

describe('parseCsv', () => {
    it('round-trips what toCsv writes, quotes and all', () => {
        const csv = toCsv(
            ['id', 'name_ru', 'note'],
            [
                ['clr_1', 'Графит, тёмный', 'He said "no"'],
                ['clr_2', 'Белый', 'line\nbreak']
            ]
        );

        const result = parseCsv(decodeCsv(encoder.encode(csv)));

        expect(result.header).toEqual(['id', 'name_ru', 'note']);
        expect(result.records.map((record) => record.cells)).toEqual([
            ['clr_1', 'Графит, тёмный', 'He said "no"'],
            ['clr_2', 'Белый', 'line\nbreak']
        ]);
    });

    it.each([
        ['CRLF', 'id,slug\r\nclr_1,charcoal\r\nclr_2,sand\r\n'],
        ['LF', 'id,slug\nclr_1,charcoal\nclr_2,sand\n'],
        ['CR', 'id,slug\rclr_1,charcoal\rclr_2,sand\r']
    ])('accepts %s line endings', (_name, text) => {
        expect(parseCsv(text).records.map((record) => record.cells[1])).toEqual(['charcoal', 'sand']);
    });

    it('numbers records by the physical line they start on, counting quoted newlines', () => {
        const text = 'id,name\nclr_1,"two\nlines"\nclr_2,plain\n';

        expect(parseCsv(text).records.map((record) => record.line)).toEqual([2, 4]);
    });

    it('keeps a ragged row intact rather than guessing which column went missing', () => {
        const result = parseCsv('id,slug,hex\nclr_1,charcoal\n');

        expect(result.records[0].cells).toEqual(['clr_1', 'charcoal']);
        expect(result.records[0].cells.length).not.toBe(result.header.length);
    });

    it('ignores blank lines between records', () => {
        expect(parseCsv('id,slug\n\nclr_1,charcoal\n\n').records).toHaveLength(1);
    });

    it.each([
        ['an empty document', '', 'files.csv.emptyFile'],
        ['an unterminated quote', 'id,slug\nclr_1,"charcoal\n', 'files.csv.unterminatedQuote']
    ])('refuses %s', (_name, text, key) => {
        expect(() => parseCsv(text)).toThrow(key);
    });

    it('reads a semicolon file with a comma inside a quoted cell, as Excel writes it', () => {
        const result = parseCsv('id;name_ru\nclr_1;"Графит, тёмный"\n');

        expect(result.delimiter).toBe(';');
        expect(result.records[0].cells).toEqual(['clr_1', 'Графит, тёмный']);
    });
});
