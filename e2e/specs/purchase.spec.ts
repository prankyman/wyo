import { readFileSync } from 'node:fs';
import type { Page } from '@playwright/test';
import { expect, test } from '../fixtures/test.js';
import { addAccountThroughApi, readOrdersThroughApi } from '../helpers/accounts.js';
import { openScreen } from '../helpers/open-screen.js';
import { PHONE } from '../helpers/phone.js';
import { openAllSections, openSection } from '../helpers/sections.js';
import { placeRead, readStockThroughApi } from '../helpers/stock.js';
import { sweepScreen } from '../helpers/sweep.js';
import {
    addFakeFboOrder,
    addFakeWbDelivery,
    addFakeWbProduct,
    CATEGORY,
    makeToken,
    setFakeWbOwnStock,
    setFakeWbSellerStock,
    setUpFake
} from '../support/fake-wildberries.js';
import { screenOf } from '../support/screens.js';
import { ruText } from '../support/texts.js';

/**
 * «Закупка» (`/purchase`): the orders and the stock the wyo server read from the fake Wildberries go the whole way to the page —
 * the states of the products, a row's panel with its numbers, the purchase settings typed, «На моём складе», «Заказал» then
 * «Пришло», «Отметить всё как заказанное» and the purchase list's file, the phone's strip with «Закупка» in it. What every state
 * of a badge, a table, a form and the page says is proved by their unit tests; here the numbers are the real ones. Every test runs
 * on a wyo server of its own, because the readings are answered once in 5 minutes per wyo server and a test changes what it holds.
 */
test.use({ serverKind: 'own' });

const BARCODE_RED = '4600000092001';
const BARCODE_BLUE = '4600000092002';
const BARCODE_GREEN = '4600000092003';
const BARCODE_SKIRT = '4600000092004';
const SKIRT_SELLER = { sid: '00000000-0000-0000-0000-000000000092', name: 'Магазин юбок' } as const;
const SELLER_WAREHOUSE = 1001;
const OWN_WAREHOUSE = { id: 507, name: 'Коледино' } as const;
const DAY_MS = 24 * 60 * 60 * 1000;

/** `days` whole days before now, at noon UTC, as the fake writes a moment. */
const daysAgo = (days: number): string =>
    new Date(Math.floor(Date.now() / DAY_MS - days) * DAY_MS + DAY_MS / 2).toISOString();

/**
 * A Wildberries seller with three products. The red dress: 10 units in the seller's warehouse and 5 in Wildberries' own, and 30
 * orders in the last days — one unit a day over the 30 days of the period, so 15 units last 15 days, less than the 14 days of
 * delivery and 7 of reserve: «Пора заказать», and 36 to buy. The blue dress: 400 units and 3 orders, which last for years: «Хватает».
 * The green dress: 20 units and no order: «Нет продаж».
 */
async function sellerWithThreeProducts(): Promise<string> {
    const token = makeToken();
    const red = await addFakeWbProduct(token, {
        article: 'DRESS-RED',
        title: 'Платье красное',
        tech_size: '42',
        skus: [BARCODE_RED]
    });
    const blue = await addFakeWbProduct(token, {
        article: 'DRESS-BLUE',
        title: 'Платье синее',
        tech_size: '44',
        skus: [BARCODE_BLUE]
    });
    const green = await addFakeWbProduct(token, {
        article: 'DRESS-GREEN',
        title: 'Платье зелёное',
        tech_size: '46',
        skus: [BARCODE_GREEN]
    });
    await setFakeWbSellerStock(token, { warehouse_id: SELLER_WAREHOUSE, chrt_id: red.chrt_id, amount: 10 });
    await setFakeWbSellerStock(token, { warehouse_id: SELLER_WAREHOUSE, chrt_id: blue.chrt_id, amount: 400 });
    await setFakeWbSellerStock(token, { warehouse_id: SELLER_WAREHOUSE, chrt_id: green.chrt_id, amount: 20 });
    await setFakeWbOwnStock(token, {
        chrt_id: red.chrt_id,
        warehouse_id: OWN_WAREHOUSE.id,
        warehouse_name: OWN_WAREHOUSE.name,
        region_name: 'Центральный',
        quantity: 5,
        in_way_to_client: 0,
        in_way_from_client: 0
    });
    return token;
}

