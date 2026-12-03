import { expect, test } from '../fixtures/test.js';
import {
    addAccountThroughApi,
    addOzonAccountThroughApi,
    addYandexAccountThroughApi,
    readOrdersThroughApi
} from '../helpers/accounts.js';
import { orderRowOf } from '../helpers/order-rows.js';
import { openScreen } from '../helpers/open-screen.js';
import { PHONE } from '../helpers/phone.js';
import { openAllSections, openSection } from '../helpers/sections.js';
import { placeRead, readStockThroughApi } from '../helpers/stock.js';
import { sweepScreen } from '../helpers/sweep.js';
import type { Page } from '@playwright/test';
import {
    addFakeWbProduct,
    CATEGORY,
    makeFakeOrder,
    makeToken,
    setFakeWbOwnStock,
    setFakeWbSellerStock
} from '../support/fake-wildberries.js';
import {
    fakeOzonProductId,
    hoursFromNow,
    makeOzonKey,
    type IFakeOzonKey,
    setFakeOzonOwnStock,
    setFakeOzonSellerStock,
    setUpFakeOzon
} from '../support/fake-ozon.js';
import {
    FAKE_YANDEX_CABINET,
    FAKE_YANDEX_SHOP_FBS,
    FAKE_YANDEX_SHOP_FBY,
    makeYandexKey,
    setFakeYandexOwnStock,
    setFakeYandexStock,
    setUpFakeYandex
} from '../support/fake-yandex.js';
import { screenOf } from '../support/screens.js';
import { ruText } from '../support/texts.js';

/**
 * «Остатки» (`/stock`): the stock the wyo server read from the three fake marketplaces — a place of each kind of each marketplace,
 * the columns of a place's table from what the place gives, the search and a row's details, a token without «Контент» and the
 * notes of its card, «Обновить» pressed twice, a product that is on two marketplaces as one row of «По товарам», a warehouse of a
 * Яндекс Маркет group, a Wildberries order's line named by the catalogue, and the phone's strip with «Остатки» in it and «Журнал
 * запросов» in «Ещё». What every state of a card, a table and a page says is proved by the unit tests of the components and the
 * page; here the numbers go the whole way from the fakes through the real wyo server to the page. «Обновить» is answered once in 5
 * minutes per wyo server, so every test runs on a wyo server of its own.
 */
test.use({ serverKind: 'own' });

/** Opens the card of the marketplace's own place called `name` on «Остатки» and waits for its table. */
async function openPlace(page: Page, name: string): Promise<void> {
    await openSection(page, 'stock-places-own');
    await page.getByTestId('stock-places-card-link').filter({ hasText: name }).click();
    await expect(page.getByTestId('stock-table-row')).not.toHaveCount(0);
}

const BARCODE_RED = '4600000090001';
const BARCODE_BLUE = '4600000090002';
const SELLER_WAREHOUSE_WB = 1001;
const OWN_WAREHOUSE_WB = { id: 507, name: 'Коледино' } as const;
const OZON_FBS = { id: 1001, name: 'Склад FBS' } as const;
const OZON_RFBS = { id: 1002, name: 'Склад rFBS' } as const;
const OZON_OWN = { id: 3001, name: 'Хоругвино' } as const;
const YANDEX_FBS_WAREHOUSE = { id: 301, name: 'Склад FBS' } as const;
const YANDEX_OWN = { id: 9001, name: 'Маркет Томилино' } as const;

/** A Wildberries seller with two products: 30 and 7 units in the seller's warehouse, and the first also in Wildberries' own. */
async function wildberriesSeller(): Promise<string> {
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
    await setFakeWbSellerStock(token, { warehouse_id: SELLER_WAREHOUSE_WB, chrt_id: red.chrt_id, amount: 30 });
    await setFakeWbSellerStock(token, { warehouse_id: SELLER_WAREHOUSE_WB, chrt_id: blue.chrt_id, amount: 7 });
    await setFakeWbOwnStock(token, {
        chrt_id: red.chrt_id,
        warehouse_id: OWN_WAREHOUSE_WB.id,
        warehouse_name: OWN_WAREHOUSE_WB.name,
        region_name: 'Центральный',
        quantity: 12,
        in_way_to_client: 3,
        in_way_from_client: 1
    });
    return token;
}

