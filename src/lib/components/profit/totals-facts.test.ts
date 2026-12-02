import { describe, expect, it } from 'vitest';
import { SECOND_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { totalsOf, uncountedOf } from '$test/support/profit';
import { totalsFacts } from './totals-facts';

const keysOf = (facts: { key: string }[]) => facts.map((fact) => fact.key);

/** The figures of a group of a period as a list for `ProfitFacts`: the same list on a marketplace's card, a product's marketplace and the business. */
describe('totalsFacts', () => {
    it('lists sold, returned, revenue, payout, cost, profit, tax and profit after tax, in this order, with the amounts of the group', () => {
        const facts = totalsFacts(totalsOf(), 'ru', { marketplaces: [], taxRate: 600 });

        expect(keysOf(facts)).toEqual([
            'sold',
            'returned',
            'revenue',
            'withheld',
            'payout',
            'cost',
            'profit',
            'tax',
            'afterTax'
        ]);
        expect(facts.find((fact) => fact.key === 'revenue')?.amount).toBe(100000);
        expect(facts.find((fact) => fact.key === 'withheld')).toMatchObject({ amount: 12000, workedOut: true });
        expect(facts.find((fact) => fact.key === 'tax')?.amount).toBe(7000);
        expect(facts.find((fact) => fact.key === 'afterTax')?.amount).toBe(51000);
    });

    it('lists the charges in place of the difference when the marketplace names them, and the refused units when there are some', () => {
        const facts = totalsFacts(
            totalsOf({
                refused: 3,
                charges: [
                    { kind: 'Комиссия', amount: 9000 },
                    { kind: 'Другое', amount: 3000 }
                ]
            }),
            'ru',
            { marketplaces: [SECOND_MARKETPLACE_CODE], taxRate: 0 }
        );

        expect(keysOf(facts)).toEqual([
            'sold',
            'returned',
            'refused',
            'revenue',
            'charge-0',
            'charge-1',
            'payout',
            'cost',
            'profit',
            'tax',
            'afterTax'
        ]);
        expect(facts.find((fact) => fact.key === 'charge-1')).toMatchObject({ label: 'Другое', amount: 3000 });
    });

    it('leaves out the difference when no unit was sold or returned, and when some record has no payout yet', () => {
        expect(
            keysOf(totalsFacts(totalsOf({ sold: 0, returned: 0 }), 'ru', { marketplaces: [], taxRate: 0 }))
        ).not.toContain('withheld');
        expect(keysOf(totalsFacts(totalsOf({ noPayout: 1 }), 'ru', { marketplaces: [], taxRate: 0 }))).not.toContain(
            'withheld'
        );
    });

    it('stops at the cost when the profit is not counted: no profit, no tax, no profit after tax', () => {
        const facts = totalsFacts(uncountedOf(), 'ru', { marketplaces: [], taxRate: 600 });

        expect(keysOf(facts).slice(-2)).toEqual(['payout', 'cost']);
    });

    it('gives the tax a sentence about where the rate is set while no rate is set, and marks a payout wyo worked out', () => {
        const facts = totalsFacts(totalsOf({ tax: undefined, afterTax: 58000, payoutWorkedOut: true }), 'ru', {
            marketplaces: [],
            taxRate: 0
        });

        expect(facts.find((fact) => fact.key === 'tax')?.text).toContain('Ставка налога не задана');
        expect(facts.find((fact) => fact.key === 'payout')?.workedOut).toBe(true);
    });
});
