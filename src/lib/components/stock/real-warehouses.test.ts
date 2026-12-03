import { describe, expect, it } from 'vitest';
import { SECOND_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { placeOf } from '$test/support/stock';
import {
    placeIn,
    placeKey,
    placeOfKey,
    realWarehouseRefusal,
    realWarehousesShown,
    sellerPlaces
} from './real-warehouses';
import type { TRealWarehouse } from './types';

const OWN = placeOf({ id: 'own-1', own: true });
const SELLER_ONE = placeOf({ id: 'seller-1' });
const SELLER_TWO = placeOf({
    id: 'seller-2',
    accountId: 8,
    marketplace: SECOND_MARKETPLACE_CODE,
    warehouse: '9'
});
const JOINED: TRealWarehouse = { id: 3, name: 'Склад на Ленина', places: [{ accountId: 7, warehouse: '501' }] };

/** What the pieces of «Один склад у нескольких маркетплейсов» share. */
describe('sellerPlaces', () => {
    it('keeps the seller’s own warehouses and drops the warehouses a marketplace runs itself', () => {
        expect(sellerPlaces([OWN, SELLER_ONE, SELLER_TWO]).map((place) => place.id)).toEqual(['seller-1', 'seller-2']);
    });
});

describe('realWarehousesShown', () => {
    it('is false while the seller’s warehouses are at one marketplace and nothing is joined', () => {
        expect(realWarehousesShown([OWN, SELLER_ONE], [])).toBe(false);
    });

    it('is false when only a warehouse the marketplace runs is at the second marketplace', () => {
        expect(realWarehousesShown([SELLER_ONE, { ...SELLER_TWO, own: true }], [])).toBe(false);
    });

    it('is true when the seller’s warehouses are at two marketplaces', () => {
        expect(realWarehousesShown([SELLER_ONE, SELLER_TWO], [])).toBe(true);
    });

    it('is true while a real warehouse exists, whatever the accounts list now', () => {
        expect(realWarehousesShown([], [JOINED])).toBe(true);
    });
});

describe('placeKey and placeOfKey', () => {
    it('write a place as its account and warehouse and read it back, also when the warehouse’s number holds a colon', () => {
        expect(placeKey({ accountId: 7, warehouse: '501' })).toBe('7:501');
        expect(placeOfKey('7:501')).toEqual({ accountId: 7, warehouse: '501' });
        expect(placeOfKey('7:a:b')).toEqual({ accountId: 7, warehouse: 'a:b' });
    });
});

describe('placeIn', () => {
    it('finds the seller’s place a real warehouse names, and nothing for a place no account lists or a warehouse the marketplace runs', () => {
        expect(placeIn([OWN, SELLER_ONE], { accountId: 7, warehouse: '501' })).toBe(SELLER_ONE);
        expect(placeIn([SELLER_ONE], { accountId: 7, warehouse: '999' })).toBeUndefined();
        expect(placeIn([OWN], { accountId: 7, warehouse: '501' })).toBeUndefined();
    });
});

describe('realWarehouseRefusal', () => {
    it('gives the text of a refusal that has one here, and nothing for a code the general texts word', () => {
        expect(realWarehouseRefusal('exists')).toBe('stock.real.refusal.exists');
        expect(realWarehouseRefusal('internal')).toBeNull();
    });
});
