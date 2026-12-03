import { describe, expect, it } from 'vitest';
import {
    advertisingFigures,
    advertisingStatsFacts,
    percentText,
    ratioOf,
    sumCampaignStats,
    type TFigure
} from './advertising-stats';
import { campaignOf } from '$test/support/profit';

const NBSP = String.fromCharCode(0xa0);
const FULL = { shows: 1000, clicks: 40, toCart: 12, orders: 2, orderSum: 250000, wholeCard: false };

/** The statistics of an advertising campaign or product: the numbers as given, and the three ratios wyo counts from them. */
describe('ratioOf', () => {
    it('counts a ratio in tenths of a per cent, rounded to the nearest tenth', () => {
        expect(ratioOf(40, 1000)).toEqual({ state: 'value', tenths: 40 });
        expect(ratioOf(1, 3)).toEqual({ state: 'value', tenths: 333 });
        expect(ratioOf(2, 3)).toEqual({ state: 'value', tenths: 667 });
        expect(ratioOf(0, 500)).toEqual({ state: 'value', tenths: 0 });
    });

    it('is not counted when a number is absent, and never as 0 when the divisor is 0', () => {
        expect(ratioOf(undefined, 1000)).toEqual({ state: 'absent' });
        expect(ratioOf(40, undefined)).toEqual({ state: 'absent' });
        expect(ratioOf(40, 0)).toEqual({ state: 'zero' });
        expect(ratioOf(undefined, 0)).toEqual({ state: 'absent' });
    });
});

describe('percentText', () => {
    it('writes tenths of a per cent with one decimal and the language’s comma, the number and the sign on one line', () => {
        expect(percentText(40, 'ru')).toBe(`4,0${NBSP}%`);
        expect(percentText(308, 'ru')).toBe(`30,8${NBSP}%`);
        expect(percentText(0, 'ru')).toBe(`0,0${NBSP}%`);
        expect(percentText(1234, 'ru')).toBe(`123,4${NBSP}%`);
    });
});

describe('advertisingFigures', () => {
    const textOf = (figure: TFigure | undefined) =>
        figure && (figure.kind === 'percent' || figure.kind === 'missing') ? figure.text : null;

    it('gives the numbers as they were given and CTR and ДРР counted from them', () => {
        const figures = advertisingFigures({ stats: FULL, spend: 50000, lang: 'ru' });

        expect(figures.shows).toEqual({ kind: 'count', value: 1000 });
        expect(figures.clicks).toEqual({ kind: 'count', value: 40 });
        expect(figures.toCart).toEqual({ kind: 'count', value: 12 });
        expect(figures.orders).toEqual({ kind: 'count', value: 2 });
        expect(figures.orderSum).toEqual({ kind: 'money', value: 250000 });
        expect(textOf(figures.ctr)).toBe(`4,0${NBSP}%`);
        expect(textOf(figures.drr)).toBe(`20,0${NBSP}%`);
        expect(figures.share).toBeUndefined();
    });

    it('shows a number the marketplace does not give as missing, never as 0', () => {
        const figures = advertisingFigures({ stats: { wholeCard: false }, spend: 50000, lang: 'ru' });

        for (const key of ['shows', 'clicks', 'toCart', 'orders', 'orderSum'] as const) {
            expect(figures[key]).toEqual({ kind: 'missing', text: 'маркетплейс не даёт этих данных' });
        }
        expect(textOf(figures.ctr)).toBe('не посчитан: маркетплейс не даёт показы или клики');
        expect(textOf(figures.drr)).toBe('не посчитан: маркетплейс не даёт сумму заказов из рекламы');
    });

    it('does not count a ratio whose divisor is 0, and says why', () => {
        const figures = advertisingFigures({
            stats: { ...FULL, shows: 0, clicks: 0, orderSum: 0 },
            spend: 50000,
            lang: 'ru'
        });

        expect(figures.shows).toEqual({ kind: 'count', value: 0 });
        expect(textOf(figures.ctr)).toBe('не посчитан: показов не было, а делить на ноль нельзя');
        expect(textOf(figures.drr)).toBe('не посчитан: сумма заказов из рекламы равна нулю, а делить на ноль нельзя');
    });

    it('does not count ДРР or the share of a whole card, where the spend is the size’s and the orders the card’s', () => {
        const figures = advertisingFigures({
            stats: { ...FULL, wholeCard: true },
            spend: 50000,
            share: { spend: 50000, revenue: 1000000 },
            lang: 'ru'
        });

        expect(textOf(figures.ctr)).toBe(`4,0${NBSP}%`);
        expect(textOf(figures.drr)).toBe('не посчитан: расход относится к размеру, а заказы — ко всей карточке');
        expect(textOf(figures.share)).toBe('не посчитана: расход относится к размеру, а выручка — ко всей карточке');
    });

    it('counts the share of the product’s revenue, and says why when the revenue is 0', () => {
        const counted = advertisingFigures({
            stats: FULL,
            spend: 50000,
            share: { spend: 50000, revenue: 1000000 },
            lang: 'ru'
        });
        expect(textOf(counted.share)).toBe(`5,0${NBSP}%`);

        const none = advertisingFigures({ stats: FULL, spend: 50000, share: { spend: 50000, revenue: 0 }, lang: 'ru' });
        expect(textOf(none.share)).toBe('не посчитана: выручки товара за период нет, а делить на ноль нельзя');
    });

    it('does not count ДРР without a spend to divide, and says the marketplace’s sum of orders is what is missing', () => {
        const figures = advertisingFigures({ stats: FULL, spend: undefined, lang: 'ru' });

        expect(textOf(figures.drr)).toBe('не посчитан: маркетплейс не даёт сумму заказов из рекламы');
    });
});

