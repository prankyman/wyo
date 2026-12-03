import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { metaAnswer } from '$test/support/meta';
import { salesOverviewOf } from '$test/support/profit';
import { purchaseOverviewOf } from '$test/support/purchase-overview';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { get: vi.fn(), getMeta: vi.fn() }
}));

import { api, type TApiResult } from '$lib/api/api';
import type { TInstallation } from '$lib/overview/installation-cards';
import type { TExternalApiOverview } from '$lib/overview/external-api-card';
import type { TMarketplacesOverview } from '$lib/overview/marketplace-cards';
import { meta } from '$lib/stores/meta.svelte';
import Page from './+page.svelte';

const get = vi.mocked(api.get);
const getMeta = vi.mocked(api.getMeta);
const INSTALLATION: TInstallation = {
    version: '1.2.3',
    updates: { auto: true, requested: false },
    certificate: { mode: 'proxy', state: 'not_applicable' },
    backups: { state: 'none' }
};
const NO_ACCOUNTS: TMarketplacesOverview = {
    accounts: 0,
    attention: 0,
    newOrders: 0,
    assembling: 0,
    overdue: 0,
    unknownStates: 0,
    testOrders: 0
};

const EXTERNAL_API_EMPTY: TExternalApiOverview = { state: 'empty', attention: 0, handoversWaiting: 0 };

/** The wyo server's answers to the page's five calls: the installation, the marketplaces' counts, the external API's card, the sales of 30 days and the purchase card. */
function answers(
    installation: TApiResult<unknown> = { ok: true, data: INSTALLATION },
    marketplaces: TApiResult<unknown> = { ok: true, data: NO_ACCOUNTS },
    externalApi: TApiResult<unknown> = { ok: true, data: EXTERNAL_API_EMPTY },
    sales: TApiResult<unknown> = { ok: true, data: salesOverviewOf() },
    purchase: TApiResult<unknown> = { ok: true, data: purchaseOverviewOf() }
): void {
    get.mockImplementation(async (path: string) => {
        if (path === '/api/v1/installation') return installation as never;
        if (path === '/api/v1/overview/external-api') return externalApi as never;
        if (path === '/api/v1/overview/sales') return sales as never;
        if (path === '/api/v1/overview/purchase') return purchase as never;
        return marketplaces as never;
    });
}

// The cases below draw «Обзор» with the connection to a fulfilment centre switched on, as its browser specs start it; the case
// of the switch off, as in every release, says so.
beforeEach(() => {
    meta.reset();
    meta.fulfilmentCentre = true;
    getMeta.mockResolvedValue(metaAnswer(true));
});
afterEach(() => {
    get.mockReset();
    getMeta.mockReset();
});

