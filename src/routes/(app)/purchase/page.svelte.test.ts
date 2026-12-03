import { screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderPageWith } from '$test/support/render-page';
import { resetPage, setPageUrl } from '$test/support/page-state.svelte';
import { purchaseDetailsOf, purchaseListOf, purchaseRowOf } from '$test/support/purchase';
import type { TPurchaseDetails, TPurchaseList } from '$lib/components/purchase/types';
import type { TPurchaseFilter } from '$lib/validation/purchase';

vi.mock('$app/state', async () => {
    const state = await import('$test/support/page-state.svelte');
    return { page: state.page, navigating: state.navigating };
});
vi.mock('$app/navigation', async () => (await import('$test/support/navigation')).navigationModule);
vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() }
}));

import Page from './+page.svelte';

/** The data the page's load hands it; each test changes only what it is about. */
function pageData(
    change: {
        filter?: Partial<TPurchaseFilter>;
        list?: Partial<TPurchaseList> | null;
        opened?: TPurchaseDetails | null;
        refusal?: string | null;
    } = {}
) {
    return {
        filter: { state: '', supplier: '', q: '', ...change.filter },
        list: change.list === null ? null : purchaseListOf(change.list),
        opened: change.opened ?? null,
        refusal: change.refusal ?? null
    };
}

beforeEach(() => setPageUrl('/purchase'));
afterEach(() => resetPage());

