import type { components } from '$lib/api/wyo-api';

/** The numbers of a group of a period — a marketplace, an account, a product or the whole business (`GET /api/v1/profit`). Money is whole kopecks. */
export type TProfitTotals = components['schemas']['ProfitTotals'];
export type TProfitAnswer = components['schemas']['ProfitAnswer'];
export type TProfitMarketplace = components['schemas']['ProfitMarketplace'];
export type TProfitAccount = components['schemas']['ProfitAccount'];
/** An amount in the marketplace's own words: the kind it names and the kopecks. */
export type TWordedAmount = components['schemas']['MoneyAmount'];
/** The wyo server's kind of a charge: commission, delivery, storage, acceptance, fines, loyalty, deductions, advertising, other. */
export type TChargeGroup = components['schemas']['ChargeGroup'];
/** The marketplace's own name and description of a kind of charge its documents name only by a number. */
export type TChargeName = components['schemas']['ChargeName'];
/** How far an account's sales have been read, and how far back its history has been read. */
export type TSalesReading = components['schemas']['SalesReading'];
/** How far an account's money documents have been read (`ProfitAnswer.moneyReadings`). */
export type { TMoneyReading } from '$lib/components/marketplaces/types';
/** How far an account's advertising has been read, and whether it waits for its second key (`ProfitAnswer.advertisingReadings`). */
export type TAdvertisingReading = components['schemas']['AdvertisingReading'];
/** The advertising campaigns of a period (`GET /api/v1/advertising/campaigns`), and one of them with its spend. */
export type TAdvertisingCampaignList = components['schemas']['AdvertisingCampaignList'];
export type TAdvertisingCampaign = components['schemas']['AdvertisingCampaignRow'];
/** A campaign's or a product's advertising statistics as the marketplace gave them: each number absent when it gives none. */
export type TAdvertisingStats = components['schemas']['AdvertisingStats'];
/** The money documents a marketplace gave and the periods its balance covers (`GET /api/v1/money/documents`). */
export type TMoneyDocumentList = components['schemas']['MoneyDocumentList'];
export type TMoneyAccountDocuments = components['schemas']['MoneyAccountDocuments'];
export type TMoneyDocumentRow = components['schemas']['MoneyDocumentRow'];
export type TMoneyPeriodRow = components['schemas']['MoneyPeriodRow'];
/** A loaded financial report (`POST /api/v1/accounts/{id}/money/file`): the document, how many orders it holds, the words of the kinds of rows wyo does not know. */
export type TMoneyFileLoaded = components['schemas']['MoneyFileLoaded'];
/** An order of a loaded report that no sale of wyo holds: the account's marketplace's shop is not in wyo (`no_account`), or the sale is not read yet (`no_sale`). */
export type TUnmatchedOrder = components['schemas']['UnmatchedOrder'];
/** How far the loaded reports cover a group's sales (`ProfitTotals.coverage`). */
export type TProfitCoverage = components['schemas']['ProfitCoverage'];
/** An account a financial report may be loaded into: its id, its own name and its marketplace's code. */
export interface IReportAccount {
    id: number;
    name: string;
    marketplace: string;
}
/** The wyo server's sum set against the marketplace's control total. */
export type TControlMark = components['schemas']['ControlMark'];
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
    /** The value is the charges of the group in the kinds of `ChargeBreakdown` (and `amount` is not used). */
    breakdown?: IChargeBreakdownFact;
    /** The wyo server worked the amount out; the marketplace did not give it. */
    workedOut?: boolean;
}

/**
 * What `ProfitNotCounted` reads of a group's numbers: whether the profit is counted and why not. A whole `TProfitTotals` fits it;
 * the card of «Обзор» (`TSalesOverview`) has only the first three and the coverage, and then there is nothing left out to tell.
 */
export type TNotCountedTotals = Pick<TProfitTotals, 'profit' | 'withoutCost' | 'different'> &
    Partial<Pick<TProfitTotals, 'noRevenue' | 'noPayout' | 'noSale' | 'otherCurrency' | 'coverage'>>;

/**
 * What `ProfitFacts` gives `ChargeBreakdown` for a figure that is a list of charges: which side of the payout they stand on, the
 * amounts, the marketplaces whose texts word them and the marketplace's own names of its numbered kinds.
 */
export interface IChargeBreakdownFact {
    /** `inside`: kept inside the payout, already deducted from it; `beyond`: charged beyond the payout, subtracted from the profit. */
    side: 'inside' | 'beyond';
    charges: TWordedAmount[];
    marketplaces: readonly string[];
    chargeNames: readonly TChargeName[];
    /** The part of `beyond` that belongs to no product, in kopecks; the line «Не относится к товару» is drawn when it is not zero. */
    withoutProduct?: number;
}
