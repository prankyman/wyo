import { expect, test, type BrowserContext } from '@playwright/test';
import type { IWyoServer } from '../support/wyo-server.js';

/**
 * Marketplace accounts and readings made through the wyo server's own API, for the specs that need an account or orders but are
 * not about adding one: the form «Добавить аккаунт» is walked once, by `e2e/specs/marketplaces.spec.ts`. The calls are made by the
 * context's own request object, which carries the signed-in owner's session (`signInThroughApi`). The key goes only to the wyo
 * server, never anywhere else.
 */

export interface IAddedAccount {
    id: number;
    name: string;
    keyLast4: string;
}

/**
 * Adds an account of `marketplace` with its key's fields as the marketplace names them (`POST /api/v1/accounts`); throws with the wyo
 * server's answer when it refuses. The one function every marketplace's account is added by.
 */
export async function addMarketplaceAccountThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    marketplace: string,
    name: string,
    key: Record<string, string>
): Promise<IAddedAccount> {
    const response = await context.request.post(`${server.origin}/api/v1/accounts`, {
        data: { marketplace, name, key }
    });
    if (response.status() !== 201) {
        throw new Error(`the account "${name}" was refused with status ${response.status()}: ${await response.text()}`);
    }
    return (await response.json()) as IAddedAccount;
}

/** Adds a Wildberries account with `token`. */
export async function addAccountThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    name: string,
    token: string
): Promise<IAddedAccount> {
    return addMarketplaceAccountThroughApi(context, server, 'wildberries', name, { token });
}

/** Adds an Ozon account with its Client ID and API key. */
export async function addOzonAccountThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    name: string,
    key: { clientId: string; apiKey: string }
): Promise<IAddedAccount> {
    return addMarketplaceAccountThroughApi(context, server, 'ozon', name, {
        client_id: key.clientId,
        api_key: key.apiKey
    });
}

/** Adds a Яндекс Маркет account with its Api-Key. */
export async function addYandexAccountThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    name: string,
    apiKey: string
): Promise<IAddedAccount> {
    return addMarketplaceAccountThroughApi(context, server, 'yandex', name, { api_key: apiKey });
}

/** Adds a Мегамаркет account with its token; the key check takes about 5 seconds (four requests a second apart). */
export async function addMegamarketAccountThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    name: string,
    token: string
): Promise<IAddedAccount> {
    return addMarketplaceAccountThroughApi(context, server, 'megamarket', name, { token });
}

/**
 * Reads every account's orders at once (`POST /__test/orders/run`, which only a test build answers, without the 5 minutes
 * «Обновить» waits between two presses): a spec reads again what it changed in a fake marketplace.
 */
export async function readOrdersNow(context: BrowserContext, server: IWyoServer): Promise<void> {
    const response = await context.request.post(`${server.origin}/__test/orders/run`);
    expect(response.status(), 'the test build read the orders').toBe(204);
}

/**
 * How long a reading of every account's money documents may take: the smoke test of Plan 12 measured 130–175 seconds with three
 * accounts, longer than Playwright's own 30 seconds for a request and for a test.
 */
export const MONEY_RUN_TIMEOUT_MS = 240_000;

/**
 * Reads the money documents of every account at once (`POST /__test/money/run`, which only a test build answers, without the day the
 * job waits between two readings): a spec reads again what it changed in a fake marketplace's reports. The request waits up to
 * `MONEY_RUN_TIMEOUT_MS`, and the running test's own time grows by as much, so no spec ends before the run does.
 */
export async function readMoneyNow(context: BrowserContext, server: IWyoServer): Promise<void> {
    test.info().setTimeout(test.info().timeout + MONEY_RUN_TIMEOUT_MS);
    const response = await context.request.post(`${server.origin}/__test/money/run`, { timeout: MONEY_RUN_TIMEOUT_MS });
    expect(response.status(), 'the test build read the money documents').toBe(204);
}

/**
 * Reads the advertising of every account at once (`POST /__test/advertising/run`, which only a test build answers, without the day the
 * job waits between two readings): a spec reads again what it changed in a fake marketplace's advertising.
 */
export async function readAdvertisingNow(context: BrowserContext, server: IWyoServer): Promise<void> {
    const response = await context.request.post(`${server.origin}/__test/advertising/run`);
    expect(response.status(), 'the test build read the advertising').toBe(204);
}

/** The number of orders the wyo server holds (`GET /api/v1/orders`). */
async function orderTotal(context: BrowserContext, server: IWyoServer): Promise<number> {
    const response = await context.request.get(`${server.origin}/api/v1/orders`);
    return ((await response.json()) as { total: number }).total;
}

/**
 * «Обновить» through the API (`POST /api/v1/sync/refresh`), then waits until the wyo server holds `total` orders: the readings go
 * on after the answer, so the condition is asked again until it holds, never after a fixed time.
 */
export async function readOrdersThroughApi(context: BrowserContext, server: IWyoServer, total: number): Promise<void> {
    const response = await context.request.post(`${server.origin}/api/v1/sync/refresh`, { data: {} });
    expect(response.status(), 'the wyo server started the readings').toBe(202);
    await expect
        .poll(() => orderTotal(context, server), {
            message: `the wyo server never held ${total} orders`,
            timeout: 20_000
        })
        .toBe(total);
}

/**
 * «Обновить» of the sales through the API (`POST /api/v1/sales/refresh`), then waits until the order `orderId` shows its payout
 * (`GET /api/v1/orders/{id}`, `order.payout`): the readings go on after the answer, so the condition is asked again until it holds,
 * never after a fixed time. Returns the payout as the wyo server gives it.
 */
export async function readSalesThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    orderId: number
): Promise<{ amount?: number; currency: string; preliminary: boolean; workedOut: boolean; waiting: boolean }> {
    const response = await context.request.post(`${server.origin}/api/v1/sales/refresh`, { data: {} });
    expect(response.status(), 'the wyo server started the readings of the sales').toBe(202);
    type TPayout = { amount?: number; currency: string; preliminary: boolean; workedOut: boolean; waiting: boolean };
    const payoutOf = async (): Promise<TPayout | undefined> => {
        const details = await context.request.get(`${server.origin}/api/v1/orders/${orderId}`);
        return ((await details.json()) as { order: { payout?: TPayout } }).order.payout;
    };
    await expect
        .poll(async () => (await payoutOf()) !== undefined, {
            message: `the order ${orderId} never got a payout`,
            timeout: 30_000
        })
        .toBe(true);
    return (await payoutOf()) as TPayout;
}