describe('«Обзор»', () => {
    it('draws its heading with one «?», the strip of the four steps with «Сейчас», and what to do next', async () => {
        answers();

        render(Page);

        expect(screen.getByTestId('overview-heading')).toHaveTextContent('Обзор');
        expect(screen.getAllByTestId('overview-help-button')).toHaveLength(1);
        const strip = screen.getByTestId('overview-steps');
        expect(within(strip).getAllByRole('listitem')).toHaveLength(4);
        expect(screen.getByTestId('overview-steps-now')).toHaveTextContent('Сейчас: шаг 2 — ключи маркетплейсов.');
        expect(screen.getByTestId('overview-next')).toHaveTextContent('Следующий шаг — ввести ключи маркетплейсов');
        expect(await screen.findByTestId('overview-cards')).toBeInTheDocument();
    });

    it('asks for the installation, the marketplaces, the external API, the sales and the purchase once each, and draws a card for each part they tell', async () => {
        answers();

        render(Page);

        expect(screen.getByTestId('overview-loading')).toBeInTheDocument();
        expect(await screen.findByTestId('overview-card-version')).toHaveTextContent('Установлена версия 1.2.3.');
        expect(screen.getByTestId('overview-card-certificate')).toHaveTextContent('Сертификатом занимается веб-сервер');
        expect(screen.getByTestId('overview-card-backups')).toHaveTextContent('Копий ещё нет');
        expect(await screen.findByTestId('overview-card-accounts')).toHaveTextContent('Нет аккаунтов');
        expect(screen.getByTestId('overview-card-orders')).toBeInTheDocument();
        expect(screen.getByTestId('overview-card-reading')).toBeInTheDocument();
        expect(get).toHaveBeenCalledWith('/api/v1/installation');
        expect(get).toHaveBeenCalledWith('/api/v1/overview/marketplaces');
        expect(get).toHaveBeenCalledWith('/api/v1/overview/external-api');
        expect(get).toHaveBeenCalledWith('/api/v1/overview/sales');
        expect(get).toHaveBeenCalledWith('/api/v1/overview/purchase');
        expect(get).toHaveBeenCalledTimes(5);
        expect(await screen.findByTestId('overview-sales')).toHaveTextContent('Продажи за 30 дней');
        expect(screen.getByTestId('overview-sales-open')).toHaveAttribute('href', '/profit');
        expect(await screen.findByTestId('overview-purchase')).toHaveTextContent('Закупка');
        expect(await screen.findByTestId('overview-card-externalApi')).toHaveTextContent('Не заполнено');
        expect(screen.queryByTestId('overview-loading')).toBeNull();
    });

    it('moves the strip of steps on to the orders once an account is added', async () => {
        answers(undefined, { ok: true, data: { ...NO_ACCOUNTS, accounts: 1 } });

        render(Page);

        await waitFor(() =>
            expect(screen.getByTestId('overview-steps-now')).toHaveTextContent('Сейчас: шаг 3 — заказы.')
        );
        expect(screen.getByTestId('overview-next')).toHaveTextContent('следить за заказами в разделе «Заказы»');
    });

    it('draws three steps, no card of «Внешний API» and never asks for it while the connection is switched off', async () => {
        meta.reset();
        getMeta.mockResolvedValue(metaAnswer(false));
        answers(undefined, { ok: true, data: { ...NO_ACCOUNTS, accounts: 1 } });

        render(Page);

        expect(await screen.findByTestId('overview-card-accounts')).toBeInTheDocument();
        expect(within(screen.getByTestId('overview-steps')).getAllByRole('listitem')).toHaveLength(3);
        expect(screen.getByTestId('overview-steps-now')).toHaveTextContent('Сейчас: шаг 3 — заказы.');
        expect(screen.queryByTestId('overview-card-externalApi')).toBeNull();
        expect(get).not.toHaveBeenCalledWith('/api/v1/overview/external-api');
        expect(screen.getByTestId('overview-next')).not.toHaveTextContent(/фулфилмент|Внешний API/);
    });

    it('moves the strip of steps on to the external API once it is filled, and says what to do next', async () => {
        answers(
            undefined,
            { ok: true, data: { ...NO_ACCOUNTS, accounts: 1 } },
            { ok: true, data: { ...EXTERNAL_API_EMPTY, state: 'working' } }
        );

        render(Page);

        await waitFor(() =>
            expect(screen.getByTestId('overview-steps-now')).toHaveTextContent('Сейчас: шаг 4 — внешний API.')
        );
        expect(screen.getByTestId('overview-next')).toHaveTextContent('Внешний API заполнен');
    });

    it('keeps the other cards and words the refusal when the external API’s card cannot be read', async () => {
        answers(undefined, undefined, { ok: false, status: 500, refusal: { code: 'internal' } });

        render(Page);

        expect(await screen.findByTestId('overview-external-api-refusal')).toHaveTextContent('произошла ошибка');
        expect(screen.getByTestId('overview-card-version')).toBeInTheDocument();
        expect(screen.queryByTestId('overview-card-externalApi')).toBeNull();
    });

    it('keeps the other cards and words the refusal when the sales cannot be read', async () => {
        answers(undefined, undefined, undefined, { ok: false, status: 500, refusal: { code: 'internal' } });

        render(Page);

        expect(await screen.findByTestId('overview-sales-refusal')).toHaveTextContent('произошла ошибка');
        expect(screen.getByTestId('overview-card-version')).toBeInTheDocument();
        expect(screen.queryByTestId('overview-sales')).toBeNull();
    });

    it('draws the purchase card with its link to «Закупка» once an account is added, and asks it to add one before that', async () => {
        answers();
        const { unmount } = render(Page);
        expect(await screen.findByTestId('overview-purchase-none')).toHaveTextContent(
            'Пока не добавлен ни один аккаунт'
        );
        unmount();

        answers(undefined, { ok: true, data: { ...NO_ACCOUNTS, accounts: 1 } });
        render(Page);

        expect(await screen.findByTestId('overview-purchase-open')).toHaveAttribute('href', '/purchase?state=due');
        expect(screen.getByTestId('overview-purchase-facts-due')).toHaveTextContent('5');
    });

    it('keeps the other cards and words the refusal when the purchase card cannot be read', async () => {
        answers(undefined, undefined, undefined, undefined, { ok: false, status: 500, refusal: { code: 'internal' } });

        render(Page);

        expect(await screen.findByTestId('overview-purchase-refusal')).toHaveTextContent('произошла ошибка');
        expect(screen.getByTestId('overview-card-version')).toBeInTheDocument();
        expect(screen.queryByTestId('overview-purchase')).toBeNull();
    });

    it('draws no purchase card while the marketplaces’ counts cannot be read: without them it cannot tell whether an account exists', async () => {
        answers(undefined, { ok: false, status: 500, refusal: { code: 'internal' } });

        render(Page);

        expect(await screen.findByTestId('overview-marketplaces-refusal')).toBeInTheDocument();
        expect(screen.queryByTestId('overview-purchase')).toBeNull();
    });

    it('keeps the installation’s cards and words the refusal when the marketplaces cannot be read', async () => {
        answers(undefined, { ok: false, status: 500, refusal: { code: 'internal' } });

        render(Page);

        expect(await screen.findByTestId('overview-marketplaces-refusal')).toHaveTextContent('произошла ошибка');
        expect(screen.getByTestId('overview-card-version')).toBeInTheDocument();
        expect(screen.queryByTestId('overview-card-accounts')).toBeNull();
    });

    it('words a refusal and reads the installation again on «Повторить»', async () => {
        answers({ ok: false, status: 500, refusal: { code: 'internal' } });
        render(Page);

        expect(await screen.findByTestId('overview-refusal')).toHaveTextContent('В программе wyo произошла ошибка.');
        answers();
        await fireEvent.click(screen.getByTestId('overview-retry'));

        await waitFor(() => expect(screen.getByTestId('overview-cards')).toBeInTheDocument());
        expect(screen.queryByTestId('overview-refusal')).toBeNull();
    });
});
