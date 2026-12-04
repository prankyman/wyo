import { expect, type BrowserContext } from '@playwright/test';
import type { IWyoServer } from '../support/wyo-server.js';

/**
 * The stock of the wyo server through its own API, for the specs that need places read but are not about «Обновить»: that button is
 * pressed by `e2e/specs/stock.spec.ts` itself. The calls are made by the context's own request object, which carries the signed-in
 * owner's session (`signInThroughApi`).
 */

/** The part of a place (`GET /api/v1/stock/places`) a spec waits for. */
export interface IStockPlaceBrief {
    id: string;
    warehouseName: string;
    own: boolean;
    marketplace: string;
    products: number;
    readAt?: string;
    /** The marketplace refused this place's stock at its last reading. */
    notGiven?: boolean;
}

/** The places the wyo server holds now. */
export async function stockPlaces(context: BrowserContext, server: IWyoServer): Promise<IStockPlaceBrief[]> {
    const response = await context.request.get(`${server.origin}/api/v1/stock/places`);
    expect(response.status(), 'the wyo server listed the places').toBe(200);
    return ((await response.json()) as { places: IStockPlaceBrief[] }).places;
}

/**
 * «Обновить» of «Остатки» through the API (`POST /api/v1/stock/refresh`), then waits until `ready` holds for the places: the
 * readings go on after the answer, so the condition is asked again until it holds, never after a fixed time. The wyo server answers
 * once in 5 minutes; a press it answers with `too_soon` (429) leaves the readings of the earlier one running, and they are waited for just the same.
 */
export async function readStockThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    ready: (places: IStockPlaceBrief[]) => boolean
): Promise<void> {
    const response = await context.request.post(`${server.origin}/api/v1/stock/refresh`, { data: {} });
    expect([202, 429], 'the wyo server started the readings of the stock').toContain(response.status());
    await expect
        .poll(async () => ready(await stockPlaces(context, server)), {
            message: 'the wyo server never held the places the test waits for',
            timeout: 30_000
        })
        .toBe(true);
}

/** Whether the place called `name` was read (it has a time of reading). */
export const placeRead = (places: IStockPlaceBrief[], name: string): boolean =>
    places.some((place) => place.warehouseName === name && place.readAt !== undefined);
