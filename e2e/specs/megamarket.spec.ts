import type { Page } from '@playwright/test';
import { expect, test } from '../fixtures/test.js';
import { readOrdersThroughApi } from '../helpers/accounts.js';
import { openScreen } from '../helpers/open-screen.js';
import { orderRowOf } from '../helpers/order-rows.js';
import { openSection } from '../helpers/sections.js';
import { placeRead, readStockThroughApi } from '../helpers/stock.js';
import { sweepScreen } from '../helpers/sweep.js';
import {
    FAKE_MEGAMARKET_CABINET,
    FAKE_MEGAMARKET_READS,
    FAKE_MEGAMARKET_SHOP_PLACE,
    FAKE_MEGAMARKET_WAREHOUSE,
    fakeMegamarketCalls,
    makeFakeMegamarketShipment,
    makeMegamarketToken,
    setFakeMegamarketStock,
    setUpFakeMegamarket,
    type IFakeMegamarketShipment
} from '../support/fake-megamarket.js';
import { screenOf } from '../support/screens.js';
import { ruText } from '../support/texts.js';

/**
 * A Мегамаркет account on «Маркетплейсы», its orders on «Заказы» and its stock on «Остатки», against the fake Мегамаркет (Plan 15):
 * the account added with a made-up token, its card with the token's last four characters, its shops (one switched off) and the
 * places it learned from the orders; its DBS orders (one through CDEK) and its C&C orders in their states, filtered by scheme, and a
 * shipment of another scheme left out; the stock of a learned warehouse with a blocked card, and a shop's place whose stock
 * Мегамаркет refuses; a token Мегамаркет does not know refused on the form. What every state of a card, an order and a place says is
 * proved by the components' unit tests. Each test runs on a wyo server of its own: «Обновить» is answered once in 5 minutes.
 */
test.use({ serverKind: 'own' });

/** Every request of a token waits a second for the one before (the cautious limit), so a test reads for longer than Playwright's 30 seconds. */
test.describe.configure({ timeout: 120_000 });

/** Sets a fresh token up at the fake: the shared made-up cabinet, with the shop's place refusing its stock. */
async function freshToken(): Promise<string> {
    const token = makeMegamarketToken();
    await setUpFakeMegamarket(token, {
        ...FAKE_MEGAMARKET_CABINET,
        stockRefused: [FAKE_MEGAMARKET_SHOP_PLACE.locationId]
    });
    return token;
}

/**
 * How long the key check may take: four requests one second apart (a card, an order, the active and the switched-off shops) within
 * the cautious limit of one request a second; 5 seconds measured on 2026-12-04, longer than an assertion's 5 seconds.
 */
const KEY_CHECK_TIMEOUT_MS = 15_000;

/** Fills «Добавить аккаунт» for Мегамаркет and sends it. */
async function addThroughTheForm(page: Page, token: string): Promise<void> {
    await openScreen(page, '/marketplaces');
    await page.locator('#marketplaces-choose-box').selectOption('megamarket');
    await page.getByTestId('account-add-form-name').fill('Кабинет на Мегамаркете');
    await page.getByTestId('account-add-form-key-token').fill(token);
    await page.getByTestId('account-add-form-send').click();
}

const MUG = { offerId: 'MUG', goodsId: 1001, name: 'Кружка', price: 500 };
const PLATE = { offerId: 'PLATE', goodsId: 1002, name: 'Тарелка', price: 700 };

/** A shipment the seller delivers itself, collected at the warehouse «Север». */
const delivered = (change: Partial<IFakeMegamarketShipment>): IFakeMegamarketShipment => ({
    serviceScheme: 'DELIVERY_BY_MERCHANT',
    location: FAKE_MEGAMARKET_WAREHOUSE,
    items: [MUG],
    ...change
});

