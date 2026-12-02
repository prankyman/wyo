import { buildZip } from '$test/support/zip';
import { describe, expect, it, vi } from 'vitest';
import writeXlsxFile from 'write-excel-file/browser';
import { IMPORT_MAX_BYTES, IMPORT_MAX_ROWS, IMPORT_MAX_UNPACKED_BYTES } from './import-limits';
import { readSpreadsheetFile } from './spreadsheet-read';

/**
 * The browser's workbook reader runs in a Web Worker, which this test run has none of; the Node entry point of the same library
 * reads the same bytes the same way, so it stands in for it here. That the worker is bundled into the wyo interface and fetched
 * only from the wyo server is proved by a browser test.
 */
vi.mock('read-excel-file/browser', async () => {
    const node = await import('read-excel-file/node');
    return {
        readSheet: (input: ArrayBuffer, options: { parseNumber: (value: string) => string }) =>
            node.readSheet(Buffer.from(input), options)
    };
});

const encoder = new TextEncoder();
const csvFile = (text: string) => new Blob([encoder.encode(text)]);

async function workbook(rows: (string | number | Date | null)[][]): Promise<Blob> {
    return writeXlsxFile(
        rows.map((row) =>
            row.map((value) => {
                if (value instanceof Date) return { value, type: Date, format: 'dd.mm.yyyy' };
                return value;
            })
        )
    ).toBlob();
}

describe('readSpreadsheetFile — a CSV file', () => {
    it('reads a semicolon file as Excel saves it: the header, the rows with the line each stands on, every cell trimmed', async () => {
        const read = await readSpreadsheetFile(csvFile('\ufeffАртикул;Цена\r\nA-1; 10,5 \r\n\r\n"A;2";7\r\n'));

        expect(read).toEqual({
            ok: true,
            format: 'csv',
            header: ['Артикул', 'Цена'],
            rows: [
                { line: 2, cells: ['A-1', '10,5'] },
                { line: 4, cells: ['A;2', '7'] }
            ]
        });
    });

    it.each([
        ['an empty file', new Blob([]), 'files.read.fileRequired'],
        ['a file of blank lines only', csvFile('  \n \n'), 'files.csv.emptyFile'],
        ['a file saved as Windows-1251', new Blob([new Uint8Array([0xc3, 0xf0, 0xe0, 0xf4])]), 'files.csv.notUtf8'],
        ['a quote that is never closed', csvFile('a,b\n1,"2\n'), 'files.csv.unterminatedQuote']
    ])('refuses %s', async (_what, file, messageKey) => {
        expect(await readSpreadsheetFile(file)).toEqual({ ok: false, messageKey });
    });
});

describe('readSpreadsheetFile — an Excel workbook', () => {
    it('reads the header and the rows with their lines, empty rows left out, numbers as the text Excel stored, dates as dates', async () => {
        const file = await workbook([
            ['Штрихкод', 'Себестоимость', 'Действует с'],
            [null, null, null],
            ['4601234567890', 0.3, new Date('2026-12-02T12:00:00.000Z')],
            ['A-2', ' 15 ', null]
        ]);

        expect(await readSpreadsheetFile(file)).toEqual({
            ok: true,
            format: 'xlsx',
            header: ['Штрихкод', 'Себестоимость', 'Действует с'],
            rows: [
                { line: 3, cells: ['4601234567890', '0.3', new Date('2026-12-02T12:00:00.000Z')] },
                { line: 4, cells: ['A-2', '15', null] }
            ]
        });
    });

    it('refuses a workbook with nothing in it', async () => {
        expect(await readSpreadsheetFile(await workbook([[null]]))).toEqual({
            ok: false,
            messageKey: 'files.csv.emptyFile'
        });
    });

    it('refuses a zip that is not a workbook, and a zip no reader could walk', async () => {
        const notAWorkbook = new Blob([buildZip([{ name: 'notes.xml', content: encoder.encode('<notes/>') }])]);
        const cutShort = new Blob([
            buildZip([{ name: 'notes.xml', content: encoder.encode('<notes/>') }]).subarray(0, 40)
        ]);

        expect(await readSpreadsheetFile(notAWorkbook)).toEqual({ ok: false, messageKey: 'files.read.badFormat' });
        expect(await readSpreadsheetFile(cutShort)).toEqual({ ok: false, messageKey: 'files.read.badFormat' });
    });
});

describe('readSpreadsheetFile — the limits', () => {
    it('refuses a file over 5 MB before it reads one byte of it', async () => {
        const file = new Blob([new Uint8Array(IMPORT_MAX_BYTES + 1)]);

        expect(await readSpreadsheetFile(file)).toEqual({ ok: false, messageKey: 'files.read.fileTooLarge' });
    });

    it('refuses a small workbook that unpacks past 25 MB, before the workbook reader sees it', async () => {
        const bomb = buildZip([
            { name: 'xl/worksheets/sheet1.xml', content: new Uint8Array(IMPORT_MAX_UNPACKED_BYTES + 1).fill(0x20) }
        ]);

        expect(bomb.length).toBeLessThan(IMPORT_MAX_BYTES);
        expect(await readSpreadsheetFile(new Blob([bomb]))).toEqual({
            ok: false,
            messageKey: 'files.read.fileTooLarge'
        });
    });

    it('takes 10 000 data rows and refuses the 10 001st, telling to split the file', async () => {
        const rows = (count: number) =>
            `code\r\n${Array.from({ length: count }, (_, row) => `A-${row}`).join('\r\n')}\r\n`;

        const atTheLimit = await readSpreadsheetFile(csvFile(rows(IMPORT_MAX_ROWS)));
        const overTheLimit = await readSpreadsheetFile(csvFile(rows(IMPORT_MAX_ROWS + 1)));

        expect(atTheLimit.ok && atTheLimit.rows).toHaveLength(10_000);
        expect(overTheLimit).toEqual({ ok: false, messageKey: 'files.read.tooManyRows' });
    });
});
