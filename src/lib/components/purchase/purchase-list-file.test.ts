import { describe, expect, it } from 'vitest';
import { purchaseRowOf, salesOf } from '$test/support/purchase';
import { purchaseListFileName, purchaseListRows, purchaseListTable, purchaseOrderEntries } from './purchase-list-file';

const TODAY = '2026-12-03';

const HEADER = [
    'Поставщик',
    'Артикул',
    'Название',
    'Штрихкод',
    'Купить, единиц товара',
    'Себестоимость единицы, ₽',
    'Сумма, ₽',
    'Заказать до',
    'Продаж в день',
    'Хватит на, дней'
];

/** The purchase list as a file: the products to buy, grouped by supplier, one line each. */
describe('purchaseListRows', () => {
    it('keeps only the products with something to buy', () => {
        const rows = purchaseListRows(
            [
                purchaseRowOf({ id: 'a', buy: 144 }),
                purchaseRowOf({ id: 'b', buy: 0 }),
                purchaseRowOf({ id: 'c', buy: 12 })
            ],
            'ru'
        );

        expect(rows.map((row) => row.id)).toEqual(['a', 'c']);
    });

    it('puts the products of one supplier together, suppliers in alphabetical order, those with no supplier last, and each supplier’s articles in order', () => {
        const rows = purchaseListRows(
            [
                purchaseRowOf({ id: '1', supplier: 'Юг', article: 'B-2' }),
                purchaseRowOf({ id: '2', supplier: '', article: 'A-1' }),
                purchaseRowOf({ id: '3', supplier: 'Север', article: 'B-10' }),
                purchaseRowOf({ id: '4', supplier: 'Юг', article: 'A-1' }),
                purchaseRowOf({ id: '5', supplier: 'Север', article: 'B-9' })
            ],
            'ru'
        );

        expect(rows.map((row) => row.id)).toEqual(['5', '3', '4', '1', '2']);
    });

    it('does not change the list it is given', () => {
        const given = [purchaseRowOf({ id: 'z', supplier: 'Юг' }), purchaseRowOf({ id: 'y', supplier: 'Север' })];

        purchaseListRows(given, 'ru');

        expect(given.map((row) => row.id)).toEqual(['z', 'y']);
    });
});

describe('purchaseListTable', () => {
    it('writes the header the supplier reads, in the plan’s order', () => {
        expect(purchaseListTable([purchaseRowOf()], 'ru', TODAY).header).toEqual(HEADER);
    });

    it('writes a line for the dress that is due: supplier, codes, units, cost price, sum, day to order by, speed and days', () => {
        const [line] = purchaseListTable([purchaseRowOf()], 'ru', TODAY).rows;

        expect(line?.[0]).toBe('Фабрика Север');
        expect(line?.[1]).toBe('DRESS-RED-42');
        expect(line?.[2]).toBe('Платье красное');
        expect(line?.[3]).toBe('2040000000017');
        expect(line?.[4]).toMatchObject({ decimal: '144', text: '144' });
        expect(line?.[5]).toMatchObject({ decimal: '300.00', text: '300,00' });
        expect(line?.[6]).toMatchObject({ decimal: '43200.00', text: '43200,00' });
        expect(line?.[7]).toMatchObject({ text: '03.12.2026' });
        expect(line?.[8]).toMatchObject({ decimal: '3.3', text: '3,3' });
        expect(line?.[9]).toBe(12);
    });

    it('joins the barcodes of a product that has several', () => {
        const [line] = purchaseListTable([purchaseRowOf({ barcodes: ['111', '222'] })], 'ru', TODAY).rows;

        expect(line?.[3]).toBe('111; 222');
    });

    it('leaves the cost price and the sum empty, never 0, for a product with no cost price', () => {
        const [line] = purchaseListTable([purchaseRowOf({ price: undefined, sum: undefined })], 'ru', TODAY).rows;

        expect(line?.[5]).toBeNull();
        expect(line?.[6]).toBeNull();
    });

    it('names the day to order by as today when it has passed, and leaves it empty when wyo cannot count it', () => {
        const rows = purchaseListTable(
            [
                purchaseRowOf({ id: 'a', article: 'A', orderBy: '2026-11-20' }),
                purchaseRowOf({ id: 'b', orderBy: '2026-12-09', article: 'B' }),
                purchaseRowOf({ id: 'c', orderBy: undefined, article: 'C' })
            ],
            'ru',
            TODAY
        ).rows;

        expect(rows[0]?.[7]).toMatchObject({ text: '03.12.2026' });
        expect(rows[1]?.[7]).toMatchObject({ text: '09.12.2026' });
        expect(rows[2]?.[7]).toBeNull();
    });

    it('writes «больше 365» for a stock that lasts over a year, and leaves the speed and the days empty without a speed', () => {
        const rows = purchaseListTable(
            [
                purchaseRowOf({ id: 'a', article: 'A', lasts: 500 }),
                purchaseRowOf({
                    id: 'b',
                    article: 'B',
                    lasts: undefined,
                    sales: salesOf({ ordered: 0, cancelled: 0, units: 0, why: 'noSales' })
                })
            ],
            'ru',
            TODAY
        ).rows;

        expect(rows[0]?.[9]).toBe('больше 365');
        expect(rows[1]?.[8]).toBeNull();
        expect(rows[1]?.[9]).toBeNull();
    });

    it('says «Без поставщика» in the supplier column of a product with none', () => {
        const [line] = purchaseListTable([purchaseRowOf({ supplier: '' })], 'ru', TODAY).rows;

        expect(line?.[0]).toBe('Без поставщика');
    });

    it('has no lines when nothing is to be bought', () => {
        expect(purchaseListTable([purchaseRowOf({ buy: 0 })], 'ru', TODAY).rows).toEqual([]);
    });
});

describe('purchaseListFileName', () => {
    it('names the file by the day, without its extension', () => {
        expect(purchaseListFileName(TODAY)).toBe('wyo-purchase-list-2026-12-03');
    });
});

describe('purchaseOrderEntries', () => {
    it('makes one entry of «Заказано у поставщика» for each product to buy: the units of «Купить», the day today plus the product’s delivery', () => {
        const entries = purchaseOrderEntries(
            [
                purchaseRowOf({ id: 'a', buy: 144, leadDays: 21 }),
                purchaseRowOf({ id: 'b', buy: 0 }),
                purchaseRowOf({ id: 'c', buy: 12, leadDays: 14 })
            ],
            TODAY,
            'ru'
        );

        expect(entries).toEqual([
            { productId: 'a', units: 144, expectedOn: '2026-12-24' },
            { productId: 'c', units: 12, expectedOn: '2026-12-17' }
        ]);
    });
});
