import { inflateRawSync } from 'node:zlib';
import { readSheet } from 'read-excel-file/node';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { buildSpreadsheet, buildWorkbook, saveFile } from './spreadsheet';
import type { ISheetDate, ISheetNumber } from './spreadsheet';

/**
 * One file out of a zip archive, found through the archive's central directory — enough to read
 * the XML parts of a workbook, which the workbook reader does not expose.
 */
function zipEntry(bytes: Uint8Array, name: string): string {
    const zip = Buffer.from(bytes);
    const end = zip.lastIndexOf(Buffer.from([0x50, 0x4b, 0x05, 0x06]));
    let at = zip.readUInt32LE(end + 16);
    for (let index = 0; index < zip.readUInt16LE(end + 10); index += 1) {
        const nameLength = zip.readUInt16LE(at + 28);
        const local = zip.readUInt32LE(at + 42);
        if (zip.toString('utf8', at + 46, at + 46 + nameLength) === name) {
            const start = local + 30 + zip.readUInt16LE(local + 26) + zip.readUInt16LE(local + 28);
            const data = zip.subarray(start, start + zip.readUInt32LE(at + 20));
            return (zip.readUInt16LE(at + 10) === 8 ? inflateRawSync(data) : data).toString('utf8');
        }
        at += 46 + nameLength + zip.readUInt16LE(at + 30) + zip.readUInt16LE(at + 32);
    }
    throw new Error(`${name} is not in the archive`);
}

/** 18:00 on 24 September, as the installation's clock shows it, as a Russian reader sees it. */
const DEADLINE: ISheetDate = {
    wallClock: new Date('2026-09-24T18:00:00.000Z'),
    excelFormat: 'dd\\.mm\\.yyyy\\ hh:mm',
    text: '24.09.2026 18:00'
};

const HEADER = ['Артикул', 'Количество', 'Примечание'];
const ROWS = [
    ['TSHIRT-M', 2, 'Хрупкое, "стекло"'],
    ['ROPE', 1.5, null]
];

describe('buildSpreadsheet', () => {
    it('writes CSV as UTF-8 text with a BOM, quoting what needs quoting', async () => {
        const file = await buildSpreadsheet('csv', HEADER, ROWS, 'sales-2026-09-23');

        expect(file).toEqual({
            body: '\ufeffАртикул,Количество,Примечание\r\nTSHIRT-M,2,"Хрупкое, ""стекло"""\r\nROPE,1.5,\r\n',
            contentType: 'text/csv; charset=utf-8',
            filename: 'sales-2026-09-23.csv'
        });
    });

    it('makes CSV text that a spreadsheet would run as a formula read as text, except in exact columns', async () => {
        // OWASP "CSV Injection": a cell starting with = + - @ TAB or CR is a formula to Excel.
        const row = ['=1+1', '@SUM(A1)', '-5', '+7', '\tx', '\rx', 'a=b', '=keep'];
        const header = row.map((_, index) => `c${index}`);

        const file = await buildSpreadsheet('csv', header, [row], 'sales', { exactColumns: [7] });

        expect(file.body).toBe(`\ufeffc0,c1,c2,c3,c4,c5,c6,c7\r\n'=1+1,'@SUM(A1),'-5,'+7,'\tx,"'\rx",a=b,=keep\r\n`);
    });

    it('writes the same text to a workbook unchanged: a text cell is never a formula there', async () => {
        const row = ['=1+1', '@SUM(A1)', '-5'];

        const file = await buildSpreadsheet('xlsx', HEADER, [row], 'sales');

        expect(await readSheet(Buffer.from(file.body as Uint8Array))).toEqual([HEADER, row]);
    });

    it('writes an Excel workbook that reads back as the same table, numbers as numbers', async () => {
        const file = await buildSpreadsheet('xlsx', HEADER, ROWS, 'sales-2026-09-23');

        expect(file.contentType).toBe('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet');
        expect(file.filename).toBe('sales-2026-09-23.xlsx');
        const bytes = file.body as Uint8Array;
        // An .xlsx file is a zip archive: it opens with the local-file-header signature "PK\3\4".
        expect([...bytes.subarray(0, 4)]).toEqual([0x50, 0x4b, 0x03, 0x04]);
        expect(await readSheet(Buffer.from(bytes))).toEqual([HEADER, ...ROWS]);
    });
});