describe('advertisingStatsFacts', () => {
    it('lists the figures in order, marks the counted ones «посчитано wyo», and leaves the share out of a campaign', () => {
        const facts = advertisingStatsFacts({ stats: FULL, spend: 50000, lang: 'ru' });

        expect(facts.map((fact) => fact.key)).toEqual([
            'shows',
            'clicks',
            'ctr',
            'toCart',
            'orders',
            'orderSum',
            'drr'
        ]);
        expect(facts[0]).toMatchObject({ key: 'shows', label: 'Показы', count: 1000 });
        expect(facts[2]).toMatchObject({ key: 'ctr', label: 'CTR', text: `4,0${NBSP}% · посчитано wyo` });
        expect(facts[5]).toMatchObject({ key: 'orderSum', amount: 250000, currency: 'RUB' });
        expect(facts[6]).toMatchObject({ key: 'drr', text: `20,0${NBSP}% · посчитано wyo` });
        for (const fact of facts) expect(fact.help).toBeTruthy();
    });

    it('adds «Доля рекламы в выручке» for a product, and shows a missing number as the marketplace’s silence, not marked as counted', () => {
        const facts = advertisingStatsFacts({
            stats: { wholeCard: false },
            spend: 50000,
            share: { spend: 50000, revenue: 1000000 },
            lang: 'ru'
        });

        expect(facts.map((fact) => fact.key)).toContain('share');
        expect(facts.find((fact) => fact.key === 'shows')).toMatchObject({ text: 'маркетплейс не даёт этих данных' });
        expect(facts.find((fact) => fact.key === 'orderSum')).toMatchObject({
            text: 'маркетплейс не даёт этих данных'
        });
        expect(facts.find((fact) => fact.key === 'ctr')?.text).not.toContain('посчитано wyo');
        expect(facts.find((fact) => fact.key === 'share')).toMatchObject({ text: `5,0${NBSP}% · посчитано wyo` });
    });
});

describe('sumCampaignStats', () => {
    it('adds the campaigns’ numbers, and keeps a number absent when no campaign gives it', () => {
        const sum = sumCampaignStats(
            [
                campaignOf({
                    attributed: 9000,
                    stats: { shows: 100, clicks: 4, orders: 1, orderSum: 100000, wholeCard: false }
                }),
                campaignOf({ attributed: 1000, stats: { shows: 50, clicks: 1, orderSum: 50000, wholeCard: false } })
            ],
            'attributed'
        );

        expect(sum.stats).toEqual({ shows: 150, clicks: 5, orders: 1, orderSum: 150000, wholeCard: false });
        expect(sum.stats.toCart).toBeUndefined();
        expect(sum.spend).toBe(10000);
    });

    it('divides only by the campaigns that gave the sum of their orders, so the spend of the others is left out of ДРР', () => {
        const sum = sumCampaignStats(
            [
                campaignOf({ billed: 15000, stats: { orderSum: 100000, wholeCard: false } }),
                campaignOf({ billed: 7000, stats: { shows: 10, wholeCard: false } })
            ],
            'billed'
        );

        expect(sum.stats.orderSum).toBe(100000);
        expect(sum.spend).toBe(15000);
    });

    it('has no spend to divide by when no campaign gives the sum of its orders, and is a whole card when any is', () => {
        const none = sumCampaignStats([campaignOf({ stats: { shows: 10, wholeCard: true } })], 'attributed');

        expect(none.spend).toBeUndefined();
        expect(none.stats.wholeCard).toBe(true);
        expect(sumCampaignStats([], 'attributed').stats).toEqual({ wholeCard: false });
    });

    it('adds money only of the rouble campaigns, because the sum of two currencies is no amount', () => {
        const sum = sumCampaignStats(
            [
                campaignOf({ attributed: 100, stats: { orderSum: 1000, shows: 5, wholeCard: false } }),
                campaignOf({ currency: 'KZT', attributed: 900, stats: { orderSum: 9000, shows: 5, wholeCard: false } })
            ],
            'attributed'
        );

        expect(sum.stats).toMatchObject({ shows: 10, orderSum: 1000 });
        expect(sum.spend).toBe(100);
    });
});
