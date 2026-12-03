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

    it('lists the charges kept inside the payout as one figure that opens by kind, in place of the difference, and the refused units when there are some', () => {
        const names = [
            { marketplace: SECOND_MARKETPLACE_CODE, number: '42', name: 'Логистика', description: 'Плата.' }
        ];
        const charges = [
            { kind: 'Комиссия', amount: 9000, group: 'commission' as const },
            { kind: 'Другое', amount: 3000 }
        ];
        const facts = totalsFacts(totalsOf({ refused: 3, charges }), 'ru', {
            marketplaces: [SECOND_MARKETPLACE_CODE],
            taxRate: 0,
            chargeNames: names
        });

        expect(keysOf(facts)).toEqual([
            'sold',
            'returned',
            'refused',
            'revenue',
            'charges',
            'payout',
            'cost',
            'profit',
            'tax',
            'afterTax'
        ]);
        expect(facts.find((fact) => fact.key === 'charges')).toMatchObject({
            label: 'Удержано маркетплейсом',
            breakdown: { side: 'inside', charges, marketplaces: [SECOND_MARKETPLACE_CODE], chargeNames: names }
        });
    });

    it('lists the charges beyond the payout after the payout, with the part that belongs to no product, and none when there are none', () => {
        const beyond = [
            { kind: 'delivery', amount: 50000, group: 'delivery' as const },
            { kind: 'subscription', amount: 30000, group: 'other' as const }
        ];
        const facts = totalsFacts(totalsOf({ beyond, beyondTotal: 80000, withoutProduct: 30000, final: true }), 'ru', {
            marketplaces: [SECOND_MARKETPLACE_CODE],
            taxRate: 0
        });

        expect(keysOf(facts).slice(3, 7)).toEqual(['withheld', 'payout', 'beyond', 'cost']);
        expect(facts.find((fact) => fact.key === 'beyond')).toMatchObject({
            label: 'Удержания сверх выплаты',
            breakdown: { side: 'beyond', charges: beyond, withoutProduct: 30000 }
        });
        expect(keysOf(totalsFacts(totalsOf(), 'ru', { marketplaces: [], taxRate: 0 }))).not.toContain('beyond');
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

    it('lists the advertising after the charges beyond the payout: what is counted, the parts of no product and paid by bonuses, and a cabinet shown beside', () => {
        const facts = totalsFacts(
            totalsOf({ advertising: { spent: 12000, withoutProduct: 5000, bonus: 2000, cabinet: 20000 } }),
            'ru',
            { marketplaces: [], taxRate: 0 }
        );

        expect(keysOf(facts).slice(4, 9)).toEqual([
            'payout',
            'advertising',
            'advertisingWithoutProduct',
            'advertisingBonus',
            'advertisingCabinet'
        ]);
        expect(facts.find((fact) => fact.key === 'advertising')).toMatchObject({ label: 'Реклама', amount: 12000 });
        expect(facts.find((fact) => fact.key === 'advertisingWithoutProduct')?.amount).toBe(5000);
        expect(facts.find((fact) => fact.key === 'advertisingBonus')?.amount).toBe(2000);
        expect(facts.find((fact) => fact.key === 'advertisingCabinet')?.amount).toBe(20000);
    });

    it('lists no advertising when none was spent, and only a cabinet shown beside when the money documents hold all of it', () => {
        expect(keysOf(totalsFacts(totalsOf(), 'ru', { marketplaces: [], taxRate: 0 }))).not.toContain('advertising');

        const beside = totalsFacts(
            totalsOf({ advertising: { spent: 0, withoutProduct: 0, bonus: 0, cabinet: 20000 } }),
            'ru',
            { marketplaces: [], taxRate: 0 }
        );
        expect(keysOf(beside).filter((key) => key.startsWith('advertising'))).toEqual(['advertisingCabinet']);
    });
});
