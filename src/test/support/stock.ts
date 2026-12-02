import type {
    TStockMatchedProduct,
    TStockNumbers,
    TStockPlace,
    TStockPlaceProducts,
    TStockPlaceRow,
    TStockProduct
} from '$lib/components/stock/types';
import { MARKETPLACE_CODE } from './marketplaces';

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
