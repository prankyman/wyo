import { decimalText } from '$lib/i18n/format-number';
import { t } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import type { IProfitFact, TAdvertisingCampaign, TAdvertisingStats } from './types';

/**
 * The advertising statistics of a campaign or of a product (Plan 13, section I) as one list of figures: the five numbers the
 * marketplace gives (shows, clicks, additions to the cart, orders from advertising and their sum) and the three ratios wyo counts
 * from them — CTR (clicks ÷ shows), ДРР (spend ÷ the sum of the orders from advertising) and, for a product, the share of
 * advertising in its revenue (the product's advertising spend ÷ its revenue). A number the marketplace does not give is absent and
 * stays absent: it is never shown as 0 and no ratio is counted from it. A ratio is shown, never stored, and nothing here is a cost:
 * the sum of the orders is revenue the marketplace ties to advertising. `AdvertisingStatsFacts` draws the facts, and
 * `AdvertisingCampaignList` the same figures in its cells, so each number and each ratio is counted in one place.
 */

/** A ratio in tenths of a per cent, or why it is not counted. */
export type TRatio =
    | { state: 'value'; tenths: number }
    /** A number of the ratio is not given by the marketplace. */
    | { state: 'absent' }
    /** The divisor is 0 (or less): there is nothing to divide by. */
    | { state: 'zero' }
    /** The spend belongs to a size, the numbers to the whole card: the ratio would be wrong. */
    | { state: 'wholeCard' };

/** One figure as it is shown: a count, an amount of money, a ratio wyo counted, or the words that say it is not given or counted. */
export type TFigure =
    | { kind: 'count'; value: number }
    | { kind: 'money'; value: number }
    | { kind: 'percent'; text: string }
    | { kind: 'missing'; text: string };

/** A campaign's figures; a product's also have the share of advertising in its revenue. */
export type TCampaignStatKey = 'shows' | 'clicks' | 'ctr' | 'toCart' | 'orders' | 'orderSum' | 'drr';
export type TStatKey = TCampaignStatKey | 'share';
export type TFigures = Record<TCampaignStatKey, TFigure> & { share?: TFigure };

/** The order in which the figures are listed. */
const ORDER: readonly TStatKey[] = ['shows', 'clicks', 'ctr', 'toCart', 'orders', 'orderSum', 'drr', 'share'];

/** The currency of the amounts: the statistics' sums are counted in roubles (the profit's own currency). */
const CURRENCY = 'RUB';

/** The number and the sign of per cent stay on one line. */
const NO_BREAK_SPACE = String.fromCharCode(0xa0);

/** `part` ÷ `whole` in tenths of a per cent, rounded to the nearest tenth; not counted when a number is absent or `whole` is 0. */
export function ratioOf(part: number | null | undefined, whole: number | null | undefined): TRatio {
    if (part === undefined || part === null || whole === undefined || whole === null) return { state: 'absent' };
    if (whole <= 0) return { state: 'zero' };
    return { state: 'value', tenths: Math.round((part * 1000) / whole) };
}

/** Tenths of a per cent as the language writes them with one decimal: 40 → «4,0 %». */
export function percentText(tenths: number, lang: TLocale): string {
    return `${decimalText((tenths / 10).toFixed(1), lang)}${NO_BREAK_SPACE}%`;
}

/** What the figures are counted from. */
export interface IAdvertisingStatsInput {
    stats: TAdvertisingStats;
    /** What ДРР divides: the campaign's spend (a product's list: the part tied to the product); absent when none is known. */
    spend: number | null | undefined;
    /** The product's advertising spend and revenue of the period, kopecks: with it «Доля рекламы в выручке» is listed. */
    share?: { spend: number; revenue: number };
    lang: TLocale;
}

/** A ratio as a figure: its percentage, or the words of why it is not counted. */
function ratioFigure(
    ratio: TRatio,
    reasons: { absent: string; zero: string; wholeCard: string },
    lang: TLocale
): TFigure {
    return ratio.state === 'value'
        ? { kind: 'percent', text: percentText(ratio.tenths, lang) }
        : { kind: 'missing', text: t(reasons[ratio.state], lang) };
}

/** A number the marketplace gives is a figure; one it does not give says so. */
function numberFigure(value: number | undefined, kind: 'count' | 'money', lang: TLocale): TFigure {
    return value === undefined ? { kind: 'missing', text: t('profit.stats.absent', lang) } : { kind, value };
}

