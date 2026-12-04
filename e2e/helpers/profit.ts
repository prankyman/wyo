import { expect, type BrowserContext } from '@playwright/test';
import type { IWyoServer } from '../support/wyo-server.js';

/**
 * The sales and the profit through the wyo server's own API, for the specs of «Прибыль» and «Обзор» that are not about pressing
 * «Обновить продажи»: the readings go on after the answer, so each helper asks again until its condition holds, never after a
 * fixed time.
 */

/** A calendar day as `YYYY-MM-DD` in this computer's own time zone, `days` days from today (negative: before). */
export function dayFromToday(days: number): string {
    const day = new Date();
    day.setDate(day.getDate() + days);
    const month = String(day.getMonth() + 1).padStart(2, '0');
    return `${day.getFullYear()}-${month}-${String(day.getDate()).padStart(2, '0')}`;
}

/**
 * «Обновить продажи» through the API (`POST /api/v1/sales/refresh`, answered once in 5 minutes per wyo server, so a spec that needs
 * it twice runs on a wyo server of its own and reads once), then waits until the wyo server holds `total` records of sales and
 * returns (`GET /api/v1/sales`). `timeout` is longer for a marketplace whose requests wait a second for each other (Мегамаркет).
 */
export async function readSalesListThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    total: number,
    timeout = 30_000
): Promise<void> {
    const response = await context.request.post(`${server.origin}/api/v1/sales/refresh`, { data: {} });
    expect(response.status(), 'the wyo server started the readings of the sales').toBe(202);
    await expect
        .poll(
            async () => {
                const list = await context.request.get(`${server.origin}/api/v1/sales`);
                return ((await list.json()) as { total: number }).total;
            },
            { message: `the wyo server never held ${total} records of sales`, timeout }
        )
        .toBe(total);
}

/**
 * «Обновить» of «Остатки» through the API (`POST /api/v1/stock/refresh`), which also reads the products of the catalogue, then waits
 * until the catalogue the cost-price file is written from (`GET /api/v1/cost-prices`) holds `total` products. `timeout` as above.
 */
export async function readCatalogueThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    total: number,
    timeout = 30_000
): Promise<void> {
    const response = await context.request.post(`${server.origin}/api/v1/stock/refresh`, { data: {} });
    expect(response.status(), 'the wyo server started the readings of the products').toBe(202);
    await expect
        .poll(
            async () => {
                const list = await context.request.get(`${server.origin}/api/v1/cost-prices`);
                return ((await list.json()) as { products: unknown[] }).products.length;
            },
            { message: `the wyo server never held ${total} products of the catalogue`, timeout }
        )
        .toBe(total);
}
