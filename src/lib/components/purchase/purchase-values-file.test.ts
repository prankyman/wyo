import { describe, expect, it } from 'vitest';
import type { IParsedRow } from '$lib/files/spreadsheet-read';
import { purchaseRowOf } from '$test/support/purchase';
import { purchaseValuesFileName, purchaseValuesTable, readPurchaseValuesFile } from './purchase-values-file';

const HEADER = [
    'Штрихкод',
    'Артикул',
    'Срок поставки',
    'Запас на',
    'Страховой запас',
    'Кратность',
    'Поставщик',
    'На моём складе',
    'Не закупаю'
];
const row = (line: number, ...cells: (string | Date | null)[]): IParsedRow => ({ line, cells });

/** The file of purchase values: the table the owner downloads and fills, and the same table read back into the rows the wyo server takes. */
describe('purchaseValuesTable', () => {
    it('writes a line for each product: its barcodes and article to find it by, then the values the owner typed, and the four numbers empty', () => {
        const table = purchaseValuesTable(
            [purchaseRowOf({ barcodes: ['2040000000017', '2040000000024'], supplier: 'Фабрика Север', mine: 10 })],
            'ru'
        );

        expect(table.header).toEqual(HEADER);
        expect(table.rows).toEqual([
            ['2040000000017; 2040000000024', 'DRESS-RED-42', null, null, null, null, 'Фабрика Север', 10, null]
        ]);
    });

    it('leaves the supplier and «На моём складе» empty when the owner typed none, and writes «да» only for a product the owner marked «Не закупаю»', () => {
        const table = purchaseValuesTable(
            [
                purchaseRowOf({ supplier: '', mine: undefined }),
                purchaseRowOf({ article: 'HAT', barcodes: [], state: 'notBought', notBoughtBy: 'owner' }),
                purchaseRowOf({ article: 'CAP', barcodes: [], state: 'notBought', notBoughtBy: 'archived' })
            ],
            'ru'
        );

        expect(table.rows[0].slice(6)).toEqual([null, null, null]);
        expect(table.rows[1][8]).toBe('да');
        expect(table.rows[2][8]).toBeNull();
    });

    it('leaves out a product that has neither a barcode nor an article: no line of the file could name it', () => {
        const table = purchaseValuesTable([purchaseRowOf({ article: '', barcodes: [] })], 'ru');

        expect(table.rows).toEqual([]);
    });
});

describe('purchaseValuesFileName', () => {
    it('is the name of the file without its extension, with the day it was written', () => {
        expect(purchaseValuesFileName('2026-12-03')).toBe('wyo-purchase-values-2026-12-03');
    });
});

describe('readPurchaseValuesFile', () => {
    it('turns each filled line into a row of the wyo server’s call: its barcodes, article and every value as written, with the line it stands on', () => {
        const read = readPurchaseValuesFile(
            HEADER,
            [row(2, '2040000000017; 2040000000024', 'DRESS-RED-42', '21', '-', '', '12', 'Фабрика Север', '30', 'нет')],
            'ru'
        );

        expect(read).toEqual({
            ok: true,
            rows: [
                {
                    line: 2,
                    barcodes: ['2040000000017', '2040000000024'],
                    article: 'DRESS-RED-42',
                    leadDays: '21',
                    coverDays: '-',
                    safetyDays: '',
                    pack: '12',
                    supplier: 'Фабрика Север',
                    myStock: '30',
                    notBought: 'нет'
                }
            ]
        });
    });

    it('leaves out a line whose seven value cells are all empty: the owner fills only the products they know', () => {
        const read = readPurchaseValuesFile(
            HEADER,
            [row(2, '111', 'A', '', '', '', '', '', '', ''), row(3, '222', 'B', '', '', '', '', '', '5', null)],
            'ru'
        );

        expect(read).toMatchObject({ ok: true, rows: [{ line: 3, barcodes: ['222'], article: 'B', myStock: '5' }] });
        expect(read.ok && read.rows).toHaveLength(1);
    });

    it('finds the columns by their names however the capitals and spaces were typed, in any order, and takes a column that is missing as empty', () => {
        const read = readPurchaseValuesFile(
            [' НА  МОЁМ складе', 'артикул', 'Срок Поставки'],
            [row(2, '40', 'B', '14')],
            'ru'
        );

        expect(read).toEqual({
            ok: true,
            rows: [
                {
                    line: 2,
                    barcodes: [],
                    article: 'B',
                    leadDays: '14',
                    coverDays: '',
                    safetyDays: '',
                    pack: '',
                    supplier: '',
                    myStock: '40',
                    notBought: ''
                }
            ]
        });
    });

    it.each([
        [['Срок поставки', 'Поставщик'], [row(2, '14', 'Х')], 'purchase.file.error.noProductColumn'],
        [['Штрихкод', 'Артикул'], [row(2, '111', 'A')], 'purchase.file.error.noValueColumn'],
        [HEADER, [row(2, '111', 'A', '', '', '', '', '', '', '')], 'purchase.file.error.nothingFilled'],
        [HEADER, [], 'purchase.file.error.nothingFilled']
    ])('refuses the file with the header %j: %s', (header, rows, messageKey) => {
        expect(readPurchaseValuesFile(header, rows, 'ru')).toEqual({ ok: false, messageKey });
    });
});