describe('buildSpreadsheet with dates and a reader’s separator', () => {
    it('writes a date as its text in CSV, split by the separator the caller passes', async () => {
        const file = await buildSpreadsheet('csv', ['Заказ', 'Срок'], [['7', DEADLINE]], 'sales', { delimiter: ';' });

        expect(file.body).toBe('\ufeffЗаказ;Срок\r\n7;24.09.2026 18:00\r\n');
    });

    it('writes a date as a real date cell in a workbook, shown in the reader’s format', async () => {
        const file = await buildSpreadsheet('xlsx', ['Заказ', 'Срок'], [['7', DEADLINE]], 'sales');
        const bytes = file.body as Uint8Array;

        expect(await readSheet(Buffer.from(bytes))).toEqual([
            ['Заказ', 'Срок'],
            ['7', new Date('2026-09-24T18:00:00.000Z')]
        ]);
        expect(zipEntry(bytes, 'xl/styles.xml')).toContain('formatCode="dd\\.mm\\.yyyy\\ hh:mm"');
    });
});

/** 1 234,50 rubles, rounded already, as an amount is handed to a spreadsheet. */
const AMOUNT: ISheetNumber = { decimal: '1234.50', excelFormat: '#,##0.00', text: '1234,50' };

describe('amounts and a preamble', () => {
    it('writes an amount as its text in CSV and as a real number cell with its format in a workbook', async () => {
        const csv = await buildSpreadsheet('csv', ['Услуга', 'Сумма'], [['Хранение', AMOUNT]], 'table', {
            delimiter: ';'
        });
        expect(csv.body).toBe('\ufeffУслуга;Сумма\r\nХранение;1234,50\r\n');

        const book = await buildWorkbook(
            [
                {
                    name: 'Сводка',
                    preamble: [['Отчёт за сентябрь'], []],
                    header: ['Услуга', 'Сумма'],
                    rows: [['Хранение', AMOUNT]],
                    exactColumns: []
                }
            ],
            'report'
        );
        const bytes = book.body as Uint8Array;
        expect(await readSheet(Buffer.from(bytes))).toEqual([
            ['Отчёт за сентябрь', null],
            [null, null],
            ['Услуга', 'Сумма'],
            ['Хранение', 1234.5]
        ]);
        expect(zipEntry(bytes, 'xl/styles.xml')).toContain('formatCode="#,##0.00"');
    });
});

/** The link `saveFile` clicks, with what it was given. */
interface IFakeLink {
    style: { display: string };
    href: string;
    download: string;
    click: () => void;
    remove: () => void;
}

describe('saveFile', () => {
    afterEach(() => {
        vi.useRealTimers();
        vi.unstubAllGlobals();
        vi.restoreAllMocks();
    });

    it.each([
        ['text', 'a,b\r\n', 'text/csv; charset=utf-8', 'x.csv', [0x61, 0x2c, 0x62, 0x0d, 0x0a]],
        ['bytes', new Uint8Array([0x50, 0x4b, 0x03, 0x04]), 'application/zip', 'x.xlsx', [0x50, 0x4b, 0x03, 0x04]]
    ])(
        'saves %s under its file name and gives the temporary address back after a moment',
        async (_label, body, contentType, filename, bytes) => {
            vi.useFakeTimers();
            const link: IFakeLink = { style: { display: '' }, href: '', download: '', click: vi.fn(), remove: vi.fn() };
            const appended: IFakeLink[] = [];
            vi.stubGlobal('document', {
                createElement: () => link,
                body: { appendChild: (added: IFakeLink) => appended.push(added) }
            });
            const made: Blob[] = [];
            vi.spyOn(URL, 'createObjectURL').mockImplementation((blob) => {
                made.push(blob as Blob);
                return 'blob:wyo-file';
            });
            const revoke = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined);

            saveFile({ body, contentType, filename });

            expect(link).toMatchObject({ href: 'blob:wyo-file', download: filename });
            expect(link.style.display).toBe('none');
            expect(appended).toEqual([link]);
            expect(link.click).toHaveBeenCalledOnce();
            expect(made[0].type).toBe(contentType);
            expect([...new Uint8Array(await made[0].arrayBuffer())]).toEqual(bytes);
            expect(revoke).not.toHaveBeenCalled();

            vi.advanceTimersByTime(100);
            expect(revoke).toHaveBeenCalledWith('blob:wyo-file');
            expect(link.remove).toHaveBeenCalledOnce();
        }
    );
});
