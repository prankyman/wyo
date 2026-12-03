import { afterEach, describe, expect, it, vi } from 'vitest';
import { accountOf, MARKETPLACE } from '$test/support/marketplaces';
import { matchedOf, placeOf, placeProductsOf, stockProductOf, stockRowOf } from '$test/support/stock';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { get: vi.fn() }
}));

import { api } from '$lib/api/api';
import { load } from './+page';

const get = vi.mocked(api.get);
const PLACES = { places: [placeOf()], refresh: { nextAllowedAt: '2026-11-18T12:05:00' } };
const PLACE_PRODUCTS = placeProductsOf({
    rows: [stockRowOf(), stockRowOf({ product: stockProductOf({ number: '12', article: 'HAT' }) })],
    page: 2
});
const MATCHED = { products: [matchedOf()], total: 1, page: 1, pageSize: 50 };
const REAL_WAREHOUSES = {
    warehouses: [{ id: 3, name: 'Склад на Ленина', places: [{ accountId: 7, warehouse: '501' }] }]
};

/** The wyo server's answer to each call of the page's load; a call listed in `refused` is refused with its code. */
function answers(refused: Record<string, { status: number; code: string }> = {}): void {
    get.mockImplementation(async (path: string) => {
        const refusal = Object.entries(refused).find(([start]) => path.startsWith(start));
        if (refusal) return { ok: false, status: refusal[1].status, refusal: { code: refusal[1].code } } as never;
        if (path === '/api/v1/stock/real-warehouses') return { ok: true, data: REAL_WAREHOUSES } as never;
        if (path.startsWith('/api/v1/stock/places/')) return { ok: true, data: PLACE_PRODUCTS } as never;
        if (path.startsWith('/api/v1/stock/places')) return { ok: true, data: PLACES } as never;
        if (path.startsWith('/api/v1/stock/products')) return { ok: true, data: MATCHED } as never;
        if (path === '/api/v1/accounts') return { ok: true, data: { accounts: [accountOf()] } } as never;
        return { ok: true, data: { marketplaces: [MARKETPLACE] } } as never;
    });
}

const loadAt = (address: string) =>
    load({ url: new URL(address, 'http://localhost') } as Parameters<typeof load>[0]) as Promise<
        Record<string, unknown>
    >;

afterEach(() => get.mockReset());

describe('the load of «Остатки»', () => {
    it('reads the places, the accounts, the adapters and the real warehouses for the view «По складам», and nothing of any one place', async () => {
        answers();

        const data = await loadAt('/stock');

        expect(get).toHaveBeenCalledTimes(4);
        expect(get).toHaveBeenCalledWith('/api/v1/stock/places');
        expect(get).toHaveBeenCalledWith('/api/v1/stock/real-warehouses');
        expect(data).toEqual({
            view: 'places',
            filter: { q: '' },
            placeId: '',
            places: PLACES.places,
            refresh: PLACES.refresh,
            accounts: [accountOf()],
            marketplaces: [MARKETPLACE],
            realWarehouses: REAL_WAREHOUSES.warehouses,
            placeProducts: null,
            placeMissing: false,
            products: null,
            opened: null,
            refusal: null
        });
    });

    it('reads the page of products of the place the address names, with the search, and opens the row it names from that page', async () => {
        answers();

        const data = await loadAt('/stock?place=wh-7-501&q=DRESS&page=2&row=12');

        expect(get).toHaveBeenCalledWith('/api/v1/stock/places/wh-7-501/products?q=DRESS&page=2');
        expect(data.placeId).toBe('wh-7-501');
        expect(data.placeProducts).toEqual(PLACE_PRODUCTS);
        expect(data.filter).toEqual({ q: 'DRESS' });
        expect(data.opened).toEqual(PLACE_PRODUCTS.rows[1]);
    });

    it('opens no row when the address names one that is not on the page, and writes a place’s id so that it cannot change the address', async () => {
        answers();

        const data = await loadAt('/stock?place=a%2Fb%3Fc&row=999');

        expect(get).toHaveBeenCalledWith('/api/v1/stock/places/a%2Fb%3Fc/products');
        expect(data.opened).toBeNull();
    });

    it('reads the page of matched products for the view «По товарам», and not the places’ products', async () => {
        answers();

        const data = await loadAt('/stock?view=products&q=4601234567890&page=3&place=wh-7-501');

        expect(get).toHaveBeenCalledWith('/api/v1/stock/products?q=4601234567890&page=3');
        expect(get).not.toHaveBeenCalledWith(expect.stringContaining('/api/v1/stock/places/'));
        expect(data).toMatchObject({ view: 'products', products: MATCHED, placeProducts: null });
    });

    it('reads the real warehouses only for the list of places: not for a place’s products and not for the view «По товарам»', async () => {
        answers();
        await loadAt('/stock?place=wh-7-501');
        await loadAt('/stock?view=products');

        expect(get).not.toHaveBeenCalledWith('/api/v1/stock/real-warehouses');
    });

    it('keeps no refusal when the real warehouses cannot be read: the section is left out and the list of places stands', async () => {
        answers({ '/api/v1/stock/real-warehouses': { status: 500, code: 'internal' } });

        const data = await loadAt('/stock');

        expect(data).toMatchObject({ realWarehouses: [], places: PLACES.places, refusal: null });
    });

    it('says the place is missing, and keeps no refusal, when the wyo server does not know the place', async () => {
        answers({ '/api/v1/stock/places/': { status: 404, code: 'not_found' } });

        const data = await loadAt('/stock?place=gone');

        expect(data).toMatchObject({ placeMissing: true, placeProducts: null, refusal: null });
    });

    it('keeps the refusal’s code when the places or the products cannot be read', async () => {
        answers({ '/api/v1/stock/places': { status: 500, code: 'internal' } });
        await expect(loadAt('/stock')).resolves.toMatchObject({ places: [], refusal: 'internal' });

        answers({ '/api/v1/stock/products': { status: 500, code: 'internal' } });
        await expect(loadAt('/stock?view=products')).resolves.toMatchObject({ products: null, refusal: 'internal' });
    });
});
