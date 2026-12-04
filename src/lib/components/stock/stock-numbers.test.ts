import { describe, expect, it } from 'vitest';
import {
    FOURTH_MARKETPLACE_CODE,
    MARKETPLACE_CODE,
    SECOND_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_CODE
} from '$test/support/marketplaces';
import {
    STOCK_COLUMNS,
    stockColumnHelpKey,
    stockGroupHelpKey,
    stockNotGivenKey,
    stockOtherWord,
    stockPlaceName,
    stockProductLine
} from './stock-numbers';
import type { TStockPlace, TStockProduct } from './types';

const PRODUCT: TStockProduct = {
    accountId: 7,
    marketplace: MARKETPLACE_CODE,
    number: '11',
    card: '99',
    article: 'DRESS-RED',
    name: 'Платье красное',
    size: '42',
    barcodes: ['2040000000017', '2040000000024'],
    archived: false
};

describe('the five kinds of number, in the order a table draws them', () => {
    it('lists «Доступно», «В резерве», «Всего», «Едет к покупателям», «Едет обратно»', () => {
        expect(STOCK_COLUMNS).toEqual(['available', 'reserved', 'total', 'toBuyers', 'fromBuyers']);
    });
});

describe('the «?» of a column', () => {
    it('is the marketplace’s own text when it has one, so its own words are quoted only in its own texts', () => {
        expect(stockColumnHelpKey('available', MARKETPLACE_CODE)).toBe(
            `marketplace.${MARKETPLACE_CODE}.stock.column.available.help`
        );
        expect(stockColumnHelpKey('total', SECOND_MARKETPLACE_CODE)).toBe(
            `marketplace.${SECOND_MARKETPLACE_CODE}.stock.column.total.help`
        );
    });

    it('is the shared text when the marketplace has none for this column, or when no marketplace is named', () => {
        expect(stockColumnHelpKey('reserved', MARKETPLACE_CODE)).toBe('stock.column.reserved.help');
        expect(stockColumnHelpKey('toBuyers', THIRD_MARKETPLACE_CODE)).toBe('stock.column.toBuyers.help');
        expect(stockColumnHelpKey('available')).toBe('stock.column.available.help');
    });
});

describe('the «?» of a group of warehouses', () => {
    it('is the marketplace’s own text when it has one, and the shared one otherwise', () => {
        expect(stockGroupHelpKey(THIRD_MARKETPLACE_CODE)).toBe(
            `marketplace.${THIRD_MARKETPLACE_CODE}.stock.group.help`
        );
        expect(stockGroupHelpKey(MARKETPLACE_CODE)).toBe('stock.card.group.help');
    });
});

describe('the name of a place', () => {
    const place = { warehouse: '117501', warehouseName: 'Коледино' } as TStockPlace;

    it('is the warehouse’s name, and «Склад <номер>» when the marketplace gave none', () => {
        expect(stockPlaceName(place, 'ru')).toBe('Коледино');
        expect(stockPlaceName({ ...place, warehouseName: '' }, 'ru')).toBe('Склад 117501');
    });
});

describe('a product as the product cell of the order list reads it', () => {
    it('keeps the article, name, size and every barcode, and counts one unit', () => {
        expect(stockProductLine(PRODUCT)).toEqual({
            productId: '11',
            article: 'DRESS-RED',
            name: 'Платье красное',
            size: '42',
            barcodes: ['2040000000017', '2040000000024'],
            quantity: 1
        });
    });

    it('leaves out what the marketplace did not name, and the article when asked, so a table that shows it apart does not repeat it', () => {
        const line = stockProductLine({ ...PRODUCT, name: '', size: '', article: '' }, { withArticle: false });
        expect(line.name).toBeUndefined();
        expect(line.size).toBeUndefined();
        expect(line.article).toBeUndefined();
        expect(stockProductLine(PRODUCT, { withArticle: false }).article).toBeUndefined();
    });
});

describe('a number named in the marketplace’s own words', () => {
    it('is drawn with the marketplace’s own Russian name for the word, the word beside it, and its own explanation, when the marketplace has a text for the word', () => {
        expect(stockOtherWord('DEFECT', THIRD_MARKETPLACE_CODE, 'ru')).toEqual({
            label: 'Брак (DEFECT)',
            help: expect.stringContaining('товар с браком') as string
        });
    });

    it('is drawn as the word itself, with the shared explanation, when the marketplace has no text for it or no marketplace is named', () => {
        const shared = stockOtherWord('SOMETHING_NEW', THIRD_MARKETPLACE_CODE, 'ru');
        expect(shared.label).toBe('SOMETHING_NEW');
        expect(shared.help).toContain('у wyo нет своего названия');
        expect(stockOtherWord('DEFECT', MARKETPLACE_CODE, 'ru').label).toBe('DEFECT');
        expect(stockOtherWord('Брак', undefined, 'ru')).toEqual({ label: 'Брак', help: shared.help });
    });
});

describe('stockNotGivenKey', () => {
    it('is the marketplace’s own text of a refused stock when it has one', () => {
        expect(stockNotGivenKey(FOURTH_MARKETPLACE_CODE)).toBe(`marketplace.${FOURTH_MARKETPLACE_CODE}.stock.notGiven`);
    });

    it('is the shared text for a marketplace with none, and when no marketplace is named', () => {
        expect(stockNotGivenKey(MARKETPLACE_CODE)).toBe('stock.card.notGiven');
        expect(stockNotGivenKey()).toBe('stock.card.notGiven');
    });
});
