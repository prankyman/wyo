import { afterEach, describe, expect, it, vi } from 'vitest';
import { purchaseDetailsOf, purchaseListOf } from '$test/support/purchase';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { get: vi.fn() }
}));

import { api } from '$lib/api/api';
import { load } from './+page';

const get = vi.mocked(api.get);
const LIST = purchaseListOf();
const DETAILS = purchaseDetailsOf();

/** The wyo server's answer to each call of the page's load; a call listed in `refused` is refused with its code. */
function answers(refused: Record<string, { status: number; code: string }> = {}): void {
    get.mockImplementation(async (path: string) => {
        const refusal = Object.entries(refused).find(([start]) => path.startsWith(start));
        if (refusal) return { ok: false, status: refusal[1].status, refusal: { code: refusal[1].code } } as never;
        if (path.startsWith('/api/v1/purchase/products/')) return { ok: true, data: DETAILS } as never;
        return { ok: true, data: LIST } as never;
    });
}

const loadAt = (address: string) =>
    load({ url: new URL(address, 'http://localhost') } as Parameters<typeof load>[0]) as Promise<
        Record<string, unknown>
    >;

afterEach(() => get.mockReset());

describe('the load of «Закупка»', () => {
    it('reads one page of the list and nothing else for an address with no filter', async () => {
        answers();

        const data = await loadAt('/purchase');

        expect(get).toHaveBeenCalledExactlyOnceWith('/api/v1/purchase');
        expect(data).toEqual({
            filter: { state: '', supplier: '', q: '' },
            list: LIST,
            opened: null,
            refusal: null
        });
    });

    it('asks for the state, the supplier, the search and the page the address names', async () => {
        answers();

        const data = await loadAt('/purchase?state=due&supplier=%D0%A1%D0%B5%D0%B2%D0%B5%D1%80&q=DRESS&page=2');

        expect(get).toHaveBeenCalledExactlyOnceWith(
            '/api/v1/purchase?state=due&supplier=%D0%A1%D0%B5%D0%B2%D0%B5%D1%80&q=DRESS&page=2'
        );
        expect(data.filter).toEqual({ state: 'due', supplier: 'Север', q: 'DRESS' });
    });

    it('reads the product the address names, by its id written so that it cannot change the address', async () => {
        answers();

        const data = await loadAt('/purchase?row=b%3A2040000000017');

        expect(get).toHaveBeenCalledWith('/api/v1/purchase/products/b%3A2040000000017');
        expect(data.opened).toEqual(DETAILS);
    });

    it('opens no product when the wyo server does not know the one the address names, and keeps no refusal for it', async () => {
        answers({ '/api/v1/purchase/products/': { status: 404, code: 'not_found' } });

        const data = await loadAt('/purchase?row=gone');

        expect(data).toMatchObject({ opened: null, refusal: null, list: LIST });
    });

    it('keeps the refusal’s code when the list cannot be read', async () => {
        answers({
            '/api/v1/purchase?': { status: 500, code: 'internal' },
            '/api/v1/purchase': { status: 500, code: 'internal' }
        });

        await expect(loadAt('/purchase')).resolves.toMatchObject({ list: null, refusal: 'internal' });
    });

    it('shows the whole list for an address it cannot read', async () => {
        answers();

        const data = await loadAt('/purchase?state=lost');

        expect(data.filter).toEqual({ state: '', supplier: '', q: '' });
        expect(get).toHaveBeenCalledExactlyOnceWith('/api/v1/purchase');
    });
});
