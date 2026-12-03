import type {
    TRealWarehouse,
    TStockMatchedProduct,
    TStockNumbers,
    TStockPlace,
    TStockPlaceProducts,
    TStockPlaceRow,
    TStockProduct,
    TStockRealNumbers
} from '$lib/components/stock/types';
import { MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE } from './marketplaces';

/**
 * The stock data the tests of the page «Остатки» share, in the shapes of `api/wyo.yaml`: a place, a marketplace product, a
 * product's numbers in a place, a row of a place's table and a product matched across places. The marketplace's code comes from
 * the one fixture that holds it (`marketplaces.ts`); `overrides` change what a test needs. Times are at midday.
 */

/** A warehouse the seller keeps at the marketplace: read at midday, 12 products, 340 units available, the first four numbers given. */
export function placeOf(overrides: Partial<TStockPlace> = {}): TStockPlace {
    return {
        id: 'wh-7-501',
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        own: false,
        warehouse: '501',
        warehouseName: 'Склад на Ленина',
        sellerDelivers: false,
        columns: ['available'],
        products: 12,
        available: 340,
        readAt: '2026-11-18T12:00:00',
        ...overrides
    };
}

/** One marketplace product: a red dress of size 42 with one barcode. */
export function stockProductOf(overrides: Partial<TStockProduct> = {}): TStockProduct {
    return {
        accountId: 7,
        marketplace: MARKETPLACE_CODE,
        number: '11',
        card: '99',
        article: 'DRESS-RED-42',
        name: 'Платье красное',
        size: '42',
        barcodes: ['2040000000017'],
        archived: false,
        ...overrides
    };
}

/** A product's numbers in a place: 30 available and no other kind. */
export function numbersOf(overrides: Partial<TStockNumbers> = {}): TStockNumbers {
    return { available: 30, other: [], ...overrides };
}

/** One row of a place's table: the product and its numbers. */
export function stockRowOf(overrides: Partial<TStockPlaceRow> = {}): TStockPlaceRow {
    return { product: stockProductOf(), numbers: numbersOf(), ...overrides };
}

/** One page of a place's products. */
export function placeProductsOf(overrides: Partial<TStockPlaceProducts> = {}): TStockPlaceProducts {
    const rows = overrides.rows ?? [stockRowOf()];
    return { place: placeOf(), rows, total: rows.length, page: 1, pageSize: 50, ...overrides };
}

/** A product found in one place: its numbers there and the units available in all. */
export function matchedOf(overrides: Partial<TStockMatchedProduct> = {}): TStockMatchedProduct {
    return {
        products: [stockProductOf()],
        places: [{ place: placeOf(), numbers: numbersOf() }],
        available: 30,
        ...overrides
    };
}

/** A seller's warehouse of the second marketplace at the second account: the same physical warehouse as `placeOf()`, as the owner knows it. */
export function secondPlaceOf(overrides: Partial<TStockPlace> = {}): TStockPlace {
    return placeOf({
        id: 'oz-8-9',
        accountId: 8,
        accountName: 'Магазин платьев',
        marketplace: SECOND_MARKETPLACE_CODE,
        warehouse: '9',
        warehouseName: 'Основной',
        ...overrides
    });
}

/** A real warehouse of the two places `placeOf()` and `secondPlaceOf()`. */
export function realWarehouseOf(overrides: Partial<TRealWarehouse> = {}): TRealWarehouse {
    return {
        id: 3,
        name: 'Склад на Ленина',
        places: [
            { accountId: 7, warehouse: '501' },
            { accountId: 8, warehouse: '9' }
        ],
        ...overrides
    };
}

/** A product's units in a real warehouse: 10, the same from every place. */
export function realNumbersOf(overrides: Partial<TStockRealNumbers> = {}): TStockRealNumbers {
    return { id: 3, name: 'Склад на Ленина', available: 10, different: false, ...overrides };
}