/**
 * The orders of the seller, made after its account was added: the wyo server asks Wildberries' list only for the rows changed after
 * the account was added, so a row made before it would never be read.
 */
async function sellerOrders(token: string): Promise<void> {
    for (let unit = 0; unit < 30; unit++) {
        await addFakeFboOrder(token, {
            srid: `purchase-red-${unit}`,
            supplier_article: 'DRESS-RED',
            barcode: BARCODE_RED,
            warehouse_name: OWN_WAREHOUSE.name,
            date: daysAgo(2 + (unit % 5))
        });
    }
    for (let unit = 0; unit < 3; unit++) {
        await addFakeFboOrder(token, {
            srid: `purchase-blue-${unit}`,
            supplier_article: 'DRESS-BLUE',
            barcode: BARCODE_BLUE,
            warehouse_name: OWN_WAREHOUSE.name,
            date: daysAgo(3)
        });
    }
}

/** The seller added to the wyo server, and its stock and its 33 orders read. */
async function readSeller(page: Page, server: Parameters<typeof addAccountThroughApi>[1]): Promise<void> {
    const token = await sellerWithThreeProducts();
    await addAccountThroughApi(page.context(), server, 'Магазин платьев', token);
    await sellerOrders(token);
    await readStockThroughApi(page.context(), server, (places) => placeRead(places, OWN_WAREHOUSE.name));
    await readOrdersThroughApi(page.context(), server, 33);
}

/** The row of the product with this article in the table. */
const rowOf = (page: Page, article: string) => page.getByTestId('purchase-products-row').filter({ hasText: article });

test('the products stand in their states with the numbers counted from the orders and the stock, and the page fits the phone and stands level at every width', async ({
    ownerPage: page,
    server
}) => {
    await readSeller(page, server);

    await openScreen(page, '/purchase');

    await expect(page.getByTestId('purchase-products-row')).toHaveCount(3);
    await expect(page.getByTestId('purchase-state-tab-all')).toContainText('3');
    await expect(page.getByTestId('purchase-state-tab-due')).toContainText('1');
    await expect(page.getByTestId('purchase-state-tab-enough')).toContainText('1');
    await expect(page.getByTestId('purchase-state-tab-noSales')).toContainText('1');
    const red = rowOf(page, 'DRESS-RED');
    await expect(red.getByTestId('purchase-products-state-badge')).toHaveText(ruText('purchase.state.due'));
    await expect(red.getByTestId('purchase-products-buy')).toHaveText('36');
    await expect(rowOf(page, 'DRESS-BLUE').getByTestId('purchase-products-state-badge')).toHaveText(
        ruText('purchase.state.enough')
    );
    await expect(rowOf(page, 'DRESS-GREEN').getByTestId('purchase-products-state-badge')).toHaveText(
        ruText('purchase.state.noSales')
    );

    await page.getByTestId('purchase-state-tab-due').click();

    await expect(page.getByTestId('purchase-products-row')).toHaveCount(1);
    expect(new URL(page.url()).searchParams.get('state')).toBe('due');

    await sweepScreen(page, screenOf('/purchase'));
    await sweepScreen(page, screenOf('/purchase'), { before: openAllSections });
});

