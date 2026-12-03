import { t } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import type { IProfitFact, TChargeName, TProfitTotals } from './types';

/**
 * The figures of one group of a period — a marketplace, an account, a product at a marketplace, the whole business — as the list
 * `ProfitFacts` draws: units sold and returned (and refused before receipt, when there are some), the revenue, what the marketplace
 * kept, the payout, the charges beyond the payout, the cost of what was sold, and the profit, the tax's share and the profit after
 * tax. One list for every place that shows these numbers, so each is named, explained and ordered in one way.
 *
 * What the marketplace kept inside the payout is one figure that opens by kind (`ChargeBreakdown`, in the marketplace's own words:
 * `marketplaces` are the adapters whose texts word them, `chargeNames` the names a marketplace gave its numbered kinds), or, when it names
 * none, the price minus the payout, marked as worked out by wyo — left out while some record has no payout yet, because that
 * record's price would be counted as kept. What the money documents charge beyond the payout (delivery, storage, fines…) is a
 * second figure after the payout, because the profit is the payout less those charges less the cost. The advertising follows them
 * (`advertisingFacts`, Plan 12). Profit, tax and profit after tax are listed only when the profit is counted: where it is
 * not, `ProfitNotCounted` says why. `taxRate` of 0 means no rate is set: the tax is then a sentence saying where to set it.
 */
export function totalsFacts(
    totals: TProfitTotals,
    lang: TLocale,
    {
        marketplaces,
        taxRate,
        chargeNames = []
    }: { marketplaces: readonly string[]; taxRate: number; chargeNames?: readonly TChargeName[] }
): IProfitFact[] {
    const kept: IProfitFact[] =
        totals.charges.length > 0
            ? [
                  {
                      key: 'charges',
                      label: t('profit.totals.charges', lang),
                      help: t('profit.totals.charges.help', lang),
                      breakdown: { side: 'inside', charges: totals.charges, marketplaces, chargeNames }
                  }
              ]
            : totals.noPayout > 0 || totals.sold + totals.returned === 0
              ? []
              : [
                    {
                        key: 'withheld',
                        label: t('profit.totals.withheld', lang),
                        help: t('profit.totals.withheld.help', lang),
                        amount: totals.revenue - totals.payout,
                        workedOut: true
                    }
                ];

    const refused: IProfitFact[] =
        totals.refused > 0
            ? [
                  {
                      key: 'refused',
                      label: t('profit.totals.refused', lang),
                      help: t('profit.totals.refused.help', lang),
                      count: totals.refused
                  }
              ]
            : [];

    const beyond: IProfitFact[] =
        totals.beyond.length > 0
            ? [
                  {
                      key: 'beyond',
                      label: t('profit.totals.beyond', lang),
                      help: t('profit.totals.beyond.help', lang),
                      breakdown: {
                          side: 'beyond',
                          charges: totals.beyond,
                          marketplaces,
                          chargeNames,
                          withoutProduct: totals.withoutProduct
                      }
                  }
              ]
            : [];

    const upper: IProfitFact[] = [
        {
            key: 'sold',
            label: t('profit.totals.sold', lang),
            help: t('profit.totals.sold.help', lang),
            count: totals.sold
        },
        {
            key: 'returned',
            label: t('profit.totals.returned', lang),
            help: t('profit.totals.returned.help', lang),
            count: totals.returned
        },
        ...refused,
        {
            key: 'revenue',
            label: t('profit.totals.revenue', lang),
            help: t('profit.totals.revenue.help', lang),
            amount: totals.revenue
        },
        ...kept,
        {
            key: 'payout',
            label: t('profit.totals.payout', lang),
            help: t('profit.totals.payout.help', lang),
            amount: totals.payout,
            workedOut: totals.payoutWorkedOut
        },
        ...beyond,
        ...advertisingFacts(totals.advertising, lang),
        {
            key: 'cost',
            label: t('profit.totals.cost', lang),
            help: t('profit.totals.cost.help', lang),
            amount: totals.cost
        }
    ];
    if (totals.profit === undefined) return upper;

    const tax: IProfitFact = {
        key: 'tax',
        label: t('profit.totals.tax', lang),
        help: t('profit.totals.tax.help', lang),
        ...(taxRate > 0 && totals.tax !== undefined
            ? { amount: totals.tax }
            : { text: t('profit.totals.taxNone', lang) })
    };
    return [
        ...upper,
        {
            key: 'profit',
            label: t('profit.totals.profit', lang),
            help: t('profit.totals.profit.help', lang),
            amount: totals.profit
        },
        tax,
        {
            key: 'afterTax',
            label: t('profit.totals.afterTax', lang),
            help: t('profit.totals.afterTax.help', lang),
            amount: totals.afterTax
        }
    ];
}

/**
 * The advertising of a group (Plan 12), each figure only when it is not zero: «Реклама», what the profit counts — once, from the
 * money documents wherever they hold it, else from the advertising account's own list of charges (it is already among the charges
 * above, and is not subtracted again); the part of it no product's; the part the marketplaces paid with their bonuses; and the
 * spend of an advertising cabinet whose money the money documents already hold, shown beside and never subtracted.
 */
function advertisingFacts(advertising: TProfitTotals['advertising'], lang: TLocale): IProfitFact[] {
    const figures: [string, string, number][] = [
        ['advertising', 'profit.totals.advertising', advertising.spent],
        ['advertisingWithoutProduct', 'profit.totals.advertising.withoutProduct', advertising.withoutProduct],
        ['advertisingBonus', 'profit.totals.advertising.bonus', advertising.bonus],
        ['advertisingCabinet', 'profit.totals.advertising.cabinet', advertising.cabinet]
    ];

    return figures
        .filter(([, , amount]) => amount !== 0)
        .map(([key, text, amount]) => ({ key, label: t(text, lang), help: t(`${text}.help`, lang), amount }));
}