/** The figures of the statistics of a campaign or a product, by key; `share` only when the input holds the product's own numbers. */
export function advertisingFigures({ stats, spend, share, lang }: IAdvertisingStatsInput): TFigures {
    const drr = stats.wholeCard ? ({ state: 'wholeCard' } as const) : ratioOf(spend, stats.orderSum);
    const figures = {
        shows: numberFigure(stats.shows, 'count', lang),
        clicks: numberFigure(stats.clicks, 'count', lang),
        ctr: ratioFigure(
            ratioOf(stats.clicks, stats.shows),
            { absent: 'profit.stats.ctr.absent', zero: 'profit.stats.ctr.zero', wholeCard: 'profit.stats.ctr.absent' },
            lang
        ),
        toCart: numberFigure(stats.toCart, 'count', lang),
        orders: numberFigure(stats.orders, 'count', lang),
        orderSum: numberFigure(stats.orderSum, 'money', lang),
        drr: ratioFigure(
            drr,
            {
                absent: 'profit.stats.drr.absent',
                zero: 'profit.stats.drr.zero',
                wholeCard: 'profit.stats.drr.wholeCard'
            },
            lang
        )
    };
    if (share === undefined) return figures;

    const ratio = stats.wholeCard ? ({ state: 'wholeCard' } as const) : ratioOf(share.spend, share.revenue);
    return {
        ...figures,
        share: ratioFigure(
            ratio,
            {
                absent: 'profit.stats.share.zero',
                zero: 'profit.stats.share.zero',
                wholeCard: 'profit.stats.share.wholeCard'
            },
            lang
        )
    };
}

/** The figures as the list `ProfitFacts` draws, each with its «?»; a ratio wyo counted is marked «посчитано wyo». */
export function advertisingStatsFacts(input: IAdvertisingStatsInput): IProfitFact[] {
    const { lang } = input;
    const figures = advertisingFigures(input);

    return ORDER.flatMap((key): IProfitFact[] => {
        const figure = figures[key];
        if (figure === undefined) return [];
        const base = { key, label: t(`profit.stats.${key}`, lang), help: t(`profit.stats.${key}.help`, lang) };
        switch (figure.kind) {
            case 'count':
                return [{ ...base, count: figure.value }];
            case 'money':
                return [{ ...base, amount: figure.value, currency: CURRENCY }];
            case 'percent':
                return [{ ...base, text: `${figure.text} · ${t('money.workedOut', lang)}` }];
            case 'missing':
                return [{ ...base, text: figure.text }];
        }
    });
}

/** What a product's campaigns add up to: the statistics and the spend ДРР divides. */
export interface ICampaignSum {
    stats: TAdvertisingStats;
    /** The spend of the campaigns that gave the sum of their orders; absent when none did. */
    spend: number | undefined;
}

/** A sum in which a number is absent until a row gives it. */
function plus(sum: number | undefined, value: number | undefined): number | undefined {
    return value === undefined ? sum : (sum ?? 0) + value;
}

/**
 * The statistics of a product's campaigns added up: a number no campaign gives stays absent, and the product is a whole card
 * when any campaign's numbers are. The sums of money are added only over the rouble campaigns, because amounts of two currencies
 * have no sum; `spend` is the `spendOf` amount (`billed` or `attributed`) of the rouble campaigns that gave the sum of their
 * orders, so ДРР never divides the spend of a campaign by the orders of the others.
 */
export function sumCampaignStats(
    campaigns: readonly TAdvertisingCampaign[],
    spendOf: 'billed' | 'attributed'
): ICampaignSum {
    const stats: TAdvertisingStats = { wholeCard: false };
    let spend: number | undefined;

    for (const campaign of campaigns) {
        const given = campaign.stats;
        stats.shows = plus(stats.shows, given.shows);
        stats.clicks = plus(stats.clicks, given.clicks);
        stats.toCart = plus(stats.toCart, given.toCart);
        stats.orders = plus(stats.orders, given.orders);
        stats.wholeCard ||= given.wholeCard;
        if (campaign.currency === CURRENCY && given.orderSum !== undefined) {
            stats.orderSum = plus(stats.orderSum, given.orderSum);
            spend = plus(spend, campaign[spendOf]);
        }
    }
    for (const key of ['shows', 'clicks', 'toCart', 'orders', 'orderSum'] as const) {
        if (stats[key] === undefined) delete stats[key];
    }

    return { stats, spend };
}
