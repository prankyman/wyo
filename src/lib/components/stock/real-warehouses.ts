import { hasMessage } from '$lib/i18n/i18n';
import type { TRealWarehouse, TRealWarehousePlace, TStockPlace } from './types';

/**
 * What the pieces of «Один склад у нескольких маркетплейсов» share: which places may be joined, how a place is named in a form's
 * ticks, when the section is drawn and which text words a refusal of the wyo server.
 */

/** The places a real warehouse may hold: the seller's own warehouses at the marketplaces, never a warehouse the marketplace runs. */
export function sellerPlaces(places: readonly TStockPlace[]): TStockPlace[] {
    return places.filter((place) => !place.own);
}

/**
 * Whether the section is drawn: the seller's warehouses are at two or more marketplaces, so one of them may be one physical
 * warehouse, or a real warehouse already exists (it must stay to be changed or split, whatever the accounts list now).
 */
export function realWarehousesShown(places: readonly TStockPlace[], warehouses: readonly TRealWarehouse[]): boolean {
    return warehouses.length > 0 || new Set(sellerPlaces(places).map((place) => place.marketplace)).size >= 2;
}

/** The identity of a place in a form's ticks: the account and the marketplace's number of the warehouse. */
export function placeKey(place: TRealWarehousePlace): string {
    return `${place.accountId}:${place.warehouse}`;
}

/** The place a tick's identity names (the account's number is up to the first colon; a warehouse's number may hold more). */
export function placeOfKey(key: string): TRealWarehousePlace {
    const colon = key.indexOf(':');
    return { accountId: Number(key.slice(0, colon)), warehouse: key.slice(colon + 1) };
}

/** The place of the list that a real warehouse's place names; undefined when no account lists it any more. */
export function placeIn(places: readonly TStockPlace[], of: TRealWarehousePlace): TStockPlace | undefined {
    return places.find((place) => !place.own && place.accountId === of.accountId && place.warehouse === of.warehouse);
}

/** The key of the text that words a refusal of the real warehouses' calls: `stock.real.refusal.<code>`, or null for the general texts. */
export function realWarehouseRefusal(code: string): string | null {
    const key = `stock.real.refusal.${code}`;
    return hasMessage(key) ? key : null;
}