/** An Ozon seller with the red dress under the same barcode as Wildberries': FBS 15 free of 20, rFBS 4, and 9 in Ozon's own. */
async function ozonSeller(): Promise<IFakeOzonKey> {
    const key = makeOzonKey();
    await setUpFakeOzon(key.apiKey, {
        client_id: key.clientId,
        seller_name: 'ООО «Тестовый продавец»',
        expires_at: hoursFromNow(60 * 24),
        roles: [{ name: 'Admin', methods: [] }],
        warehouses: [{ ...OZON_FBS }, { ...OZON_RFBS, is_rfbs: true }],
        products: [{ sku: 2001, offer_id: 'DRESS-RED-OZ', name: 'Платье красное', barcodes: [BARCODE_RED] }]
    });
    const product_id = fakeOzonProductId(0);
    await setFakeOzonSellerStock(key.apiKey, { warehouse_id: OZON_FBS.id, product_id, present: 20, reserved: 5 });
    await setFakeOzonSellerStock(key.apiKey, { warehouse_id: OZON_RFBS.id, product_id, present: 4, reserved: 0 });
    await setFakeOzonOwnStock(key.apiKey, {
        warehouse_id: OZON_OWN.id,
        name: OZON_OWN.name,
        product_id,
        present: 9,
        reserved: 2
    });
    return key;
}

/** A Яндекс Маркет cabinet with its own made-up warehouses and one product in the seller's FBS warehouse and in Маркет's own. */
async function yandexSeller(): Promise<string> {
    const key = makeYandexKey();
    await setUpFakeYandex(key, {
        ...FAKE_YANDEX_CABINET,
        offers: [{ offer_id: 'SHIRT', name: 'Рубашка', barcodes: ['4600000007001'] }]
    });
    await setFakeYandexStock(key, {
        warehouse_id: YANDEX_FBS_WAREHOUSE.id,
        offer_id: 'SHIRT',
        stocks: { AVAILABLE: 11, FIT: 14, FREEZE: 3, DEFECT: 2 }
    });
    await setFakeYandexOwnStock(key, {
        campaign_id: FAKE_YANDEX_SHOP_FBY,
        warehouse_id: YANDEX_OWN.id,
        warehouse_name: YANDEX_OWN.name,
        offer_id: 'SHIRT',
        stocks: { AVAILABLE: 40 }
    });
    return key;
}

test('a place of each kind of each marketplace stands in its group, with its marks, and the page fits the phone and stands level at every width', async ({
    ownerPage: page,
    server
}) => {
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', await wildberriesSeller());
    await addOzonAccountThroughApi(page.context(), server, 'Магазин на Ozon', await ozonSeller());
    await addYandexAccountThroughApi(page.context(), server, 'Кабинет на Маркете', await yandexSeller());
    await readStockThroughApi(
        page.context(),
        server,
        (places) =>
            placeRead(places, OWN_WAREHOUSE_WB.name) &&
            placeRead(places, OZON_OWN.name) &&
            placeRead(places, YANDEX_OWN.name) &&
            placeRead(places, OZON_RFBS.name)
    );

    await openScreen(page, '/stock');
    await openAllSections(page);

    const own = page.getByTestId('stock-places-own');
    const seller = page.getByTestId('stock-places-seller');
    for (const name of [OWN_WAREHOUSE_WB.name, OZON_OWN.name, YANDEX_OWN.name]) {
        await expect(
            own.getByTestId('stock-places-card').filter({ hasText: name }),
            `${name} is the marketplace's own`
        ).toHaveCount(1);
    }
    for (const name of ['Seller warehouse', OZON_FBS.name, OZON_RFBS.name, 'Склад DBS']) {
        await expect(
            seller.getByTestId('stock-places-card').filter({ hasText: name }),
            `${name} is the seller's`
        ).not.toHaveCount(0);
    }
    const rfbs = seller.getByTestId('stock-places-card').filter({ hasText: OZON_RFBS.name });
    await expect(rfbs.getByTestId('stock-places-card-seller-delivers')).toHaveText(ruText('stock.card.sellerDelivers'));
    const dbs = seller.getByTestId('stock-places-card').filter({ hasText: 'Склад DBS' });
    await expect(dbs.getByTestId('stock-places-card-seller-delivers')).toHaveText(ruText('stock.card.sellerDelivers'));
    const ownCard = own.getByTestId('stock-places-card').filter({ hasText: OWN_WAREHOUSE_WB.name });
    await expect(ownCard.getByTestId('stock-places-card-facts-available')).toHaveText('12');
    await expect(ownCard.getByTestId('stock-places-card-mark')).toBeVisible();

    await sweepScreen(page, screenOf('/stock'));
    await sweepScreen(page, screenOf('/stock'), { before: openAllSections });
});