/** A shipment the buyer collects from the shop on Ленина. */
const collected = (change: Partial<IFakeMegamarketShipment>): IFakeMegamarketShipment => ({
    serviceScheme: 'COLLECT_BY_CUSTOMER',
    location: FAKE_MEGAMARKET_SHOP_PLACE,
    items: [PLATE],
    ...change
});

test('a Мегамаркет account lists its shops, learns its places from orders, shows its DBS and C&C orders by scheme and its stock', async ({
    ownerPage: page,
    server,
    requests,
    baseURL
}) => {
    const token = await freshToken();
    const shipments = {
        dbsNew: await makeFakeMegamarketShipment(token, delivered({})),
        dbsCdek: await makeFakeMegamarketShipment(
            token,
            delivered({ deliveryOperator: 'CDEK', status: 'CONFIRMED', items: [MUG, MUG, PLATE] })
        ),
        dbsShipped: await makeFakeMegamarketShipment(token, delivered({ status: 'SHIPPED' })),
        pickupPacked: await makeFakeMegamarketShipment(token, collected({ status: 'PACKED' })),
        pickupCancelled: await makeFakeMegamarketShipment(token, collected({ status: 'CUSTOMER_CANCELED' }))
    };
    const otherScheme = await makeFakeMegamarketShipment(token, delivered({ serviceScheme: 'DELIVERY_BY_GOODS' }));
    await setFakeMegamarketStock(token, { locationId: 77, offerId: 'MUG', remainQuantity: 5, sourceQuantity: 6 });
    await setFakeMegamarketStock(token, { locationId: 77, offerId: 'PLATE', remainQuantity: 2, sourceQuantity: 2 });

    await addThroughTheForm(page, token);
    await expect(page.getByTestId('account-add-form-answer-saved')).toHaveText(ruText('accounts.form.added'), {
        timeout: KEY_CHECK_TIMEOUT_MS
    });

    const card = page.getByTestId('account-card');
    await expect(card.getByTestId('account-facts-key')).toHaveText(
        ruText('accounts.fact.key.value', { last4: token.slice(-4) })
    );
    await expect(card.getByTestId('account-note-schemes')).toHaveText(ruText('marketplace.megamarket.note.schemes'));
    await expect(card.getByTestId('account-shops-inactive-STORE-2')).toContainText(ruText('accounts.shops.inactive'));
    expect(await page.content(), 'the page holds the token').not.toContain(token.slice(0, -4));

    // The orders: five of the two schemes; the shipment of another scheme is left out.
    await readOrdersThroughApi(page.context(), server, 5);
    await openScreen(page, '/orders');
    await expect(orderRowOf(page, otherScheme)).toHaveCount(0);

    const want: [string, string, string][] = [
        [shipments.dbsNew, 'dbs', 'orders.state.new'],
        [shipments.dbsCdek, 'dbs', 'orders.state.assembling'],
        [shipments.dbsShipped, 'dbs', 'orders.state.in_delivery'],
        [shipments.pickupPacked, 'pickup', 'orders.state.assembling'],
        [shipments.pickupCancelled, 'pickup', 'orders.state.cancelled.buyer']
    ];
    for (const [number, scheme, state] of want) {
        const row = orderRowOf(page, number);
        await expect(row).toHaveAttribute('data-scheme', scheme);
        await expect(row.getByTestId('orders-list-scheme')).toContainText(ruText(`orders.scheme.${scheme}`));
        await expect(row.getByTestId('orders-list-state')).toHaveText(ruText(state));
    }

    await orderRowOf(page, shipments.dbsCdek).getByTestId('orders-list-link').click();
    const panel = page.getByTestId('order-details-panel');
    await expect(panel.getByTestId('order-lines-1-article')).toHaveText('MUG');
    await expect(panel.getByTestId('order-lines-2-article')).toHaveText('PLATE');
    await page.getByTestId('order-details-close').click();

    await openSection(page, 'orders-filter');
    await page.getByTestId('orders-filter-scheme').selectOption('pickup');
    await page.getByTestId('orders-filter-apply').click();
    const rows = page.getByTestId('orders-list-row');
    await expect(rows).toHaveCount(2);
    await expect(page.getByTestId('orders-filter-chip-scheme')).toContainText(
        ruText('orders.chip.scheme', { value: ruText('orders.scheme.pickup') })
    );
    await sweepScreen(page, screenOf('/orders'));

    // The places learned from the orders: the warehouse «Север» and the shop's place, named on the card.
    await openScreen(page, '/marketplaces');
    await expect(card.getByTestId('account-learned-warehouses-list')).toContainText(FAKE_MEGAMARKET_WAREHOUSE.name);
    await expect(card.getByTestId('account-learned-warehouses-shop-91')).toBeVisible();
    await expect(card.getByTestId('account-shops-stock-pending-STORE-2')).toBeVisible();
    await expect(card.getByTestId('account-shops-stock-pending-STORE-1')).toHaveCount(0);

    // The stock: the warehouse's numbers with the blocked card marked, and the shop's place without a number.
    await readStockThroughApi(
        page.context(),
        server,
        (places) => placeRead(places, FAKE_MEGAMARKET_WAREHOUSE.name) && places.some((place) => place.notGiven === true)
    );
    await openScreen(page, '/stock');
    await openSection(page, 'stock-places-seller');
    const seller = page.getByTestId('stock-places-seller');
    const north = seller.getByTestId('stock-places-card').filter({ hasText: FAKE_MEGAMARKET_WAREHOUSE.name });
    await expect(north.getByTestId('stock-places-card-facts-available')).toHaveText('7');
    const shop = seller.getByTestId('stock-places-card').filter({ hasText: FAKE_MEGAMARKET_SHOP_PLACE.name });
    await expect(shop.getByTestId('stock-places-card-facts-available')).toHaveText(
        ruText('marketplace.megamarket.stock.notGiven')
    );
    await sweepScreen(page, screenOf('/stock'));

    await openScreen(page, '/stock');
    await openSection(page, 'stock-places-seller');
    await north.getByTestId('stock-places-card-link').click();
    await expect(page.getByTestId('stock-table-row')).toHaveCount(2);
    const table = page.getByTestId('stock-table-table');
    await expect(table.getByTestId('stock-table-product-cell-state-PLATE')).toContainText(
        ruText('marketplace.megamarket.product.state.BLOCKED')
    );
    await expect(table.getByTestId('stock-table-product-cell-state-MUG')).toHaveCount(0);

    // The wyo server only read: every call it made is one of the nine methods that read or ask for a report of the seller's own data.
    const calls = await fakeMegamarketCalls(token);
    expect(calls.length, 'the wyo server called the fake').toBeGreaterThan(0);
    const writes = calls.filter((call) => !FAKE_MEGAMARKET_READS.some((end) => call.path.endsWith(end)));
    expect(writes, 'a call that is not one of the nine methods').toEqual([]);
    expect(requests.outside([baseURL!])).toEqual([]);
});

test('«Маркетплейсы» with a Мегамаркет card fits the phone and stands level at every width', async ({
    ownerPage: page
}) => {
    await addThroughTheForm(page, await freshToken());
    await expect(page.getByTestId('account-card')).toHaveCount(1, { timeout: KEY_CHECK_TIMEOUT_MS });

    await sweepScreen(page, screenOf('/marketplaces'));
});

test('a token Мегамаркет does not know is refused with its sentence on the token box, and no account is added', async ({
    ownerPage: page,
    expectedRefusals
}) => {
    expectedRefusals.push({ status: 422, pathEnd: '/api/v1/accounts' });

    await addThroughTheForm(page, makeMegamarketToken());

    await expect(page.getByTestId('account-add-form-key-token-error')).toHaveText(
        ruText('marketplace.megamarket.refusal.key_refused')
    );
    await expect(page.getByTestId('account-card')).toHaveCount(0);
});