test('a row opens its numbers beside the list, and the panel fits the phone and stands level at every width', async ({
    ownerPage: page,
    server,
    requests,
    baseURL
}) => {
    await readSeller(page, server);
    await openScreen(page, '/purchase');

    await rowOf(page, 'DRESS-RED').getByTestId('purchase-products-link').click();

    const panel = page.getByTestId('purchase-panel-panel');
    await expect(panel).toBeVisible();
    await expect(page.getByTestId('purchase-products-row'), 'the list stays beside the details').not.toHaveCount(0);
    await expect(panel).toContainText('Платье красное');
    await expect(panel.getByTestId('purchase-details-state')).toHaveText(ruText('purchase.state.due'));
    await expect(panel.getByTestId('purchase-details-places-row')).not.toHaveCount(0);
    expect(new URL(page.url()).searchParams.get('row')).not.toBeNull();

    await sweepScreen(page, screenOf('/purchase'), {
        before: async (opened) => {
            await opened.getByTestId('purchase-products-card-link').filter({ hasText: 'DRESS-RED' }).click();
            await expect(opened.getByTestId('purchase-panel-panel')).toBeVisible();
            await openSection(opened, 'purchase-settings');
            await openSection(opened, 'purchase-mine');
        }
    });

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/purchase');
    await rowOf(page, 'DRESS-RED').getByTestId('purchase-products-link').click();
    await page.getByTestId('purchase-panel-close').click();

    await expect(panel).toHaveCount(0);
    expect(new URL(page.url()).searchParams.get('row')).toBeNull();
    // Rule R3: the page asked only the wyo server.
    expect(requests.outside([baseURL!])).toEqual([]);
});

/** The day `days` from today (before it when negative), as `YYYY-MM-DD`. */
const dayFrom = (days: number): string => new Date(Date.now() + days * DAY_MS).toISOString().slice(0, 10);

test('«В пути» counts the units of a delivery on its way to Wildberries’ warehouse, not a planned one, and the panel lists both and fits the phone', async ({
    ownerPage: page,
    server
}) => {
    const token = await sellerWithThreeProducts();
    // On its way: 10 units of the red dress to Коледино since yesterday. Planned: 40 more, not sent yet.
    const going = await addFakeWbDelivery(token, {
        goods: [{ barcode: BARCODE_RED, units: 10 }],
        status: 3,
        supply_date: dayFrom(-1),
        warehouse_id: OWN_WAREHOUSE.id,
        warehouse_name: OWN_WAREHOUSE.name
    });
    await addFakeWbDelivery(token, {
        goods: [{ barcode: BARCODE_RED, units: 40 }],
        status: 2,
        supply_date: dayFrom(7),
        warehouse_id: OWN_WAREHOUSE.id,
        warehouse_name: OWN_WAREHOUSE.name
    });
    await addAccountThroughApi(page.context(), server, 'Магазин платьев', token);
    await sellerOrders(token);
    await readStockThroughApi(page.context(), server, (places) => placeRead(places, OWN_WAREHOUSE.name));
    await readOrdersThroughApi(page.context(), server, 33);
    // The deliveries are read after the stock by the same «Обновить»: wait until the list counts them.
    await expect
        .poll(
            async () => {
                const list = await page.context().request.get(`${server.origin}/api/v1/purchase`);
                const body = (await list.json()) as { products: { article: string; onTheWay: number }[] };
                return body.products.find((row) => row.article === 'DRESS-RED')?.onTheWay;
            },
            { message: 'the wyo server never counted the delivery on its way', timeout: 30_000 }
        )
        .toBe(10);

    await openScreen(page, '/purchase');

    // 15 units at hand and 10 on their way: 51 needed less 25, so 26 to buy where it was 36 without the delivery.
    const red = rowOf(page, 'DRESS-RED');
    await expect(red.getByTestId('purchase-products-onTheWay')).toHaveText('10');
    await expect(red.getByTestId('purchase-products-buy')).toHaveText('26');
    await expect(rowOf(page, 'DRESS-BLUE').getByTestId('purchase-products-onTheWay')).toHaveText('0');

    await red.getByTestId('purchase-products-link').click();
    const panel = page.getByTestId('purchase-panel-panel');
    await expect(panel.getByTestId('purchase-details-facts-onTheWay')).toContainText(
        ruText('purchase.details.onTheWay.planned', { planned: '40' })
    );
    await expect(panel.getByTestId('purchase-details-facts-total')).toHaveText(
        `15 + 10 + 0 = 25 (${ruText('purchase.mark.counted')})`
    );
    const deliveries = panel.getByTestId('purchase-details-deliveries').getByRole('listitem');
    await expect(deliveries).toHaveCount(2);
    await expect(deliveries.filter({ hasText: String(going.supply_id) })).toContainText(
        ruText('purchase.delivery.counts.on_the_way')
    );
    await expect(deliveries.filter({ hasText: ruText('purchase.delivery.counts.planned') })).toContainText(
        OWN_WAREHOUSE.name
    );

    await sweepScreen(page, screenOf('/purchase'), {
        before: async (opened) => {
            await opened.getByTestId('purchase-products-card-link').filter({ hasText: 'DRESS-RED' }).click();
            await expect(opened.getByTestId('purchase-details-deliveries')).toBeVisible();
        }
    });
});

