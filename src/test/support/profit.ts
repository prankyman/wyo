import type {
    TAdvertisingCampaign,
    TAdvertisingCampaignList,
    TAdvertisingReading,
    TControlMark,
    TCostPriceProduct,
    TMoneyAccountDocuments,
    TMoneyDocumentList,
    TMoneyDocumentRow,
    TMoneyFileLoaded,
    TMoneyPeriodRow,
    IReportAccount,
    TProfitAnswer,
    TProfitCoverage,
    TProfitProduct,
    TProfitTotals,
    TSale,
    TSalesOverview,
    TSalesReading
} from '$lib/components/profit/types';
import { stockProductOf } from './stock';
import { FOURTH_MARKETPLACE_CODE, MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE } from './marketplaces';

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
        final: false,
        payoutWorkedOut: false,
        beyond: [],
        beyondTotal: 0,
        withoutProduct: 0,
        advertising: { spent: 0, withoutProduct: 0, bonus: 0, cabinet: 0 },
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
        moneyReadings: [],
        advertisingReadings: [],
        chargeNames: [],
        ...overrides
    };
}

/**
 * How far the advertising of the account «Магазин одежды» has been read: read today, its history begun; it needs the token's
 * category of the promotion.
 */
export function advertisingReadingOf(overrides: Partial<TAdvertisingReading> = {}): TAdvertisingReading {
    return {
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        reads: true,
        needsSecondKey: false,
        categories: ['promotion'],
        readAt: '2026-11-18T09:00:00Z',
        historyBegun: true,
        historyDone: false,
        ...overrides
    };
}

/**
 * A campaign of «Магазин одежды»: «Осень», billed 150,00 ₽, 20,00 ₽ of it with bonuses, 90,00 ₽ of it tied to products; 1 000 shows,
 * 40 clicks, 12 additions to the cart and 2 orders from advertising for 2 500,00 ₽.
 */
export function campaignOf(overrides: Partial<TAdvertisingCampaign> = {}): TAdvertisingCampaign {
    return {
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        number: '501',
        name: 'Осень',
        kind: '9',
        currency: 'RUB',
        beside: false,
        billed: 15000,
        bonus: 2000,
        attributed: 9000,
        stats: { shows: 1000, clicks: 40, toCart: 12, orders: 2, orderSum: 250000, wholeCard: false },
        ...overrides
    };
}

/** The answer of `GET /api/v1/advertising/campaigns` for the 30 days up to the 18th of November: one campaign. */
export function campaignListOf(overrides: Partial<TAdvertisingCampaignList> = {}): TAdvertisingCampaignList {
    return { from: '2026-10-20', to: '2026-11-18', campaigns: [campaignOf()], ...overrides };
}

/** The wyo server's sum against the marketplace's control total: it agrees. */
export function controlMarkOf(overrides: Partial<TControlMark> = {}): TControlMark {
    return { state: 'agrees', difference: 0, ...overrides };
}

/** A weekly report of a marketplace: the 10th to the 16th of November, 12 345,00 ₽ against the control total of 12 345,00 ₽. */
export function moneyDocumentOf(overrides: Partial<TMoneyDocumentRow> = {}): TMoneyDocumentRow {
    return {
        number: '5001',
        from: '2026-11-10',
        to: '2026-11-16',
        readAt: '2026-11-18T12:00:00',
        control: 1234500,
        total: 1234500,
        mark: controlMarkOf(),
        ...overrides
    };
}

/** A month a marketplace's balance covers: November, 30 days read, 50 000,00 ₽ against its balance of 50 000,00 ₽. */
export function moneyPeriodOf(overrides: Partial<TMoneyPeriodRow> = {}): TMoneyPeriodRow {
    return {
        from: '2026-11-01',
        to: '2026-11-30',
        readAt: '2026-11-18T12:00:00',
        control: 5000000,
        total: 5000000,
        documents: 30,
        mark: controlMarkOf(),
        ...overrides
    };
}

/** The documents of one account: the weekly report and no month. */
export function moneyAccountOf(overrides: Partial<TMoneyAccountDocuments> = {}): TMoneyAccountDocuments {
    return {
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        documents: [moneyDocumentOf()],
        periods: [],
        ...overrides
    };
}

/** The answer of `GET /api/v1/money/documents` for the 30 days up to the 18th of November: one account. */
export function moneyDocumentListOf(overrides: Partial<TMoneyDocumentList> = {}): TMoneyDocumentList {
    return { from: '2026-10-20', to: '2026-11-18', accounts: [moneyAccountOf()], ...overrides };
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

/** How far the loaded reports cover a group's sales: 340 of 352 counted, the 12 left waiting since the 20th of November. */
export function coverageOf(overrides: Partial<TProfitCoverage> = {}): TProfitCoverage {
    return { counted: 340, uncovered: 12, since: '2026-11-20', ...overrides };
}

/**
 * A financial report the owner loaded: № 001 of the 11th of September 2024 under one contract, paid that day, 48 216 003,75 ₽
 * against the control total of 48 216 003,75 ₽, no order left unmatched.
 */
export function reportDocumentOf(overrides: Partial<TMoneyDocumentRow> = {}): TMoneyDocumentRow {
    return moneyDocumentOf({
        number: 'Д-123/001/2024-09-11',
        from: '2024-09-11',
        to: '2024-09-11',
        readAt: '2026-11-18T12:00:00',
        control: 4821600375,
        total: 4821600375,
        source: 'file',
        contract: 'Д-123',
        title: '001',
        issued: '2024-09-11',
        unmatched: [],
        ...overrides
    });
}

/** The answer of loading that report: 6 786 orders and no row kind wyo does not know. */
export function moneyFileLoadedOf(overrides: Partial<TMoneyFileLoaded> = {}): TMoneyFileLoaded {
    return { document: reportDocumentOf(), orders: 6786, unknown: [], ...overrides };
}

/** An account a report may be loaded into: the one of the fourth marketplace, whose money comes in a file. */
export function reportAccountOf(overrides: Partial<IReportAccount> = {}): IReportAccount {
    return { id: 7, name: 'Магазин одежды', marketplace: FOURTH_MARKETPLACE_CODE, ...overrides };
}
