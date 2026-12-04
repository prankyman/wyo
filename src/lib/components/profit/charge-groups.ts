import type { TChargeGroup, TWordedAmount } from './types';

/** The groups of a charge in the order the owner reads them (`profit.chargeGroup.<group>.name` and `.help` word each). */
export const CHARGE_GROUPS: readonly TChargeGroup[] = [
    'commission',
    'delivery',
    'storage',
    'acceptance',
    'fines',
    'loyalty',
    'deductions',
    'advertising',
    'other',
    'goods'
];

/** One group of charges: its amounts as the marketplace named them and their sum in kopecks. */
export interface IChargeGroupSum {
    group: TChargeGroup;
    total: number;
    amounts: TWordedAmount[];
}

/** The sum of amounts in kopecks; a negative amount is money the marketplace adds back. */
export function chargeSum(amounts: readonly TWordedAmount[]): number {
    return amounts.reduce((sum, amount) => sum + amount.amount, 0);
}

/**
 * The amounts gathered by the wyo server's group, in the fixed order of `CHARGE_GROUPS`, each group with its sum. An amount the
 * wyo server gave no group goes to «other», so no money is left out of a sum. A group with no amount is not listed. The amounts of
 * one kind in a group — a sale charged a delivery twice — are one row of that kind with their sum, where the kind first stood.
 */
export function groupCharges(amounts: readonly TWordedAmount[]): IChargeGroupSum[] {
    return CHARGE_GROUPS.flatMap((group) => {
        const own = byKind(amounts.filter((amount) => (amount.group ?? 'other') === group));
        return own.length === 0 ? [] : [{ group, total: chargeSum(own), amounts: own }];
    });
}

/** The amounts with the amounts of one kind added into the first of them. */
function byKind(amounts: readonly TWordedAmount[]): TWordedAmount[] {
    const kinds = new Map<string, TWordedAmount>();
    for (const amount of amounts) {
        const first = kinds.get(amount.kind);
        kinds.set(amount.kind, first ? { ...first, amount: first.amount + amount.amount } : amount);
    }
    return [...kinds.values()];
}