test('the table of a place has the columns the place gives, the search narrows it, and a row opens every number beside the list', async ({
    ownerPage: page,
    server,
    requests,
    baseURL
}) => {
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', await wildberriesSeller());
    await readStockThroughApi(page.context(), server, (places) => placeRead(places, OWN_WAREHOUSE_WB.name));
    await openScreen(page, '/stock');

    await openPlace(page, OWN_WAREHOUSE_WB.name);

    const table = page.getByTestId('stock-table-table');
    await expect(table.getByTestId('stock-table-row')).toHaveCount(1);
    await expect(table.getByRole('columnheader')).toHaveText([
        ruText('stock.column.article'),
        ruText('stock.column.product'),
        ruText('stock.column.available'),
        ruText('stock.column.toBuyers'),
        ruText('stock.column.fromBuyers')
    ]);
    await expect(table.getByTestId('stock-table-available')).toHaveText('12');
    await expect(table.getByTestId('stock-table-toBuyers')).toHaveText('3');
    await expect(table.getByTestId('stock-table-fromBuyers')).toHaveText('1');
    await expect(table.getByTestId('stock-table-product-cell-first')).toContainText('Платье красное');

    await openSection(page, 'stock-filter');
    await page.getByTestId('stock-filter-q').fill('NOTHING-LIKE-THIS');
    await page.getByTestId('stock-filter-apply').click();

    await expect(page.getByTestId('stock-empty-filtered')).toContainText('NOTHING-LIKE-THIS');
    expect(new URL(page.url()).searchParams.get('q')).toBe('NOTHING-LIKE-THIS');

    await page.getByTestId('stock-filter-q').fill(BARCODE_RED);
    await page.getByTestId('stock-filter-apply').click();

    await expect(table.getByTestId('stock-table-row')).toHaveCount(1);
    await table.getByTestId('stock-table-link').click();

    const panel = page.getByTestId('stock-details-panel');
    await expect(panel).toBeVisible();
    await expect(page.getByTestId('stock-table-row'), 'the list stays beside the details').toBeVisible();
    await expect(panel).toContainText('Платье красное');
    await expect(panel.getByTestId('stock-details-numbers-toBuyers')).toHaveText('3');
    await expect(panel.getByTestId('stock-details-numbers-fromBuyers')).toHaveText('1');
    expect(new URL(page.url()).searchParams.get('row')).not.toBeNull();

    await page.getByTestId('stock-details-close').click();

    await expect(panel).toHaveCount(0);
    expect(new URL(page.url()).searchParams.get('row')).toBeNull();
    // Rule R3: the page asked only the wyo server.
    expect(requests.outside([baseURL!])).toEqual([]);
});

test('a place’s table and its row’s details fit the phone and stand level at every width', async ({
    ownerPage: page,
    server
}) => {
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', await wildberriesSeller());
    await readStockThroughApi(page.context(), server, (places) => placeRead(places, OWN_WAREHOUSE_WB.name));

    // The table, and then the same page with a row's details open on it: nothing slides sideways, every tap target is 44 px high
    // and wide, and every gap is 16 px.
    await sweepScreen(page, screenOf('/stock'), { before: (opened) => openPlace(opened, OWN_WAREHOUSE_WB.name) });
    await sweepScreen(page, screenOf('/stock'), {
        before: async (opened) => {
            await openPlace(opened, OWN_WAREHOUSE_WB.name);
            await opened.getByTestId('stock-table-card-link').click();
            await expect(opened.getByTestId('stock-details-panel')).toBeVisible();
        }
    });
});