test('a delivery 30 days past its day is long on its way and the bell says so, a token without «Поставки» says «не видно», and «Остатки» shows what goes to the warehouse', async ({
    ownerPage: page,
    server
}) => {
    const token = await sellerWithThreeProducts();
    // Since yesterday 10 units of the red dress go to Коледино; 5 more left 40 days ago and were never accepted.
    for (const [units, days] of [
        [10, -1],
        [5, -40]
    ]) {
        await addFakeWbDelivery(token, {
            goods: [{ barcode: BARCODE_RED, units }],
            status: 3,
            supply_date: dayFrom(days),
            warehouse_id: OWN_WAREHOUSE.id,
            warehouse_name: OWN_WAREHOUSE.name
        });
    }
    await addAccountThroughApi(page.context(), server, 'Магазин платьев', token);
    // A second shop, of a seller of its own so that it does not wait for the first one's limits, whose token has every category
    // but «Поставки»: its skirt lies at Коледино.
    const blind = makeToken({
        seller: SKIRT_SELLER.sid,
        categories:
            CATEGORY.content |
            CATEGORY.analytics |
            CATEGORY.marketplace |
            CATEGORY.statistics |
            CATEGORY.promotion |
            CATEGORY.finance
    });
    await setUpFake(blind, { seller: SKIRT_SELLER });
    const skirt = await addFakeWbProduct(blind, {
        article: 'SKIRT-GREY',
        title: 'Юбка серая',
        tech_size: '44',
        skus: [BARCODE_SKIRT]
    });
    await setFakeWbOwnStock(blind, {
        chrt_id: skirt.chrt_id,
        warehouse_id: OWN_WAREHOUSE.id,
        warehouse_name: OWN_WAREHOUSE.name,
        region_name: 'Центральный',
        quantity: 8,
        in_way_to_client: 0,
        in_way_from_client: 0
    });
    await addAccountThroughApi(page.context(), server, 'Магазин юбок', blind);
    await readStockThroughApi(
        page.context(),
        server,
        (places) => places.filter((place) => placeRead([place], OWN_WAREHOUSE.name)).length === 2
    );
    await expect
        .poll(
            async () => {
                const list = await page.context().request.get(`${server.origin}/api/v1/purchase`);
                const body = (await list.json()) as { products: { article: string; onTheWay: number; long: number }[] };
                const red = body.products.find((row) => row.article === 'DRESS-RED');
                return [red?.onTheWay, red?.long];
            },
            { message: 'the wyo server never counted the deliveries of the red dress', timeout: 30_000 }
        )
        .toEqual([10, 1]);

    await openScreen(page, '/purchase');
    await expect(rowOf(page, 'DRESS-RED').getByTestId('purchase-products-onTheWay')).toHaveText('10');
    await expect(rowOf(page, 'SKIRT-GREY').getByTestId('purchase-products-onTheWay')).toHaveText(
        ruText('purchase.onTheWay.hidden')
    );

    await rowOf(page, 'DRESS-RED').getByTestId('purchase-products-link').click();
    const panel = page.getByTestId('purchase-panel-panel');
    await expect(panel.getByTestId('purchase-details-facts-onTheWay')).toContainText(
        ruText('purchase.details.onTheWay.long.one', { count: 1 })
    );
    await expect(
        panel
            .getByTestId('purchase-details-deliveries')
            .getByRole('listitem')
            .filter({ hasText: ruText('purchase.delivery.counts.long') })
    ).toHaveCount(1);
    await page.keyboard.press('Escape');

    await rowOf(page, 'SKIRT-GREY').getByTestId('purchase-products-link').click();
    await expect(panel.getByTestId('purchase-details-hidden-0')).toContainText('Магазин юбок');
    await expect(panel.getByTestId('purchase-details-facts-onTheWay')).not.toContainText(
        ruText('purchase.mark.counted')
    );
    await page.keyboard.press('Escape');

    await page.getByTestId('notification-bell').click();
    await expect(
        page.getByTestId('notification-line').filter({ hasText: ruText('notices.purchase.long.one', { count: 1 }) })
    ).toHaveCount(1);
    await page.keyboard.press('Escape');

    await openScreen(page, '/stock');
    await page.getByTestId('stock-view-tab-products').click();
    const place = page
        .getByTestId('stock-products-row')
        .filter({ hasText: BARCODE_RED })
        .getByTestId('stock-products-place')
        .filter({ hasText: OWN_WAREHOUSE.name });
    await expect(place.getByTestId('stock-products-numbers-onTheWay')).toHaveText('10');

    await sweepScreen(page, screenOf('/stock'), {
        before: async (opened) => {
            await opened.getByTestId('stock-view-tab-products').click();
            // The list keeps its table hidden beside the phone's cards: the number looked for is the one shown.
            await expect(
                opened.getByTestId('stock-products-numbers-onTheWay').filter({ visible: true }).first()
            ).toBeVisible();
        }
    });
});

