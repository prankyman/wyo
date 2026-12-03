import { api } from '$lib/api/api';
import type { TPurchaseDetails, TPurchaseList } from '$lib/components/purchase/types';
import { apiListPath, pageNumber } from '$lib/lists/list-address';
import { readPurchaseFilter } from '$lib/validation/purchase';
import type { PageLoad } from './$types';

/**
 * «Закупка» reads what its address names: one page of the list of products (`GET /api/v1/purchase`, with the state, the
 * supplier, the search and the page), which also carries the count of each state, the suppliers, the number of connected
 * accounts, the period the speed was counted over and the time of the last reading of stock; and the product `?row=<id>`
 * (`GET /api/v1/purchase/products/{id}`), whose details the panel beside the list draws — read from its own address, not
 * picked out of the page, because the panel shows every number of the product, which the list does not carry. A product the
 * wyo server does not know leaves the panel closed; any refusal of the list leaves its code for the page to word.
 */
export const load: PageLoad = async ({ url }) => {
    const filter = await readPurchaseFilter(url);
    const row = url.searchParams.get('row') ?? '';
    const [list, details] = await Promise.all([
        api.get<TPurchaseList>(apiListPath('/api/v1/purchase', { ...filter, page: pageNumber(url) })),
        row === '' ? null : api.get<TPurchaseDetails>(`/api/v1/purchase/products/${encodeURIComponent(row)}`)
    ]);
    return {
        filter,
        list: list.ok ? list.data : null,
        opened: details?.ok ? details.data : null,
        refusal: list.ok ? null : list.refusal.code
    };
};