test('a token without «Контент» and «Аналитика» is accepted, and its card says what the page «Остатки» will not show', async ({
    ownerPage: page,
    server
}) => {
    const token = makeToken({ categories: CATEGORY.marketplace | CATEGORY.statistics });
    await addAccountThroughApi(page.context(), server, 'Магазин без контента', token);

    await openScreen(page, '/marketplaces');

    await expect(page.getByTestId('account-note-missing-content')).toHaveText(
        ruText('marketplace.wildberries.note.missing.content')
    );
    await expect(page.getByTestId('account-note-missing-analytics')).toHaveText(
        ruText('marketplace.wildberries.note.missing.analytics')
    );
    await expect(page.getByTestId('account-note-missing-statistics')).toHaveCount(0);
});

test('«Обновить» reads the stock, then waits 5 minutes: a second press, from the page or from another browser, is not answered', async ({
    ownerPage: page,
    server,
    requests
}) => {
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', await wildberriesSeller());
    await openScreen(page, '/stock');
    await expect(page.getByTestId('stock-refresh-reason')).toHaveCount(0);

    await page.getByTestId('stock-refresh').click();

    await expect(page.getByTestId('stock-refresh-answer-saved')).toHaveText(ruText('stock.refresh.started'));
    await expect(page.getByTestId('stock-refresh-reason')).toHaveText(ruText('stock.refresh.wait', { minutes: 5 }));
    await expect(page.getByTestId('stock-refresh')).toBeDisabled();
    await page.getByTestId('stock-refresh').click({ force: true });
    expect(
        requests.all().filter((request) => request.method === 'POST' && request.url.endsWith('/api/v1/stock/refresh')),
        'the page sent one press'
    ).toHaveLength(1);
    const second = await page.context().request.post(`${server.origin}/api/v1/stock/refresh`, { data: {} });
    expect(second.status()).toBe(429);
    expect(((await second.json()) as { error: { code: string } }).error.code).toBe('too_soon');
    // The page reads its list again by itself a few seconds after the press; the card is waited for, not the seconds.
    await openSection(page, 'stock-places-own');
    await expect(page.getByTestId('stock-places-card').filter({ hasText: OWN_WAREHOUSE_WB.name })).toHaveCount(1, {
        timeout: 30_000
    });
});

test('a Wildberries order’s line is named by the catalogue after the stock is read', async ({
    ownerPage: page,
    server
}) => {
    const token = makeToken();
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', token);
    const product = await addFakeWbProduct(token, {
        article: 'DRESS-RED',
        title: 'Платье красное',
        tech_size: '42',
        skus: [BARCODE_RED]
    });
    const number = String(
        await makeFakeOrder(token, {
            article: 'DRESS-RED',
            skus: [BARCODE_RED],
            chrt_id: product.chrt_id,
            nm_id: product.nm_id
        })
    );
    await readOrdersThroughApi(page.context(), server, 1);
    await readStockThroughApi(page.context(), server, () => true);

    await expect(async () => {
        await openScreen(page, '/orders');
        await expect(orderRowOf(page, number).getByTestId('orders-list-product-first')).toContainText(
            'Платье красное',
            { timeout: 2_000 }
        );
    }).toPass({ timeout: 30_000 });
});

