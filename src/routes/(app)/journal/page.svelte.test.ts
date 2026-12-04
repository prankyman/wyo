import { screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { accountOf, journalEntryOf, MARKETPLACE, MARKETPLACE_NAME } from '$test/support/marketplaces';
import { renderPageWith } from '$test/support/render-page';
import { resetPage, setPageUrl } from '$test/support/page-state.svelte';
import type { TJournalEntry } from '$lib/components/journal/types';
import type { TJournalFilter } from '$lib/validation/list-filters';

vi.mock('$app/state', async () => {
    const state = await import('$test/support/page-state.svelte');
    return { page: state.page, navigating: state.navigating };
});
vi.mock('$app/navigation', async () => (await import('$test/support/navigation')).navigationModule);

import { meta } from '$lib/stores/meta.svelte';
import Page from './+page.svelte';

const NO_FILTER: TJournalFilter = { account: '', outcome: '', target: '', from: '', to: '' };
const FAILED = journalEntryOf({
    id: 502,
    outcome: 'server_error',
    status: 503,
    errorCode: 'service_unavailable',
    errorText: 'The service is temporarily unavailable'
});

function pageData(
    change: { filter?: Partial<TJournalFilter>; entries?: TJournalEntry[]; opened?: TJournalEntry | null } = {}
) {
    const entries = change.entries ?? [journalEntryOf(), FAILED];
    return {
        filter: { ...NO_FILTER, ...change.filter },
        list: { entries, total: entries.length, page: 1, pageSize: 50 },
        refusal: null,
        accounts: [accountOf()],
        marketplaces: [MARKETPLACE],
        opened: change.opened ?? null
    };
}

// The connection to a fulfilment centre is switched on, as its browser specs start it; the case of the switch off, as in every
// release, says so.
beforeEach(() => {
    setPageUrl('/journal');
    meta.fulfilmentCentre = true;
});
afterEach(() => {
    resetPage();
    meta.reset();
});

describe('«Журнал запросов»', () => {
    it('draws its heading with one «?» saying it holds no key, and a row for each request, newest first as read', () => {
        renderPageWith(Page, pageData());

        expect(screen.getByTestId('journal-heading')).toHaveTextContent('Журнал запросов');
        expect(screen.getByTestId('journal-help-button').getAttribute('aria-label')).toBe('Журнал запросов');
        const rows = within(screen.getByTestId('journal-list-table')).getAllByTestId('journal-list-row');
        expect(rows.map((row) => row.getAttribute('data-entry-id'))).toEqual(['501', '502']);
        expect(within(rows[0]).getByTestId('journal-list-link')).toHaveAttribute('href', '/journal?entry=501');
        expect(rows[0]).toHaveTextContent('GET /api/v3/orders/new');
        expect(rows[0]).toHaveTextContent('Новые заказы');
        expect(rows[0]).toHaveTextContent('312 мс');
        expect(within(rows[0]).getByTestId('journal-list-mark')).toHaveTextContent(MARKETPLACE_NAME);
        expect(within(rows[1]).getByTestId('journal-list-outcome')).toHaveTextContent('Ошибка сервера');
        expect(rows[1]).toHaveTextContent('service_unavailable');
    });

    it('names a request for a file by its link as a file, never by the placeholder the wyo server writes for its address', () => {
        renderPageWith(Page, pageData({ entries: [journalEntryOf({ path: '{label file}' })] }));

        const row = within(screen.getByTestId('journal-list-table')).getByTestId('journal-list-row');
        expect(row).toHaveTextContent('GET файл по ссылке маркетплейса');
        expect(row).not.toHaveTextContent('{label file}');
    });

    it('says the journal is empty and why, when nothing was asked yet', () => {
        renderPageWith(Page, pageData({ entries: [] }));

        expect(screen.getByTestId('journal-empty')).toHaveTextContent(
            'ещё не отправила маркетплейсу ни одного запроса'
        );
    });

    it('shows the filters in use as chips and says what was filtered when nothing is found', () => {
        setPageUrl('/journal?outcome=key_refused&from=2026-11-01');
        renderPageWith(Page, pageData({ filter: { outcome: 'key_refused', from: '2026-11-01' }, entries: [] }));

        expect(screen.getByTestId('journal-filter-chip-outcome')).toHaveAttribute('href', '/journal?from=2026-11-01');
        expect(screen.getByTestId('journal-filter-outcome')).toHaveValue('key_refused');
        expect(screen.getByTestId('journal-empty-filtered')).toHaveTextContent(
            'По фильтру ничего не найдено: «Итог: Ключ не принят», «С 01 нояб. 2026 г.».'
        );
    });

    it('names a request to the fulfilment centre so instead of a marketplace, and keeps the marketplace’s mark for the others', () => {
        renderPageWith(
            Page,
            pageData({
                entries: [
                    journalEntryOf(),
                    journalEntryOf({
                        id: 503,
                        marketplace: 'fulfilment',
                        accountId: undefined,
                        accountName: undefined,
                        path: '/api/v1/orders'
                    })
                ]
            })
        );

        const rows = within(screen.getByTestId('journal-list-table')).getAllByTestId('journal-list-row');
        expect(within(rows[0]).queryByTestId('journal-list-target')).toBeNull();
        expect(within(rows[1]).getByTestId('journal-list-target')).toHaveTextContent('Фулфилмент-центр');
        expect(within(rows[1]).queryByTestId('journal-list-mark')).toBeNull();
    });

    it('filters by where a request went: each marketplace and the fulfilment centre, with a chip kept in the address', () => {
        setPageUrl('/journal?target=fulfilment');
        renderPageWith(Page, pageData({ filter: { target: 'fulfilment' }, entries: [] }));

        const options = within(screen.getByTestId('journal-filter-target')).getAllByRole('option');
        expect(options.map((option) => option.textContent)).toEqual(['Все', MARKETPLACE_NAME, 'Фулфилмент-центр']);
        expect(screen.getByTestId('journal-filter-target')).toHaveValue('fulfilment');
        expect(screen.getByTestId('journal-filter-chip-target')).toHaveTextContent('Куда: Фулфилмент-центр');
        expect(screen.getByTestId('journal-filter-chip-target')).toHaveAttribute('href', '/journal');
    });

    it('offers only the marketplaces in «Куда» while the connection is switched off', () => {
        meta.fulfilmentCentre = false;
        renderPageWith(Page, pageData());

        const options = within(screen.getByTestId('journal-filter-target')).getAllByRole('option');
        expect(options.map((option) => option.textContent)).toEqual(['Все', MARKETPLACE_NAME]);
    });

    it('opens the whole row the address names beside the list, its error text with it', () => {
        setPageUrl('/journal?entry=502');
        renderPageWith(Page, pageData({ opened: FAILED }));

        expect(screen.getByTestId('journal-details-panel')).toHaveTextContent('Запрос GET /api/v3/orders/new');
        expect(screen.getByTestId('journal-entry-facts-errorText')).toHaveTextContent(
            'The service is temporarily unavailable'
        );
        expect(screen.getByTestId('journal-entry-facts-errorCode').previousElementSibling).toHaveTextContent(
            /^\s*Ошибка\s*$/
        );
        expect(screen.getByTestId('journal-entry-facts-errorText').previousElementSibling).toHaveTextContent(
            /^\s*Текст ошибки\s*$/
        );
        expect(screen.getByTestId('journal-entry-facts-status')).toHaveTextContent('503');
    });

    it('keeps a note wyo wrote on a request that succeeded out of «Ошибка», and opens it as «Заметка» with its text', () => {
        const NOTE = journalEntryOf({
            id: 503,
            method: 'POST',
            path: '/api/v1/accounts/{id}/money/file',
            job: 'money.file',
            errorCode: 'money_file_loaded',
            errorText: 'загружен отчёт № 001 от 03.12.2026'
        });
        setPageUrl('/journal?entry=503');
        renderPageWith(Page, pageData({ entries: [NOTE, FAILED], opened: NOTE }));

        const rows = within(screen.getByTestId('journal-list-table')).getAllByTestId('journal-list-row');
        expect(rows[0]).not.toHaveTextContent('money_file_loaded');
        expect(rows[1]).toHaveTextContent('service_unavailable');
        const code = screen.getByTestId('journal-entry-facts-errorCode');
        expect(code).toHaveTextContent('money_file_loaded');
        expect(code.previousElementSibling).toHaveTextContent(/^\s*Заметка\s*$/);
        const text = screen.getByTestId('journal-entry-facts-errorText');
        expect(text).toHaveTextContent('загружен отчёт № 001 от 03.12.2026');
        expect(text.previousElementSibling).toHaveTextContent(/^\s*Текст заметки\s*$/);
    });
});