describe('«Закупка»', () => {
    it('draws its heading with one «?», the states with their counts, the list of products and the pages', () => {
        renderPageWith(
            Page,
            pageData({ list: { counts: { due: 3, soon: 2, enough: 5, noSales: 1, notBought: 4 }, total: 120 } })
        );

        expect(screen.getByTestId('purchase-heading')).toHaveTextContent('Закупка');
        expect(screen.getAllByTestId('purchase-help-button')).toHaveLength(1);
        expect(screen.getByTestId('purchase-state-tab-all')).toHaveTextContent('Все · 11');
        expect(screen.getByTestId('purchase-state-tab-due')).toHaveTextContent('Пора заказать · 3');
        expect(screen.getByTestId('purchase-state-tab-notBought')).toHaveTextContent('Не закупаю · 4');
        expect(screen.getByTestId('purchase-state-tab-all')).toHaveAttribute('aria-current', 'page');
        expect(
            within(screen.getByTestId('purchase-products-table')).getAllByTestId('purchase-products-row')
        ).toHaveLength(1);
        expect(screen.getByTestId('purchase-pagination')).toHaveTextContent('Показано 1–50 из 120');
    });

    it('marks the state of the address and links every state to its own address, keeping the search', () => {
        setPageUrl('/purchase?state=due&q=DRESS&page=2');
        renderPageWith(Page, pageData({ filter: { state: 'due', q: 'DRESS' } }));

        expect(screen.getByTestId('purchase-state-tab-due')).toHaveAttribute('aria-current', 'page');
        expect(screen.getByTestId('purchase-state-tab-all')).toHaveAttribute('href', '/purchase?q=DRESS');
        expect(screen.getByTestId('purchase-state-tab-soon')).toHaveAttribute('href', '/purchase?state=soon&q=DRESS');
    });

    it('says when the stock was last read', () => {
        renderPageWith(Page, pageData());

        expect(screen.getByTestId('purchase-read-at')).toHaveTextContent('Остатки прочитаны: 03 дек. 2026 г.');
    });

    it('says the stock was not read yet, with what will happen', () => {
        renderPageWith(Page, pageData({ list: { readAt: undefined } }));

        expect(screen.getByTestId('purchase-read-at')).toHaveTextContent('Остатки ещё не читались');
    });

    it('links each product to its details, keeping the state and the page', () => {
        setPageUrl('/purchase?state=due&page=2');
        renderPageWith(Page, pageData({ filter: { state: 'due' } }));

        expect(screen.getByTestId('purchase-products-link')).toHaveAttribute(
            'href',
            '/purchase?state=due&page=2&row=b%3A2040000000017'
        );
    });

    it('draws the filter folded, with the suppliers to choose from, and the filters in use as chips that remove them', () => {
        setPageUrl(
            '/purchase?supplier=%D0%A4%D0%B0%D0%B1%D1%80%D0%B8%D0%BA%D0%B0%20%D0%A1%D0%B5%D0%B2%D0%B5%D1%80&q=DRESS'
        );
        renderPageWith(Page, pageData({ filter: { supplier: 'Фабрика Север', q: 'DRESS' } }));

        expect((screen.getByTestId('purchase-filter') as HTMLDetailsElement).open).toBe(false);
        expect(screen.getByTestId('purchase-filter-supplier')).toHaveTextContent('Фабрика Север');
        expect(screen.getByTestId('purchase-filter-chip-q')).toHaveTextContent('Поиск: DRESS');
        expect(screen.getByTestId('purchase-filter-chip-supplier')).toHaveTextContent('Поставщик: Фабрика Север');
    });

    it('says what to do when no account is added, with the link to «Маркетплейсы», and draws no list', () => {
        renderPageWith(Page, pageData({ list: { accounts: 0, products: [], total: 0, readAt: undefined } }));

        expect(screen.getByTestId('purchase-empty-no-accounts')).toHaveTextContent(
            'сначала нужно подключить хотя бы один маркетплейс'
        );
        expect(screen.getByTestId('purchase-open-marketplaces')).toHaveAttribute('href', '/marketplaces');
        expect(screen.queryByTestId('purchase-state-tab-due')).toBeNull();
        expect(screen.queryByTestId('purchase-products-table')).toBeNull();
    });

    it('says the orders and the stock are not read yet when an account exists and there is no product', () => {
        renderPageWith(Page, pageData({ list: { products: [], total: 0, readAt: undefined } }));

        expect(screen.getByTestId('purchase-empty-no-orders')).toHaveTextContent(
            'скорость продаж по заказам за последние 30 дней'
        );
    });

    it('says what was searched when nothing is found', () => {
        setPageUrl('/purchase?q=ZZZ');
        renderPageWith(Page, pageData({ filter: { q: 'ZZZ' }, list: { products: [], total: 0 } }));

        expect(screen.getByTestId('purchase-empty-filtered')).toHaveTextContent('«Поиск: ZZZ»');
    });

    it('says nothing is to be ordered on a tab of «Пора заказать» that holds no product', () => {
        setPageUrl('/purchase?state=due');
        renderPageWith(Page, pageData({ filter: { state: 'due' }, list: { products: [], total: 0 } }));

        expect(screen.getByTestId('purchase-empty-nothing-to-buy')).toHaveTextContent(
            'заказывать у поставщика ничего не нужно'
        );
    });

    it('names the state on another tab that holds no product', () => {
        setPageUrl('/purchase?state=noSales');
        renderPageWith(Page, pageData({ filter: { state: 'noSales' }, list: { products: [], total: 0 } }));

        expect(screen.getByTestId('purchase-empty-state')).toHaveTextContent('В состоянии «Нет продаж» товаров нет');
    });

    it('adds a note that nothing is to be ordered now when no product is due or soon, while the list stands', () => {
        renderPageWith(
            Page,
            pageData({
                list: {
                    products: [purchaseRowOf({ state: 'enough', urgent: false, buy: 0 })],
                    counts: { due: 0, soon: 0, enough: 1, noSales: 0, notBought: 0 }
                }
            })
        );

        expect(screen.getByTestId('purchase-nothing-to-buy')).toHaveTextContent('ничего не нужно');
        expect(screen.getByTestId('purchase-products-table')).toBeInTheDocument();
    });

    it('draws no such note while something is due', () => {
        renderPageWith(Page, pageData());

        expect(screen.queryByTestId('purchase-nothing-to-buy')).toBeNull();
    });

    it('offers the file of the list and the file of the purchase values under the list', () => {
        renderPageWith(Page, pageData());

        expect(screen.getByTestId('purchase-list-download-xlsx')).toBeInTheDocument();
        expect(screen.getByTestId('purchase-list-mark-all')).toBeInTheDocument();
        expect(screen.getByTestId('purchase-file')).toBeInTheDocument();
    });

    it('words the wyo server’s refusal and offers to try again', () => {
        renderPageWith(Page, pageData({ list: null, refusal: 'internal' }));

        expect(screen.getByTestId('purchase-refusal')).toHaveAttribute('role', 'alert');
        expect(screen.getByTestId('purchase-retry')).toBeInTheDocument();
        expect(screen.queryByTestId('purchase-products-table')).toBeNull();
    });

    it('opens the product the address names beside the list, with the numbers and the forms of its details', () => {
        setPageUrl('/purchase?row=b%3A2040000000017');
        renderPageWith(Page, pageData({ opened: purchaseDetailsOf() }));

        expect(screen.getByTestId('purchase-panel-panel')).toHaveTextContent('Закупка: Платье красное');
        const panel = within(screen.getByTestId('purchase-panel-content'));
        expect(panel.getByTestId('purchase-details-facts-buy')).toHaveTextContent('144');
        expect(panel.getByTestId('purchase-settings')).toBeInTheDocument();
    });

    it('draws no panel when no product is named', () => {
        renderPageWith(Page, pageData());

        expect(screen.queryByTestId('purchase-panel-panel')).toBeNull();
    });
});
