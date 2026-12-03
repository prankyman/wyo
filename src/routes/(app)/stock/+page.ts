import { api } from '$lib/api/api';
import type { TAccountList, TMarketplaceList } from '$lib/components/marketplaces/types';
import type { TRefreshState } from '$lib/components/orders/types';
import type {
    TRealWarehouseList,
    TStockPlaceList,
    TStockPlaceProducts,
    TStockProductList
} from '$lib/components/stock/types';
import { apiListPath, pageNumber } from '$lib/lists/list-address';
import { readListFilter, STOCK_FILTER_ID, stockFilterSchema } from '$lib/validation/list-filters';
import type { PageLoad } from './$types';

/**
 * «Остатки» reads what its address names: the places and the state of «Обновить» (`GET /api/v1/stock/places`), the accounts and
 * the adapters (for the empty state and the marks), and then ONE of the two views. «По складам» (`?view=` left out) reads the
 * products of the place `?place=<id>` with the search and the page (`GET /api/v1/stock/places/{place}/products`) and opens the
 * row `?row=<product number>` from that page; without a place it shows only the list of places. «По товарам» (`?view=products`)
 * reads the page of products matched across places (`GET /api/v1/stock/products`). A place the wyo server does not know is
 * `placeMissing`; any other refusal leaves its code for the page to word. The list of places (`?place=` left out) also reads the real
 * warehouses the owner joined (`GET /api/v1/stock/real-warehouses`), which the section under it draws; a refusal there is not the
 * page's: the section is simply left out.
 */
export const load: PageLoad = async ({ url }) => {
    const filter = await readListFilter(url, stockFilterSchema, STOCK_FILTER_ID);
    const view = url.searchParams.get('view') === 'products' ? 'products' : 'places';
    const placeId = view === 'places' ? (url.searchParams.get('place') ?? '') : '';
    const row = url.searchParams.get('row') ?? '';
    const query = { q: filter.q, page: pageNumber(url) };
    const [places, accounts, marketplaces, products, placeProducts, realWarehouses] = await Promise.all([
        api.get<TStockPlaceList>('/api/v1/stock/places'),
        api.get<TAccountList>('/api/v1/accounts'),
        api.get<TMarketplaceList>('/api/v1/marketplaces'),
        view === 'products' ? api.get<TStockProductList>(apiListPath('/api/v1/stock/products', query)) : null,
        placeId !== ''
            ? api.get<TStockPlaceProducts>(
                  apiListPath(`/api/v1/stock/places/${encodeURIComponent(placeId)}/products`, query)
              )
            : null,
        view === 'places' && placeId === '' ? api.get<TRealWarehouseList>('/api/v1/stock/real-warehouses') : null
    ]);
    const placeMissing = placeProducts !== null && !placeProducts.ok && placeProducts.refusal.code === 'not_found';
    const refused = [places, products, placeMissing ? null : placeProducts].find((answer) => answer && !answer.ok);
    const rows = placeProducts?.ok ? placeProducts.data.rows : [];
    const refresh: TRefreshState = places.ok ? places.data.refresh : {};
    return {
        view,
        filter,
        placeId,
        places: places.ok ? places.data.places : [],
        refresh,
        accounts: accounts.ok ? accounts.data.accounts : [],
        marketplaces: marketplaces.ok ? marketplaces.data.marketplaces : [],
        realWarehouses: realWarehouses?.ok ? realWarehouses.data.warehouses : [],
        placeProducts: placeProducts?.ok ? placeProducts.data : null,
        placeMissing,
        products: products?.ok ? products.data : null,
        opened: row === '' ? null : (rows.find((entry) => entry.product.number === row) ?? null),
        refusal: refused && !refused.ok ? refused.refusal.code : null
    };
};