test('a lead time typed for the product and «На моём складе» change what is to buy, and «Не закупаю» takes the product out of the count', async ({
    ownerPage: page,
    server
}) => {
    await readSeller(page, server);
    await openScreen(page, '/purchase');
    await rowOf(page, 'DRESS-RED').getByTestId('purchase-products-link').click();
    await expect(page.getByTestId('purchase-panel-panel')).toBeVisible();

    // 30 days of delivery instead of 14: one unit a day needs 30 + 30 + 7 = 67, and 15 are there: 52 to buy.
    await openSection(page, 'purchase-settings');
    await page.getByTestId('purchase-settings-leadDays-box').fill('30');
    await page.getByTestId('purchase-settings-save').click();

    await expect(page.getByTestId('purchase-settings-saved')).toBeVisible();
    await expect(rowOf(page, 'DRESS-RED').getByTestId('purchase-products-buy')).toHaveText('52');

    // 100 units at home: 115 units last 115 days, more than the 30 + 7 of delivery and reserve.
    await openSection(page, 'purchase-mine');
    await page.getByTestId('purchase-mine-units-box').fill('100');
    await page.getByTestId('purchase-mine-save').click();

    await expect(page.getByTestId('purchase-mine-saved')).toBeVisible();
    await expect(rowOf(page, 'DRESS-RED').getByTestId('purchase-products-state-badge')).toHaveText(
        ruText('purchase.state.enough')
    );

    await openSection(page, 'purchase-settings');
    await page.getByTestId('purchase-settings-notBought-box').check();
    await page.getByTestId('purchase-settings-save').click();

    // The product leaves the list and stays findable under «Не закупаю».
    await expect(rowOf(page, 'DRESS-RED')).toHaveCount(0);
    await expect(page.getByTestId('purchase-state-tab-notBought')).toContainText('1');
    await page.goto('/purchase?state=notBought');
    await expect(rowOf(page, 'DRESS-RED').getByTestId('purchase-products-state-badge')).toHaveText(
        ruText('purchase.state.notBought')
    );
});

