import { screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
    accountOf,
    FOURTH_MARKETPLACE_CODE,
    FOURTH_MARKETPLACE_NAME,
    MARKETPLACE,
    SECOND_MARKETPLACE,
    SECOND_MARKETPLACE_CODE
} from '$test/support/marketplaces';
import { renderPageWith } from '$test/support/render-page';
import { resetPage, setPageUrl } from '$test/support/page-state.svelte';
import { matchedOf, numbersOf, placeOf, placeProductsOf, stockProductOf, stockRowOf } from '$test/support/stock';
import type {
    TRealWarehouse,
    TStockPlace,
    TStockPlaceProducts,
    TStockPlaceRow,
    TStockProductList
} from '$lib/components/stock/types';
import type { TStockFilter } from '$lib/validation/list-filters';

vi.mock('$app/state', async () => {
    const state = await import('$test/support/page-state.svelte');
    return { page: state.page, navigating: state.navigating };
});
vi.mock('$app/navigation', async () => (await import('$test/support/navigation')).navigationModule);

import Page from './+page.svelte';

const PLACES = [
    placeOf({ id: 'own-1', own: true, warehouseName: 'Коледино' }),
    placeOf({ id: 'seller-1', warehouseName: 'Склад на Ленина' })
];

/** The data the page's load hands it; each test changes only what it is about. */
function pageData(
    change: {
        view?: 'places' | 'products';
        filter?: Partial<TStockFilter>;
        places?: TStockPlace[];
        realWarehouses?: TRealWarehouse[];
        accounts?: ReturnType<typeof accountOf>[];
        placeId?: string;
        placeProducts?: TStockPlaceProducts | null;
        placeMissing?: boolean;
        products?: TStockProductList | null;
        opened?: TStockPlaceRow | null;
        refusal?: string | null;
    } = {}
) {
    return {
        view: change.view ?? 'places',
        filter: { q: '', ...change.filter },
        placeId: change.placeId ?? '',
        places: change.places ?? PLACES,
        refresh: {},
        accounts: change.accounts ?? [accountOf()],
        marketplaces: [MARKETPLACE, SECOND_MARKETPLACE],
        realWarehouses: change.realWarehouses ?? [],
        placeProducts: change.placeProducts ?? null,
        placeMissing: change.placeMissing ?? false,
        products: change.products ?? null,
        opened: change.opened ?? null,
        refusal: change.refusal ?? null
    };
}

beforeEach(() => setPageUrl('/stock'));
afterEach(() => resetPage());

