import type { TPurchaseOverview } from '$lib/components/overview/types';

/**
 * The card «Закупка» of «Обзор» as the wyo server gives it (`GET /api/v1/overview/purchase`): 5 products to order now, 1 of them
 * running out before a delivery ordered today arrives, 3 soon, the nearest day to order by 3 December 2026, 43 200 ₽ to buy
 * (4 320 000 kopecks) without 2 products that have no cost price, and 1 order to a supplier past its day. `overrides` change what
 * a test needs.
 */
export function purchaseOverviewOf(overrides: Partial<TPurchaseOverview> = {}): TPurchaseOverview {
    return {
        due: 5,
        urgent: 1,
        soon: 3,
        nearest: '2026-12-03',
        sum: 4_320_000,
        withoutPrice: 2,
        late: 1,
        long: 0,
        ...overrides
    };
}