test('«Заказал» puts units on order and «Пришло» moves them to «На моём складе»', async ({
    ownerPage: page,
    server
}) => {
    await readSeller(page, server);
    await openScreen(page, '/purchase');
    await rowOf(page, 'DRESS-RED').getByTestId('purchase-products-link').click();
    await expect(page.getByTestId('purchase-panel-panel')).toBeVisible();
    await expect(page.getByTestId('purchase-orders-none')).toBeVisible();

    await page.getByTestId('purchase-orders-add-open').click();
    await page.getByTestId('purchase-orders-add-units-box').fill('60');
    await page.getByTestId('purchase-orders-add-send').click();

    await expect(page.getByTestId('purchase-orders-item')).toHaveCount(1);
    await expect(page.getByTestId('purchase-orders-item-units')).toContainText('60');
    // 15 on hand and 60 ordered last 75 days: «Хватает», and nothing is left to buy.
    await expect(rowOf(page, 'DRESS-RED').getByTestId('purchase-products-state-badge')).toHaveText(
        ruText('purchase.state.enough')
    );

    await page.getByTestId('purchase-orders-item-arrived').click();
    await expect(
        page.getByTestId('purchase-orders-item-arrived-add'),
        'not ticked unless the owner says so'
    ).not.toBeChecked();
    await page.getByTestId('purchase-orders-item-arrived-add').check();
    await page.getByTestId('purchase-orders-item-arrived-window-confirm').click();

    await expect(page.getByTestId('purchase-orders-none')).toBeVisible();
    await openSection(page, 'purchase-mine');
    await expect(page.getByTestId('purchase-mine-units-box')).toHaveValue('60');
});

test('«Отметить всё как заказанное» orders every product to buy, and the purchase list is written as a file with its rows', async ({
    ownerPage: page,
    server
}) => {
    await readSeller(page, server);
    await openScreen(page, '/purchase');
    await expect(page.getByTestId('purchase-list')).toBeVisible();

    const [download] = await Promise.all([
        page.waitForEvent('download'),
        page.getByTestId('purchase-list-download-csv').click()
    ]);
    const table = readFileSync((await download.path())!, 'utf8').replace(/^\uFEFF/, '');
    const lines = table.trim().split(/\r?\n/);
    expect(lines, 'a header and the one product to buy').toHaveLength(2);
    expect(lines[1]).toContain('DRESS-RED');
    expect(lines[1]).toContain('36');

    await page.getByTestId('purchase-list-mark-all').click();
    await page.getByTestId('purchase-list-mark-all-window-confirm').click();

    await expect(page.getByTestId('purchase-list-answer-saved')).toBeVisible();
    // 15 on hand and 36 ordered: nothing is left to buy.
    await expect(page.getByTestId('purchase-nothing-to-buy')).toBeVisible();
});

test('on the phone «Закупка» is a tab of the bottom strip, no label is cut, and «Настройки» waits in «Ещё»', async ({
    ownerPage: page
}) => {
    await page.setViewportSize(PHONE);
    await openScreen(page, '/');

    const strip = page.getByTestId('app-tabstrip');
    await expect(strip.getByTestId('nav-purchase-tab')).toHaveText(ruText('nav.purchase'));
    await expect(strip.getByTestId('nav-settings-tab')).toHaveCount(0);
    // A label wider than its tab is cut to «…»: none may be.
    const cut = await strip
        .getByTestId('nav-tab-label')
        .evaluateAll((labels) =>
            labels
                .filter((label) => label.scrollWidth > label.clientWidth)
                .map(
                    (label) =>
                        `«${label.textContent}» needs ${label.scrollWidth} px, its tab has ${label.clientWidth} px`
                )
        );
    expect(cut).toEqual([]);
    await page.getByTestId('nav-more-tab').click();
    await expect(page.getByTestId('nav-more-sheet-panel').getByTestId('nav-settings-more')).toBeVisible();
    await page.keyboard.press('Escape');

    await strip.getByTestId('nav-purchase-tab').click();

    await expect(page.getByTestId('purchase')).toBeVisible();
    expect(new URL(page.url()).pathname).toBe('/purchase');
});