test('«По товарам» joins the product found on two marketplaces by its barcode into one row with both places', async ({
    ownerPage: page,
    server
}) => {
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', await wildberriesSeller());
    await addOzonAccountThroughApi(page.context(), server, 'Магазин на Ozon', await ozonSeller());
    await readStockThroughApi(
        page.context(),
        server,
        (places) => placeRead(places, OZON_FBS.name) && placeRead(places, OWN_WAREHOUSE_WB.name)
    );

    await openScreen(page, '/stock');
    await page.getByTestId('stock-view-tab-products').click();

    const table = page.getByTestId('stock-products-table');
    const red = table.getByTestId('stock-products-row').filter({ hasText: BARCODE_RED });
    await expect(red, 'one row for the product of both marketplaces').toHaveCount(1);
    await expect(red.getByTestId('stock-products-place').filter({ hasText: 'Магазин на WB' })).not.toHaveCount(0);
    await expect(red.getByTestId('stock-products-place').filter({ hasText: 'Магазин на Ozon' })).not.toHaveCount(0);
    await expect(table.getByTestId('stock-products-row').filter({ hasText: BARCODE_BLUE })).toHaveCount(1);
    await expect(table.getByTestId('stock-products-row').filter({ hasText: BARCODE_RED })).toHaveCount(1);
    expect(new URL(page.url()).searchParams.get('view')).toBe('products');

    await sweepScreen(page, screenOf('/stock'), {
        before: async (opened) => {
            await opened.getByTestId('stock-view-tab-products').click();
            await expect(opened.getByTestId('stock-products-row')).not.toHaveCount(0);
        }
    });
});

test('each warehouse of a Яндекс Маркет group is its own place, marked with its group', async ({
    ownerPage: page,
    server
}) => {
    const key = makeYandexKey();
    await setUpFakeYandex(key, {
        ...FAKE_YANDEX_CABINET,
        warehouses: [
            {
                id: 401,
                name: 'Склад группы 1',
                models: [{ placement_type: 'FBS', campaign_id: FAKE_YANDEX_SHOP_FBS }],
                campaign_id: FAKE_YANDEX_SHOP_FBS,
                group_id: 77,
                group_name: 'Москва',
                in_paged_list: true
            },
            {
                id: 402,
                name: 'Склад группы 2',
                models: [{ placement_type: 'FBS', campaign_id: FAKE_YANDEX_SHOP_FBS }],
                campaign_id: FAKE_YANDEX_SHOP_FBS,
                group_id: 77,
                group_name: 'Москва',
                in_paged_list: true
            }
        ],
        offers: [{ offer_id: 'SHIRT', name: 'Рубашка', barcodes: ['4600000007001'] }]
    });
    await setFakeYandexStock(key, { warehouse_id: 401, offer_id: 'SHIRT', stocks: { AVAILABLE: 6, FIT: 6 } });
    await addYandexAccountThroughApi(page.context(), server, 'Кабинет с группой', key);
    await readStockThroughApi(page.context(), server, (places) => placeRead(places, 'Склад группы 1'));

    await openScreen(page, '/stock');
    await openSection(page, 'stock-places-seller');

    for (const name of ['Склад группы 1', 'Склад группы 2']) {
        const card = page.getByTestId('stock-places-card').filter({ hasText: name });
        await expect(card).toHaveCount(1);
        await expect(card.getByTestId('stock-places-card-group')).toHaveText(
            ruText('stock.card.group', { name: 'Москва' })
        );
        await expect(card.getByTestId('stock-places-card-group-help-button')).toBeVisible();
        await expect(card.getByTestId('stock-places-card-facts-available')).toHaveText('6');
    }
});

test('on the phone «Остатки» and «Прибыль» are on the bottom strip, every label of the strip is whole and «Маркетплейсы» and «Журнал запросов» wait in «Ещё»', async ({
    ownerPage: page
}) => {
    await page.setViewportSize(PHONE);
    await openScreen(page, '/');

    const strip = page.getByTestId('app-tabstrip');
    await expect(strip.getByTestId('nav-stock-tab')).toBeVisible();
    await expect(strip.getByTestId('nav-profit-tab')).toHaveText('Прибыль');
    await expect(strip.getByTestId('nav-marketplaces-tab')).toHaveCount(0);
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
    await expect(strip.getByTestId('nav-journal-tab')).toHaveCount(0);
    await page.getByTestId('nav-more-tab').click();
    const sheet = page.getByTestId('nav-more-sheet-panel');
    await expect(sheet.getByTestId('nav-journal-more')).toBeVisible();
    await expect(sheet.getByTestId('nav-marketplaces-more')).toHaveText('Маркетплейсы');
    await expect(sheet.getByTestId('nav-stock-more')).toHaveCount(0);
    await expect(sheet.getByTestId('nav-profit-more')).toHaveCount(0);
    await page.keyboard.press('Escape');

    await strip.getByTestId('nav-stock-tab').click();

    await expect(page.getByTestId('stock')).toBeVisible();
    expect(new URL(page.url()).pathname).toBe('/stock');
});

