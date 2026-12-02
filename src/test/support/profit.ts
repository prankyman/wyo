import type {
    TCostPriceProduct,
    TProfitAnswer,
    TProfitProduct,
    TProfitTotals,
    TSale,
    TSalesOverview,
    TSalesReading
} from '$lib/components/profit/types';
import { stockProductOf } from './stock';
import { MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE } from './marketplaces';

/**
 * The profit data the tests of the page «Прибыль» and its components share, in the shapes of `api/wyo.yaml`: the numbers of a
 * group, a product with its cost price, a sale, a card of «Обзор». Money is whole kopecks; the marketplace's code comes from
 * the one fixture that holds it (`marketplaces.ts`); `overrides` change what a test needs. Times are at midday.
 */

/** The numbers of a group: 4 units sold of 3 products, all with a cost price, a 1 000 ₽ revenue, 880 ₽ payout, 300 ₽ cost, 580 ₽ profit. */
export function totalsOf(overrides: Partial<TProfitTotals> = {}): TProfitTotals {
    return {
        sold: 4,
        returned: 1,
        refused: 0,
        revenue: 100000,
        payout: 88000,
        charges: [],
        cost: 30000,
        withoutCost: 0,
        different: 0,
        noRevenue: 0,
        noPayout: 0,
        noSale: 0,
        otherCurrency: [],
        profit: 58000,
        tax: 7000,
        afterTax: 51000,
        preliminary: true,
        payoutWorkedOut: false,
        ...overrides
    };
}

/** The numbers of a group whose profit is not counted: 12 products were sold without a cost price. */
export function uncountedOf(overrides: Partial<TProfitTotals> = {}): TProfitTotals {
    return totalsOf({
        withoutCost: 12,
        profit: undefined,
        tax: undefined,
        afterTax: undefined,
        cost: 0,
        ...overrides
    });
}

/** A matched product with one cost price of 300 ₽ from the 1st of November. */
export function costProductOf(overrides: Partial<TCostPriceProduct> = {}): TCostPriceProduct {
    return {
        id: 'b:2040000000017',
        article: 'DRESS-RED-42',
        name: 'Платье красное',
        barcodes: ['2040000000017'],
        marketplaces: [MARKETPLACE_CODE],
        history: [{ from: '2026-11-01', price: 30000, source: 'typed' }],
        different: [],
        canKeep: true,
        ...overrides
    };
}

/** A product of the tab «По товарам»: the red dress of both marketplaces, with the numbers of each. */
export function profitProductOf(overrides: Partial<TProfitProduct> = {}): TProfitProduct {
    return {
        product: costProductOf(),
        products: [stockProductOf()],
        totals: totalsOf(),
        marketplaces: [{ marketplace: MARKETPLACE_CODE, totals: totalsOf() }],
        ...overrides
    };
}

/** A sale of two units of the red dress, 2 000 ₽ for the units and 1 760 ₽ to pay, read at midday on the 17th of November. */
export function saleOf(overrides: Partial<TSale> = {}): TSale {
    return {
        id: 41,
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        number: 'S9001',
        kind: 'sale',
        order: 'ORD-77',
        orderId: 5,
        productId: 'b:2040000000017',
        article: 'DRESS-RED-42',
        name: 'Платье красное',
        barcode: '2040000000017',
        size: '42',
        units: 2,
        at: '2026-11-17T12:00:00',
        revenue: 200000,
        payout: 176000,
        payoutWorkedOut: false,
        charges: [],
        shown: [],
        currency: 'RUB',
        status: 'sale',
        final: false,
        waiting: false,
        test: false,
        ...overrides
    };
}

/** An account whose sales are read and whose history is done. */
export function readingOf(overrides: Partial<TSalesReading> = {}): TSalesReading {
    return {
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        reads: true,
        read: true,
        historyDone: true,
        ...overrides
    };
}

/** The answer of `GET /api/v1/profit`: the business and two marketplaces for the 30 days up to the 18th of November, no tax. */
export function profitAnswerOf(overrides: Partial<TProfitAnswer> = {}): TProfitAnswer {
    return {
        from: '2026-10-20',
        to: '2026-11-18',
        business: totalsOf({ sold: 9, revenue: 300000 }),
        marketplaces: [
            {
                marketplace: MARKETPLACE_CODE,
                totals: totalsOf(),
                accounts: [{ accountId: 7, accountName: 'Магазин одежды', totals: totalsOf() }]
            },
            {
                marketplace: SECOND_MARKETPLACE_CODE,
                totals: totalsOf({ sold: 5, revenue: 200000 }),
                accounts: [
                    { accountId: 8, accountName: 'Магазин платьев', totals: totalsOf({ sold: 5, revenue: 200000 }) }
                ]
            }
        ],
        taxRate: 0,
        taxBase: 'revenue',
        readings: [readingOf()],
        refresh: {},
        ...overrides
    };
}

/** The card «Продажи за 30 дней»: 9 units, 3 000 ₽ revenue, 1 200 ₽ profit, preliminary. */
export function salesOverviewOf(overrides: Partial<TSalesOverview> = {}): TSalesOverview {
    return {
        from: '2026-10-20',
        to: '2026-11-18',
        sold: 9,
        revenue: 300000,
        profit: 120000,
        withoutCost: 0,
        different: 0,
        preliminary: true,
        reads: true,
        read: true,
        ...overrides
    };
}
