import { describe, expect, it } from 'vitest';
import type { IParsedRow } from '$lib/files/spreadsheet-read';
import {
    MARKETPLACE_CODE,
    MARKETPLACE_NAME,
    SECOND_MARKETPLACE_NAME,
    THIRD_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { costProductOf } from '$test/support/profit';
import { costPriceFileName, costPriceTable, readCostPriceFile } from './cost-price-file';

const HEADER = [
    'Артикул',
    'Название',
    'Штрихкоды',
    'Маркетплейсы',
    'Текущая себестоимость, ₽',
    'Себестоимость, ₽',
    'Действует с'
];
const row = (line: number, ...cells: (string | Date | null)[]): IParsedRow => ({ line, cells });

/** The cost-price file: the table the owner downloads and fills, and the same table read back into the rows the wyo server takes. */
describe('costPriceTable', () => {
    it('writes a line for each product that can keep a price: its article, name, barcodes, marketplaces and the price that counts today, and two empty columns to fill', () => {
        const table = costPriceTable(
            [
                costProductOf({
                    barcodes: ['2040000000017', '2040000000024'],
                    marketplaces: [MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE]
                }),
                costProductOf({ id: 'a:HAT', article: 'HAT', name: 'Шапка', barcodes: [], history: [] })
            ],
            'ru',
            '2026-11-18'
        );

        expect(table.header).toEqual(HEADER);
        expect(table.rows).toHaveLength(2);
        expect(table.rows[0].slice(0, 4)).toEqual([
            'DRESS-RED-42',
            'Платье красное',
            '2040000000017; 2040000000024',
            `${MARKETPLACE_NAME}; ${THIRD_MARKETPLACE_NAME}`
        ]);
        expect(table.rows[0][4]).toEqual({ decimal: '300.00', excelFormat: '#,##0.00', text: '300' });
        expect(table.rows[0].slice(5)).toEqual([null, null]);
        expect(table.rows[1].slice(0, 5)).toEqual(['HAT', 'Шапка', '', MARKETPLACE_NAME, null]);
    });

    it('takes the price of the latest day that has come, and leaves the price empty for a product whose parts had different ones', () => {
        const table = costPriceTable(
            [
                costProductOf({
                    history: [
                        { from: '2026-11-01', price: 30050, source: 'typed' },
                        { from: '2026-12-01', price: 35000, source: 'typed' }
                    ]
                }),
                costProductOf({ id: 'b:2', history: [], different: [30000, 32000] })
            ],
            'ru',
            '2026-11-18'
        );

        expect(table.rows[0][4]).toMatchObject({ decimal: '300.50', text: '300,5' });
        expect(table.rows[1][4]).toBeNull();
    });

    it('leaves out a product that has neither a barcode nor an article: no line of the file could name it', () => {
        const table = costPriceTable(
            [costProductOf({ canKeep: false, article: '', barcodes: [] })],
            'ru',
            '2026-11-18'
        );

        expect(table.rows).toEqual([]);
    });
});

describe('costPriceFileName', () => {
    it('is the name of the file without its extension, with the day it was written', () => {
        expect(costPriceFileName('2026-11-18')).toBe('wyo-cost-prices-2026-11-18');
    });
});

describe('readCostPriceFile', () => {
    it('turns each filled line into a row of the wyo server’s call: its barcodes, article, the price as written and the day as written, with the line it stands on', () => {
        const read = readCostPriceFile(
            HEADER,
            [
                row(
                    2,
                    'DRESS-RED-42',
                    'Платье',
                    '2040000000017; 2040000000024',
                    SECOND_MARKETPLACE_NAME,
                    '300',
                    '1 200,50',
                    '15.11.2026'
                )
            ],
            'ru'
        );

        expect(read).toEqual({
            ok: true,
            rows: [
                {
                    line: 2,
                    barcodes: ['2040000000017', '2040000000024'],
                    article: 'DRESS-RED-42',
                    price: '1 200,50',
                    from: '15.11.2026'
                }
            ]
        });
    });

    it('leaves out a line whose price is empty: the owner fills only the products they know', () => {
        const read = readCostPriceFile(
            HEADER,
            [row(2, 'A', '', '111', '', '', '', ''), row(3, 'B', '', '222', '', '', '45', null)],
            'ru'
        );

        expect(read).toEqual({ ok: true, rows: [{ line: 3, barcodes: ['222'], article: 'B', price: '45', from: '' }] });
    });

    it('reads a day that the workbook stored as a date as «YYYY-MM-DD», the day the cell shows', () => {
        const read = readCostPriceFile(
            HEADER,
            [row(2, 'A', '', '', '', '', '45', new Date(Date.UTC(2026, 10, 15)))],
            'ru'
        );

        expect(read).toMatchObject({ ok: true, rows: [{ from: '2026-11-15' }] });
    });

    it('finds the columns by their names however the capitals and spaces were typed, in any order', () => {
        const read = readCostPriceFile(
            ['ДЕЙСТВУЕТ  С', ' себестоимость, ₽ ', 'штрихкоды'],
            [row(2, '2026-11-15', '45', '222, 333')],
            'ru'
        );

        expect(read).toEqual({
            ok: true,
            rows: [{ line: 2, barcodes: ['222', '333'], article: '', price: '45', from: '2026-11-15' }]
        });
    });

    it.each([
        [['Артикул', 'Штрихкоды'], [row(2, 'A', '1')], 'costPrice.file.error.noPriceColumn'],
        [['Название', 'Себестоимость, ₽'], [row(2, 'Шапка', '45')], 'costPrice.file.error.noProductColumn'],
        [HEADER, [row(2, 'A', '', '111', '', '', '', '')], 'costPrice.file.error.nothingFilled'],
        [HEADER, [], 'costPrice.file.error.nothingFilled']
    ])('refuses the file with the header %j: %s', (header, rows, messageKey) => {
        expect(readCostPriceFile(header, rows, 'ru')).toEqual({ ok: false, messageKey });
    });
});