test('a press a little beside the «?» of a folded section’s heading shows the help and does not open the section', async ({
    ownerPage: page,
    server
}) => {
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', makeToken());
    await page.goto('/stock?view=products');
    await expect(page.getByTestId('stock')).toBeVisible();
    const section = page.getByTestId('stock-filter');
    const icon = page.getByTestId('stock-filter-help-button');
    const heading = (await page.getByTestId('stock-filter-heading').boundingBox())!;
    const box = (await icon.boundingBox())!;
    // The heading is 44 px tall and the «?» 14: a finger a few pixels above or below the glyph is still on the «?», never on the heading.
    for (const offset of [-9, 9]) {
        await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2 + offset);
        await expect(
            page.getByTestId('stock-filter-help-tooltip'),
            `a press ${offset} px from the «?» shows its help`
        ).toBeVisible();
        await expect(section).not.toHaveAttribute('open', '');
        await page.keyboard.press('Escape');
        await expect(page.getByTestId('stock-filter-help-tooltip')).toHaveCount(0);
    }
    expect(heading.height, 'the heading is the 44 px row').toBeGreaterThanOrEqual(44);
});

test('two warehouses of the seller at two marketplaces are joined into one real warehouse, and «По товарам» names it with the number wyo counts once', async ({
    ownerPage: page,
    server
}) => {
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', await wildberriesSeller());
    await addOzonAccountThroughApi(page.context(), server, 'Магазин на Ozon', await ozonSeller());
    await readStockThroughApi(
        page.context(),
        server,
        (places) => placeRead(places, OZON_FBS.name) && placeRead(places, 'Seller warehouse')
    );
    await openScreen(page, '/stock');
    await openSection(page, 'stock-real');
    await expect(page.getByTestId('stock-real-none')).toHaveText(ruText('stock.real.none'));

    await page.getByTestId('stock-real-join-open').click();
    const form = page.getByTestId('stock-real-join-form');
    await expect(form).toBeVisible();
    await form.locator('#stock-real-join-form-name-box').fill('Мой склад');
    await form.getByTestId('stock-real-join-form-send').click();

    // Two places are ticked by nobody yet: the wyo server refuses, and the form says which field it is.
    await expect(form.getByTestId('stock-real-join-form-places-error')).toBeVisible();

    const boxes = form.getByTestId('stock-real-join-form-place-box');
    const seller = form
        .getByTestId('stock-real-join-form-place')
        .filter({ hasText: 'Seller warehouse' })
        .getByRole('checkbox');
    const fbs = form.getByTestId('stock-real-join-form-place').filter({ hasText: OZON_FBS.name }).getByRole('checkbox');
    await expect(boxes.first()).toBeVisible();
    await seller.first().check();
    await fbs.first().check();
    await form.getByTestId('stock-real-join-form-send').click();

    const item = page.getByTestId('stock-real-item');
    await expect(item).toHaveCount(1);
    await expect(item.getByTestId('stock-real-item-name')).toHaveText('Мой склад');
    await expect(item.getByTestId('stock-real-item-place')).toHaveCount(2);

    await page.getByTestId('stock-view-tab-products').click();
    const red = page.getByTestId('stock-products-table').getByTestId('stock-products-row').filter({
        hasText: BARCODE_RED
    });
    await expect(red.getByTestId('stock-products-real-line')).toContainText('Мой склад');
    await expect(red.getByTestId('stock-products-real-line')).toContainText('30');
});
