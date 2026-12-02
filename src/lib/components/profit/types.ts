import type { components } from '$lib/api/wyo-api';

/** The numbers of a group of a period — a marketplace, an account, a product or the whole business (`GET /api/v1/profit`). Money is whole kopecks. */
export type TProfitTotals = components['schemas']['ProfitTotals'];
export type TProfitAnswer = components['schemas']['ProfitAnswer'];
export type TProfitMarketplace = components['schemas']['ProfitMarketplace'];
export type TProfitAccount = components['schemas']['ProfitAccount'];
/** An amount in the marketplace's own words: the kind it names and the kopecks. */
export type TWordedAmount = components['schemas']['MoneyAmount'];
/** How far an account's sales have been read, and how far back its history has been read. */
export type TSalesReading = components['schemas']['SalesReading'];
export type TTaxBase = components['schemas']['TaxBase'];
/** One matched product with its numbers of a period (`GET /api/v1/profit/products`). */
export type TProfitProduct = components['schemas']['ProfitProduct'];
export type TProfitProductList = components['schemas']['ProfitProductList'];
/** A matched product with its cost prices by the day each starts on. */
export type TCostPriceProduct = components['schemas']['CostPriceProduct'];
export type TCostPriceEntry = components['schemas']['CostPriceEntry'];
export type TCostPriceList = components['schemas']['CostPriceList'];
export type TCostPriceRow = components['schemas']['CostPriceRow'];
export type TCostPriceImportAnswer = components['schemas']['CostPriceImportAnswer'];
export type TCostPriceRefusedRow = components['schemas']['CostPriceRefusedRow'];
/** One sale, return or refusal before receipt (`GET /api/v1/sales`). */
export type TSale = components['schemas']['SaleRow'];
export type TSaleKind = components['schemas']['SaleKind'];
export type TSaleList = components['schemas']['SaleList'];
/** The card «Продажи за 30 дней» of «Обзор» (`GET /api/v1/overview/sales`). */
export type TSalesOverview = components['schemas']['SalesOverview'];

/** One figure of a list of figures (`ProfitFacts`): its name, its «?» and its value — a count, an amount of money or a sentence. */
export interface IProfitFact {
    /** The figure's value is `<dataTest>-<key>`, its «?» `<dataTest>-<key>-help`, its amount `<dataTest>-<key>-amount`. */
    key: string;
    label: string;
    /** What the figure is, what wyo does with it, an example; without it there is no «?». */
    help?: string;
    /** A count of units: written with the digit grouping of the language. */
    count?: number;
    /** A sentence in place of a number. */
    text?: string;
    /** An amount in kopecks; absent (or `null`) is the dash. Used when neither `count` nor `text` is given. */
    amount?: number | null;
    currency?: string;
    /** The marketplace may still change the amount. */
    preliminary?: boolean;
    /** The wyo server worked the amount out; the marketplace did not give it. */
    workedOut?: boolean;
}

/**
 * What `ProfitNotCounted` reads of a group's numbers: whether the profit is counted and why not. A whole `TProfitTotals` fits it;
 * the card of «Обзор» (`TSalesOverview`) has only the first three, and then there is nothing left out to tell.
 */
export type TNotCountedTotals = Pick<TProfitTotals, 'profit' | 'withoutCost' | 'different'> &
    Partial<Pick<TProfitTotals, 'noRevenue' | 'noPayout' | 'noSale' | 'otherCurrency'>>;
