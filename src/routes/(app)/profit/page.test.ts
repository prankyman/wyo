import { afterEach, describe, expect, it, vi } from 'vitest';
import { accountOf, MARKETPLACE } from '$test/support/marketplaces';
import {
    campaignListOf,
    costProductOf,
    moneyDocumentListOf,
    profitAnswerOf,
    profitProductOf,
    saleOf
} from '$test/support/profit';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { get: vi.fn() }
}));

import { api } from '$lib/api/api';
import { load } from './+page';

const get = vi.mocked(api.get);
const PROFIT = profitAnswerOf();
const PRODUCTS = {
    products: [profitProductOf(), profitProductOf({ product: costProductOf({ id: 'a:HAT', article: 'HAT' }) })],
    total: 2,
    page: 2,
    pageSize: 50
};
const DOCUMENTS = moneyDocumentListOf();
const CAMPAIGNS = campaignListOf();
const SALES = { sales: [saleOf(), saleOf({ id: 42, number: 'S9002' })], total: 2, page: 1, pageSize: 50 };

/** The wyo server's answer to each call of the page's load; a call listed in `refused` is refused with its code. */
function answers(refused: Record<string, { status: number; code: string }> = {}): void {
    get.mockImplementation(async (path: string) => {
        const refusal = Object.entries(refused).find(([start]) => path.startsWith(start));
        if (refusal) return { ok: false, status: refusal[1].status, refusal: { code: refusal[1].code } } as never;
        if (path.startsWith('/api/v1/money/documents')) return { ok: true, data: DOCUMENTS } as never;
        if (path.startsWith('/api/v1/advertising/campaigns')) return { ok: true, data: CAMPAIGNS } as never;
        if (path.startsWith('/api/v1/profit/products')) return { ok: true, data: PRODUCTS } as never;
        if (path.startsWith('/api/v1/profit')) return { ok: true, data: PROFIT } as never;
        if (path.startsWith('/api/v1/sales')) return { ok: true, data: SALES } as never;
        if (path === '/api/v1/accounts') return { ok: true, data: { accounts: [accountOf()] } } as never;
        return { ok: true, data: { marketplaces: [MARKETPLACE] } } as never;
    });
}

const loadAt = (address: string) =>
    load({ url: new URL(address, 'http://localhost') } as Parameters<typeof load>[0]) as Promise<
        Record<string, unknown>
    >;

afterEach(() => get.mockReset());

describe('the load of «Прибыль»', () => {
    it('reads the period’s numbers, the money documents, the campaigns, the accounts and the adapters for the tab «По маркетплейсам», and no list', async () => {
        answers();

        const data = await loadAt('/profit');

        expect(get).toHaveBeenCalledTimes(5);
        expect(get).toHaveBeenCalledWith('/api/v1/profit');
        expect(get).toHaveBeenCalledWith('/api/v1/money/documents');
        expect(get).toHaveBeenCalledWith('/api/v1/advertising/campaigns');
        expect(data).toEqual({
            tab: 'marketplaces',
            filter: { from: '', to: '', q: '', filter: '', kind: '' },
            profit: PROFIT,
            documents: DOCUMENTS,
            campaigns: CAMPAIGNS,
            accounts: [accountOf()],
            marketplaces: [MARKETPLACE],
            products: null,
            sales: null,
            opened: null,
            refusal: null
        });
    });

    it('asks for the period the address holds, in every call', async () => {
        answers();

        await loadAt('/profit?tab=products&from=2026-11-01&to=2026-11-18');

        expect(get).toHaveBeenCalledWith('/api/v1/profit?from=2026-11-01&to=2026-11-18');
        expect(get).toHaveBeenCalledWith('/api/v1/profit/products?from=2026-11-01&to=2026-11-18');
        await loadAt('/profit?from=2026-11-01&to=2026-11-18');
        expect(get).toHaveBeenCalledWith('/api/v1/money/documents?from=2026-11-01&to=2026-11-18');
    });

    it('reads the page of products for «По товарам» with the search and the list, and opens the row the address names from that page', async () => {
        answers();

        const data = await loadAt('/profit?tab=products&q=HAT&filter=withoutCost&page=2&row=a%3AHAT');

        expect(get).toHaveBeenCalledWith('/api/v1/profit/products?filter=withoutCost&q=HAT&page=2');
        expect(get).not.toHaveBeenCalledWith(expect.stringContaining('/api/v1/sales'));
        expect(data).toMatchObject({ tab: 'products', products: PRODUCTS, sales: null, documents: null });
        expect(get).not.toHaveBeenCalledWith(expect.stringContaining('/api/v1/money/documents'));
        expect(data.opened).toEqual(PRODUCTS.products[1]);
        // The campaigns of the product the address opens, of the period.
        expect(get).toHaveBeenCalledWith('/api/v1/advertising/campaigns?product=a%3AHAT');
        expect(data.campaigns).toEqual(CAMPAIGNS);
    });

    it('reads the page of records for «Продажи и возвраты» with the kind and the search, and opens the record the address names', async () => {
        answers();

        const data = await loadAt('/profit?tab=sales&kind=return&q=ORD-77&row=42');

        expect(get).toHaveBeenCalledWith('/api/v1/sales?kind=return&q=ORD-77');
        expect(data).toMatchObject({ tab: 'sales', sales: SALES, products: null });
        expect(data.opened).toEqual(SALES.sales[1]);
    });

    it('opens no row when the address names one that is not on the page', async () => {
        answers();

        await expect(loadAt('/profit?tab=sales&row=999')).resolves.toMatchObject({ opened: null });
        await expect(loadAt('/profit?tab=products&row=gone')).resolves.toMatchObject({ opened: null });
    });

    it('takes the tab «По маркетплейсам» for a tab it does not know, and the whole period for an address it cannot read', async () => {
        answers();

        const data = await loadAt('/profit?tab=money&from=yesterday');

        expect(data).toMatchObject({ tab: 'marketplaces', filter: { from: '', to: '' } });
        expect(get).toHaveBeenCalledWith('/api/v1/profit');
    });

    it('keeps the refusal’s code when the numbers or a list cannot be read', async () => {
        answers({ '/api/v1/profit': { status: 500, code: 'internal' } });
        await expect(loadAt('/profit')).resolves.toMatchObject({ profit: null, refusal: 'internal' });

        answers({ '/api/v1/sales': { status: 500, code: 'internal' } });
        await expect(loadAt('/profit?tab=sales')).resolves.toMatchObject({ sales: null, refusal: 'internal' });

        answers({ '/api/v1/money/documents': { status: 500, code: 'internal' } });
        await expect(loadAt('/profit')).resolves.toMatchObject({ documents: null, refusal: 'internal' });
    });
});