describe('«Остатки»', () => {
    it('draws its heading with one «?» and «Обновить» of the stock, the two views with «По складам» open, and the places in two groups', () => {
        renderPageWith(Page, pageData());

        expect(screen.getByTestId('stock-heading')).toHaveTextContent('Остатки');
        expect(screen.getAllByTestId('stock-help-button')).toHaveLength(1);
        expect(screen.getByTestId('stock-refresh')).toHaveTextContent('Обновить');
        expect(screen.getByTestId('stock-view-tab-places')).toHaveAttribute('aria-current', 'page');
        expect(screen.getByTestId('stock-view-tab-products')).toHaveAttribute('href', '/stock?view=products');
        expect(screen.getByTestId('stock-view-tab-places')).toHaveAttribute('href', '/stock');
        expect(within(screen.getByTestId('stock-places-own')).getAllByTestId('stock-places-card')).toHaveLength(1);
        expect(within(screen.getByTestId('stock-places-seller')).getAllByTestId('stock-places-card')).toHaveLength(1);
        expect(within(screen.getByTestId('stock-places-seller')).getByTestId('stock-places-card-link')).toHaveAttribute(
            'href',
            '/stock?place=seller-1'
        );
        expect(screen.queryByTestId('stock-filter')).toBeNull();
        expect(screen.queryByTestId('stock-pagination')).toBeNull();
    });

    describe('«Один склад у нескольких маркетплейсов»', () => {
        const AT_TWO = [
            placeOf({ id: 'seller-1', warehouseName: 'Склад на Ленина' }),
            placeOf({
                id: 'seller-2',
                accountId: 8,
                marketplace: SECOND_MARKETPLACE_CODE,
                warehouse: '9',
                warehouseName: 'Основной'
            })
        ];
        const JOINED: TRealWarehouse = {
            id: 3,
            name: 'Склад на Ленина',
            places: [
                { accountId: 7, warehouse: '501' },
                { accountId: 8, warehouse: '9' }
            ]
        };

        it('is left out while the seller’s warehouses are at one marketplace only and nothing is joined', () => {
            renderPageWith(Page, pageData());

            expect(screen.queryByTestId('stock-real')).toBeNull();
        });

        it('stands under the list of places when the seller’s warehouses are at two marketplaces, with the section’s name and nothing joined yet', () => {
            renderPageWith(Page, pageData({ places: AT_TWO }));

            expect(screen.getByTestId('stock-real-heading')).toHaveTextContent('Один склад у нескольких маркетплейсов');
            expect(screen.getByTestId('stock-real')).toContainElement(screen.getByTestId('stock-real-join-open'));
        });

        it('stays while a real warehouse exists, even when the accounts no longer list two marketplaces', () => {
            renderPageWith(Page, pageData({ realWarehouses: [JOINED] }));

            expect(screen.getByTestId('stock-real')).toBeInTheDocument();
        });

        it('is not drawn on a place’s own page', () => {
            setPageUrl('/stock?place=seller-1');
            renderPageWith(Page, pageData({ places: AT_TWO, placeId: 'seller-1', realWarehouses: [JOINED] }));

            expect(screen.queryByTestId('stock-real')).toBeNull();
        });
    });

    it('says what to do when no account is added, with the link to «Маркетплейсы», and draws neither the views nor the list', () => {
        renderPageWith(Page, pageData({ accounts: [], places: [] }));

        expect(screen.getByTestId('stock-empty-no-accounts')).toHaveTextContent('не добавлен ни один аккаунт');
        expect(screen.getByTestId('stock-open-marketplaces')).toHaveAttribute('href', '/marketplaces');
        expect(screen.queryByTestId('stock-view-tab-places')).toBeNull();
        expect(screen.getByTestId('stock-refresh')).toBeDisabled();
    });

    it('says why there is no place yet, and what to do, when an account exists but no place was read', () => {
        renderPageWith(Page, pageData({ places: [] }));

        expect(screen.getByTestId('stock-empty-no-places')).toHaveTextContent('Складов пока нет');
        expect(screen.getByTestId('stock-view-tab-products')).toBeInTheDocument();
    });

    it('words the wyo server’s refusal and offers to try again', () => {
        renderPageWith(Page, pageData({ refusal: 'internal', places: [] }));

        expect(screen.getByTestId('stock-refusal')).toHaveAttribute('role', 'alert');
        expect(screen.getByTestId('stock-retry')).toBeInTheDocument();
        expect(screen.queryByTestId('stock-places')).toBeNull();
    });

    describe('a place', () => {
        const rows = [
            stockRowOf({ numbers: numbersOf({ available: 5 }) }),
            stockRowOf({ product: stockProductOf({ number: '12', article: 'HAT' }) })
        ];

        it('shows the place’s card as its heading with a link back to the list, the search folded, its products linked to their details, and the pages', () => {
            setPageUrl('/stock?place=seller-1');
            renderPageWith(
                Page,
                pageData({
                    placeId: 'seller-1',
                    placeProducts: placeProductsOf({ place: PLACES[1], rows, total: 120 })
                })
            );

            expect(screen.getByTestId('stock-back')).toHaveAttribute('href', '/stock');
            expect(screen.getByTestId('stock-place-card-name')).toHaveTextContent('Склад на Ленина');
            expect(screen.queryByTestId('stock-place-card-link')).toBeNull();
            expect(screen.queryByTestId('stock-view-tab-places')).toBeNull();
            expect((screen.getByTestId('stock-filter') as HTMLDetailsElement).open).toBe(false);
            const table = screen.getByTestId('stock-table-table');
            expect(within(table).getAllByTestId('stock-table-row')).toHaveLength(2);
            expect(within(table).getAllByTestId('stock-table-link')[1]).toHaveAttribute(
                'href',
                '/stock?place=seller-1&row=12'
            );
            expect(screen.getByTestId('stock-pagination')).toHaveTextContent('Показано 1–50 из 120');
        });

        it('says only that the place was not read yet, with what to do, and draws no search and no table', () => {
            renderPageWith(
                Page,
                pageData({
                    placeId: 'seller-1',
                    placeProducts: placeProductsOf({
                        place: placeOf({ readAt: undefined, products: 0, available: undefined }),
                        rows: []
                    })
                })
            );

            expect(screen.getByTestId('stock-place-card-facts-readAt')).toHaveTextContent('Ещё не прочитано');
            expect(screen.queryByTestId('stock-filter')).toBeNull();
            expect(screen.queryByTestId('stock-table')).toBeNull();
        });

        it('says that the marketplace refused the place’s stock, and draws no search and no table of numbers', () => {
            renderPageWith(
                Page,
                pageData({
                    placeId: 'seller-1',
                    placeProducts: placeProductsOf({
                        place: placeOf({
                            marketplace: FOURTH_MARKETPLACE_CODE,
                            notGiven: true,
                            products: 0,
                            available: undefined
                        }),
                        rows: []
                    })
                })
            );

            expect(screen.getByTestId('stock-place-card-facts-available')).toHaveTextContent(
                `${FOURTH_MARKETPLACE_NAME} не отдаёт остатки этого магазина`
            );
            expect(screen.queryByTestId('stock-filter')).toBeNull();
            expect(screen.queryByTestId('stock-table')).toBeNull();
            expect(screen.queryByText(/ни одного товара/)).toBeNull();
        });

        it('says the place does not exist when the wyo server does not know it, with the way back', () => {
            renderPageWith(Page, pageData({ placeId: 'gone', placeMissing: true }));

            expect(screen.getByTestId('stock-place-missing')).toHaveTextContent('Такого склада нет');
            expect(screen.getByTestId('stock-back')).toBeInTheDocument();
            expect(screen.queryByTestId('stock-table')).toBeNull();
        });

        it('says what was searched when the search finds nothing, and draws the search as a chip that removes it', () => {
            setPageUrl('/stock?place=seller-1&q=ZZZ');
            renderPageWith(
                Page,
                pageData({
                    filter: { q: 'ZZZ' },
                    placeId: 'seller-1',
                    placeProducts: placeProductsOf({ place: PLACES[1], rows: [] })
                })
            );

            expect(screen.getByTestId('stock-empty-filtered')).toHaveTextContent('«Поиск: ZZZ»');
            expect(screen.getByTestId('stock-filter-chip-q')).toHaveAttribute('href', '/stock?place=seller-1');
            expect(screen.queryByTestId('stock-pagination')).toBeNull();
        });

        it('opens the row the address names beside the list, with the product and every number the marketplace gave', () => {
            setPageUrl('/stock?place=seller-1&row=11');
            renderPageWith(
                Page,
                pageData({
                    placeId: 'seller-1',
                    placeProducts: placeProductsOf({ place: PLACES[1], rows }),
                    opened: stockRowOf({
                        numbers: numbersOf({ available: 5, other: [{ word: 'Брак', count: 2 }] })
                    })
                })
            );

            expect(screen.getByTestId('stock-details-panel')).toHaveTextContent('Остатки: Платье красное');
            const panel = within(screen.getByTestId('stock-details-content'));
            expect(panel.getByTestId('stock-details-product-first')).toHaveTextContent('Платье красное');
            expect(panel.queryByTestId('stock-details-product-state-11')).toBeNull();
            expect(panel.getByTestId('stock-details-numbers-available')).toHaveTextContent('5');
            expect(panel.getByTestId('stock-details-numbers-other-0')).toHaveTextContent('2');
            expect(panel.queryByTestId('stock-details-numbers-none')).toBeNull();
        });
    });

    it('marks a blocked card in the row’s details, as in the table', () => {
        setPageUrl('/stock?place=seller-1&row=11');
        renderPageWith(
            Page,
            pageData({
                placeId: 'seller-1',
                placeProducts: placeProductsOf({ place: PLACES[1], rows: [stockRowOf()] }),
                opened: stockRowOf({
                    product: stockProductOf({ marketplace: FOURTH_MARKETPLACE_CODE, state: 'BLOCKED' })
                })
            })
        );

        expect(screen.getByTestId('stock-details-product-state-11')).toHaveTextContent('Карточка заблокирована');
    });

    describe('«По товарам»', () => {
        const products: TStockProductList = { products: [matchedOf()], total: 70, page: 1, pageSize: 50 };

        it('draws the matched products with the search folded and the pages, «По товарам» marked open, and no list of places', () => {
            setPageUrl('/stock?view=products');
            renderPageWith(Page, pageData({ view: 'products', products }));

            expect(screen.getByTestId('stock-view-tab-products')).toHaveAttribute('aria-current', 'page');
            expect(screen.getByTestId('stock-view-tab-places')).toHaveAttribute('href', '/stock');
            expect((screen.getByTestId('stock-filter') as HTMLDetailsElement).open).toBe(false);
            expect(
                within(screen.getByTestId('stock-products-table')).getAllByTestId('stock-products-row')
            ).toHaveLength(1);
            expect(screen.getByTestId('stock-pagination')).toHaveTextContent('Показано 1–50 из 70');
            expect(screen.queryByTestId('stock-places')).toBeNull();
        });

        it('keeps the search when it changes the view, and drops it from nothing else', () => {
            setPageUrl('/stock?view=products&q=DRESS&page=2');
            renderPageWith(Page, pageData({ view: 'products', filter: { q: 'DRESS' }, products }));

            expect(screen.getByTestId('stock-view-tab-places')).toHaveAttribute('href', '/stock?q=DRESS');
            expect(screen.getByTestId('stock-filter-chip-q')).toHaveTextContent('Поиск: DRESS');
        });

        it('says what was searched when nothing is found, and says there is no product at all when the list is empty', () => {
            setPageUrl('/stock?view=products&q=ZZZ');
            const { unmount } = renderPageWith(
                Page,
                pageData({ view: 'products', filter: { q: 'ZZZ' }, products: { ...products, products: [], total: 0 } })
            );
            expect(screen.getByTestId('stock-empty-filtered')).toHaveTextContent('«Поиск: ZZZ»');
            unmount();

            setPageUrl('/stock?view=products');
            renderPageWith(Page, pageData({ view: 'products', products: { ...products, products: [], total: 0 } }));
            expect(screen.getByTestId('stock-products-empty')).toHaveTextContent('Товаров пока нет');
        });
    });
});
