import { api } from '$lib/api/api';
import type { TAccountList, TMarketplaceList } from '$lib/components/marketplaces/types';
import type {
    TAdvertisingCampaignList,
    TMoneyDocumentList,
    TProfitAnswer,
    TProfitProductList,
    TSaleList
} from '$lib/components/profit/types';
import { apiListPath, pageNumber } from '$lib/lists/list-address';
import { PROFIT_FILTER_ID, profitFilterSchema, readListFilter } from '$lib/validation/list-filters';
import type { PageLoad } from './$types';

/** The tabs of «Прибыль»; the first is the one a page without `?tab=` opens. */
export const PROFIT_TABS = ['marketplaces', 'products', 'sales'] as const;
export type TProfitTab = (typeof PROFIT_TABS)[number];

/**
 * «Прибыль» reads what its address names: the numbers of the period (`GET /api/v1/profit`, `?from=&to=`; none is the wyo server's
 * own period, 30 days back to today), the accounts and the adapters (for the empty state and the marks), and then ONE list.
 * The tab «По маркетплейсам» (`?tab=` left out) needs no list, but reads the money documents of the same period
 * (`GET /api/v1/money/documents`, the section «Отчёты маркетплейса») and the advertising campaigns (`GET /api/v1/advertising/campaigns`,
 * the section «Рекламные кампании», Plan 12); a product opened on «По товарам» reads the campaigns that spent on it. «По товарам» (`?tab=products`) reads the page of matched products
 * with the search, the list (`filter`: sold in the period, the whole catalogue, or the ones sold without a cost price) and
 * the page (`GET /api/v1/profit/products`). «Продажи и возвраты» (`?tab=sales`) reads the page of records with the search and the
 * kind (`GET /api/v1/sales`). The row `?row=` is opened from the page read: a product by its id, a record by its number. Any
 * refusal leaves its code for the page to word.
 */
export const load: PageLoad = async ({ url }) => {
    const filter = await readListFilter(url, profitFilterSchema, PROFIT_FILTER_ID);
    const asked = url.searchParams.get('tab');
    const tab: TProfitTab = PROFIT_TABS.find((known) => known === asked) ?? 'marketplaces';
    const row = url.searchParams.get('row') ?? '';
    const period = { from: filter.from, to: filter.to };
    const search = { q: filter.q, page: pageNumber(url) };
    const campaignsOf =
        tab === 'marketplaces' ? period : tab === 'products' && row !== '' ? { ...period, product: row } : null;
    const [profit, accounts, marketplaces, products, sales, documents, campaigns] = await Promise.all([
        api.get<TProfitAnswer>(apiListPath('/api/v1/profit', period)),
        api.get<TAccountList>('/api/v1/accounts'),
        api.get<TMarketplaceList>('/api/v1/marketplaces'),
        tab === 'products'
            ? api.get<TProfitProductList>(
                  apiListPath('/api/v1/profit/products', { ...period, filter: filter.filter, ...search })
              )
            : null,
        tab === 'sales'
            ? api.get<TSaleList>(apiListPath('/api/v1/sales', { ...period, kind: filter.kind, ...search }))
            : null,
        tab === 'marketplaces' ? api.get<TMoneyDocumentList>(apiListPath('/api/v1/money/documents', period)) : null,
        campaignsOf
            ? api.get<TAdvertisingCampaignList>(apiListPath('/api/v1/advertising/campaigns', campaignsOf))
            : null
    ]);
    const refused = [profit, products, sales, documents].find((answer) => answer && !answer.ok);
    const opened =
        row === ''
            ? null
            : products?.ok
              ? (products.data.products.find((item) => item.product.id === row) ?? null)
              : sales?.ok
                ? (sales.data.sales.find((sale) => String(sale.id) === row) ?? null)
                : null;
    return {
        tab,
        filter,
        profit: profit.ok ? profit.data : null,
        documents: documents?.ok ? documents.data : null,
        campaigns: campaigns?.ok ? campaigns.data : null,
        accounts: accounts.ok ? accounts.data.accounts : [],
        marketplaces: marketplaces.ok ? marketplaces.data.marketplaces : [],
        products: products?.ok ? products.data : null,
        sales: sales?.ok ? sales.data : null,
        opened,
        refusal: refused && !refused.ok ? refused.refusal.code : null
    };
};
