import { describe, expect, it } from 'vitest';
import { CHARGE_GROUPS, chargeSum, groupCharges } from './charge-groups';

/** The kinds of a marketplace's charges gathered into the wyo server's groups, in the order the owner reads them. */
describe('groupCharges', () => {
    it('gathers the amounts by their group in the fixed order, with each group’s sum, and leaves out the groups with nothing in them', () => {
        const groups = groupCharges([
            { kind: 'fine', amount: 5000, group: 'fines' },
            { kind: 'sale', amount: 12000, group: 'commission' },
            { kind: 'acquiring', amount: 3000, group: 'commission' },
            { kind: 'delivery', amount: 7000, group: 'delivery' }
        ]);

        expect(groups.map((group) => group.group)).toEqual(['commission', 'delivery', 'fines']);
        expect(groups[0]).toEqual({
            group: 'commission',
            total: 15000,
            amounts: [
                { kind: 'sale', amount: 12000, group: 'commission' },
                { kind: 'acquiring', amount: 3000, group: 'commission' }
            ]
        });
    });

    it('puts an amount without a group into «other», and keeps an amount that adds money back (a negative one) in its sum', () => {
        const groups = groupCharges([
            { kind: 'unknown', amount: 1000 },
            { kind: 'refund', amount: -400, group: 'other' }
        ]);

        expect(groups).toEqual([
            {
                group: 'other',
                total: 600,
                amounts: [
                    { kind: 'unknown', amount: 1000 },
                    { kind: 'refund', amount: -400, group: 'other' }
                ]
            }
        ]);
    });

    it('adds the amounts of one kind that a sale was charged twice into one row of that kind, where the kind first stood', () => {
        const groups = groupCharges([
            { kind: 'delivery', amount: 7000, group: 'delivery' },
            { kind: 'return', amount: 2000, group: 'delivery' },
            { kind: 'delivery', amount: 3000, group: 'delivery' }
        ]);

        expect(groups).toEqual([
            {
                group: 'delivery',
                total: 12000,
                amounts: [
                    { kind: 'delivery', amount: 10000, group: 'delivery' },
                    { kind: 'return', amount: 2000, group: 'delivery' }
                ]
            }
        ]);
    });

    it('lists no group when there is no amount, and names the nine groups in the order of the screen', () => {
        expect(groupCharges([])).toEqual([]);
        expect(CHARGE_GROUPS).toEqual([
            'commission',
            'delivery',
            'storage',
            'acceptance',
            'fines',
            'loyalty',
            'deductions',
            'advertising',
            'other'
        ]);
    });
});

describe('chargeSum', () => {
    it('adds the amounts in kopecks', () => {
        expect(
            chargeSum([
                { kind: 'a', amount: 100 },
                { kind: 'b', amount: -30 }
            ])
        ).toBe(70);
        expect(chargeSum([])).toBe(0);
    });
});
