import type { TOrderScheme } from '$lib/components/orders/types';

/**
 * Whether the seller packs an order of this scheme: FBS, Express, DBS (the seller delivers the order itself) and C&C (the buyer
 * collects it from the seller's shop), whose orders the seller packs in a warehouse or a shop of its own. The other schemes (FBO,
 * FBY) are packed by the marketplace, so such an order has no warehouse of the seller's and nothing to hand over.
 */
export function sellerPacks(scheme: TOrderScheme): boolean {
    return scheme === 'fbs' || scheme === 'express' || scheme === 'dbs' || scheme === 'pickup';
}
