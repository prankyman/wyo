import { readFileSync } from 'node:fs';
import { expect, test } from '../fixtures/test.js';
import { addAccountThroughApi, addOzonAccountThroughApi, addYandexAccountThroughApi } from '../helpers/accounts.js';
import { openScreen } from '../helpers/open-screen.js';
import { PHONE } from '../helpers/phone.js';
import { dayFromToday, readCatalogueThroughApi, readSalesListThroughApi } from '../helpers/profit.js';
import { sweepScreen } from '../helpers/sweep.js';
import type { Page } from '@playwright/test';
import type { IWyoServer } from '../support/wyo-server.js';
import { addFakeWbProduct, makeToken, returnFakeSale, sellFakeProduct } from '../support/fake-wildberries.js';
import { hoursFromNow, makeFakeOzonPosting, makeOzonKey, setUpFakeOzon } from '../support/fake-ozon.js';
import {
    deliverFakeYandexOrder,
    FAKE_YANDEX_CABINET,
    FAKE_YANDEX_SHOP_FBS,
    makeFakeYandexOrder,
    makeYandexKey,
    setUpFakeYandex
} from '../support/fake-yandex.js';
import { screenOf } from '../support/screens.js';
import { ruText } from '../support/texts.js';

/**
 * «Прибыль» (`/profit`) and the card of «Обзор»: the sales the wyo server read from the fake Wildberries go the whole way to the
 * page — the numbers of the period, a cost price typed or loaded from a file and the profit that follows from it, a product with no
 * cost price and the words that say why, every record with a return among them, the card of «Обзор». What each state of a card, a
 * table, a form and the page says is proved by their unit tests; here the numbers are the real ones, from the fake through the real wyo
 * server. «Обновить продажи» is answered once in 5 minutes per wyo server, so every test runs on a wyo server of its own.
 */
test.use({ serverKind: 'own' });

const BARCODE_RED = '4600000091001';
const BARCODE_BLUE = '4600000091002';
const RED = { article: 'DRESS-RED', barcode: BARCODE_RED, tech_size: '42' } as const;
const BLUE = { article: 'DRESS-BLUE', barcode: BARCODE_BLUE, tech_size: '44' } as const;

/**
 * A Wildberries seller whose sales list holds: two units of the red dress (1 000 ₽ each, 800 ₽ payable each), one of them returned,
 * and one blue dress (500 ₽, 400 ₽ payable). Read by the wyo server: 4 records. Net: the red dress 1 unit-sale's worth, 800 ₽ payout; both
 * products 1 500 ₽ of revenue and 1 200 ₽ of payout; 3 units sold, 1 returned.
 */
async function sellDresses(page: Page, server: IWyoServer, { catalogue = false } = {}): Promise<void> {
    const token = makeToken();
    if (catalogue) {
        // The catalogue holds the products the marketplace lists: the cost-price file is written from it, not from the sales.
        await addFakeWbProduct(token, {
            article: RED.article,
            title: 'Платье красное',
            tech_size: '42',
            skus: [BARCODE_RED]
        });
        await addFakeWbProduct(token, {
            article: BLUE.article,
            title: 'Платье синее',
            tech_size: '44',
            skus: [BARCODE_BLUE]
        });
    }
    await addAccountThroughApi(page.context(), server, 'Магазин платьев', token);
    const first = await sellFakeProduct(token, {
        ...RED,
        price_with_disc: 100000,
        finished_price: 95000,
        for_pay: 80000
    });
    await sellFakeProduct(token, { ...RED, price_with_disc: 100000, finished_price: 95000, for_pay: 80000 });
    await sellFakeProduct(token, { ...BLUE, price_with_disc: 50000, finished_price: 48000, for_pay: 40000 });
    await returnFakeSale(token, first);
    if (catalogue) await readCatalogueThroughApi(page.context(), server, 2);
    await readSalesListThroughApi(page.context(), server, 4);
}

/** The row of the product named by its id in the table of «По товарам». */
const productRow = (page: Page, barcode: string) =>
    page.getByTestId('profit-products-table').locator(`[data-row-id="b:${barcode}"]`);

/** Types a cost price into the open details of a product and sends it; resolves once the wyo server answered. */
async function keepCostPrice(page: Page, price: string, from?: string): Promise<void> {
    await page.getByTestId('profit-details-product-cost-price').fill(price);
    if (from !== undefined) await page.getByTestId('profit-details-product-cost-from').fill(from);
    await page.getByTestId('profit-details-product-cost-send').click();
    await expect(page.getByTestId('profit-details-product-cost-answer-saved')).toHaveText(
        ruText('costPrice.form.saved')
    );
}

test('the sales of Wildberries are counted on «По маркетплейсам» and say, in the profit’s place, that no cost price is typed yet', async ({
    ownerPage: page,
    server
}) => {
    await sellDresses(page, server);

    await openScreen(page, '/profit');

    const card = page.getByTestId('profit-marketplace-wildberries');
    await expect(card.getByTestId('profit-marketplace-wildberries-facts-sold')).toHaveText('3');
    await expect(card.getByTestId('profit-marketplace-wildberries-facts-returned')).toHaveText('1');
    await expect(card.getByTestId('profit-marketplace-wildberries-facts-revenue')).toContainText('1 500,00');
    await expect(card.getByTestId('profit-marketplace-wildberries-facts-payout')).toContainText('1 200,00');
    await expect(card.getByTestId('profit-marketplace-wildberries-facts-profit')).toHaveCount(0);
    await expect(card.getByTestId('profit-marketplace-wildberries-not-counted-withoutCost')).toContainText(
        'у 2 проданных товаров нет себестоимости'
    );
    await expect(page.getByTestId('profit-business-not-counted-withoutCost')).toBeVisible();
    // The preliminary mark with its «?» stands on the card: the sales are the quick list, not the finished report.
    await expect(card.getByTestId('profit-marketplace-wildberries-preliminary')).toHaveText(
        ruText('profit.preliminary')
    );
    await card.getByTestId('profit-marketplace-wildberries-preliminary-help-button').click();
    await expect(page.getByTestId('profit-marketplace-wildberries-preliminary-help-tooltip')).toContainText(
        'прибыль здесь может быть больше настоящей'
    );
});

test('the sales of all three marketplaces are counted, each on its own card, and the business card holds their sum', async ({
    ownerPage: page,
    server
}) => {
    const wildberries = makeToken();
    await addAccountThroughApi(page.context(), server, 'Магазин на WB', wildberries);
    await sellFakeProduct(wildberries, { ...RED, price_with_disc: 100000, finished_price: 95000, for_pay: 80000 });

    const ozon = makeOzonKey();
    await setUpFakeOzon(ozon.apiKey, {
        client_id: ozon.clientId,
        seller_name: 'ООО «Тестовый продавец»',
        expires_at: hoursFromNow(60 * 24),
        roles: [{ name: 'Admin', methods: [] }],
        warehouses: [{ id: 1001, name: 'Склад FBS' }],
        products: [{ sku: 2001, offer_id: 'SHIRT-OZ', name: 'Рубашка', barcodes: ['4600000092001'] }]
    });
    await makeFakeOzonPosting(ozon.apiKey, {
        posting_number: '9001-0001-1',
        order_number: '9001-0001',
        warehouse_id: 1001,
        status: 'delivered',
        in_process_at: hoursFromNow(-3),
        shipment_date: hoursFromNow(-1),
        products: [{ sku: 2001, offer_id: 'SHIRT-OZ', name: 'Рубашка', quantity: 1 }],
        finance: [{ sku: 2001, price: '1200.00', commission: '240.00', payout: '960.00', currency: 'RUB' }]
    });
    await addOzonAccountThroughApi(page.context(), server, 'Кабинет Ozon', ozon);

    const yandex = makeYandexKey();
    await setUpFakeYandex(yandex, {
        ...FAKE_YANDEX_CABINET,
        offers: [{ offer_id: 'SOCKS-YM', name: 'Носки', barcodes: ['4600000093001'] }]
    });
    await makeFakeYandexOrder(yandex, {
        order_id: 880001,
        campaign_id: FAKE_YANDEX_SHOP_FBS,
        items: [{ offer_id: 'SOCKS-YM', offer_name: 'Носки', count: 1 }]
    });
    await deliverFakeYandexOrder(yandex, {
        order_id: 880001,
        prices: [{ offer_id: 'SOCKS-YM', buyer: '1500.00', cashback: '0', marketplace: '0' }],
        fees: [{ type: 'FEE', actual: '150.00' }]
    });
    await addYandexAccountThroughApi(page.context(), server, 'Кабинет Маркета', yandex);
    await readSalesListThroughApi(page.context(), server, 3);

    await openScreen(page, '/profit');

    // Each card: one unit sold; the revenue and the payout the marketplace gave (Яндекс Маркет: the payout is the revenue less its fee).
    const cards: [string, string, string][] = [
        ['wildberries', '1 000,00', '800,00'],
        ['ozon', '1 200,00', '960,00'],
        ['yandex', '1 500,00', '1 350,00']
    ];
    for (const [code, revenue, payout] of cards) {
        const card = page.getByTestId(`profit-marketplace-${code}`);
        await expect(card.getByTestId(`profit-marketplace-${code}-facts-sold`)).toHaveText('1');
        await expect(card.getByTestId(`profit-marketplace-${code}-facts-revenue`)).toContainText(revenue);
        await expect(card.getByTestId(`profit-marketplace-${code}-facts-payout`)).toContainText(payout);
    }
    await expect(page.getByTestId('profit-business-facts-sold')).toHaveText('3');
    await expect(page.getByTestId('profit-business-facts-revenue')).toContainText('3 700,00');
    await expect(page.getByTestId('profit-business-facts-payout')).toContainText('3 110,00');
});

test('the link under «Прибыль не посчитана» opens the products without a cost price, and a price typed in a row’s details makes the profit appear', async ({
    ownerPage: page,
    server
}) => {
    await sellDresses(page, server);
    await openScreen(page, '/profit');

    await page.getByTestId('profit-marketplace-wildberries-not-counted-products-link').click();

    await expect(page).toHaveURL(/\/profit\?tab=products&filter=withoutCost$/);
    await expect(page.getByTestId('profit-products-row')).toHaveCount(2);
    const red = productRow(page, BARCODE_RED);
    await expect(red.getByTestId('profit-products-nc-none')).toHaveText(ruText('profit.notCounted.none'));
    await expect(red.getByTestId('profit-products-sold')).toHaveText('2');
    await expect(red.getByTestId('profit-products-returned')).toHaveText('1');

    await red.getByTestId('profit-products-link').click();
    await expect(page.getByTestId('profit-details-panel')).toBeVisible();
    await keepCostPrice(page, '300');

    // The red dress now has a price, so «Без себестоимости» no longer lists it, and the details stay open with the stored price.
    await expect(page.getByTestId('profit-products-row')).toHaveCount(1);
    await expect(page.getByTestId('profit-details-product-history-entry')).toHaveCount(1);
    await expect(page.getByTestId('profit-details-product-history-price')).toContainText('300,00');
    // 2 sold, 1 returned: one unit net, 800 ₽ payable, 300 ₽ cost, so the profit is 500 ₽.
    await page.goto('/profit?tab=products');
    await expect(red.getByTestId('profit-products-profit')).toContainText('500,00');
    await expect(red.getByTestId('profit-products-cost')).toContainText('300,00');
    // The blue dress still has none: «Без себестоимости» keeps listing it, and only it.
    await page.goto('/profit?tab=products&filter=withoutCost');
    await expect(page.getByTestId('profit-products-row')).toHaveCount(1);
    await expect(productRow(page, BARCODE_BLUE)).toBeVisible();
});

test('a price from a later day changes nothing until its day comes, and a price from today changes the profit of the sales of today', async ({
    ownerPage: page,
    server
}) => {
    await sellDresses(page, server);
    await page.goto(`/profit?tab=products&row=${encodeURIComponent(`b:${BARCODE_RED}`)}`);
    await expect(page.getByTestId('profit-details-panel')).toBeVisible();
    await keepCostPrice(page, '300');
    const red = productRow(page, BARCODE_RED);
    await expect(red.getByTestId('profit-products-profit')).toContainText('500,00');

    await keepCostPrice(page, '500', dayFromToday(1));
    // The first price counts for every day before the second begins: the sales of today are still counted at 300 ₽.
    await expect(red.getByTestId('profit-products-profit')).toContainText('500,00');
    await expect(page.getByTestId('profit-details-product-history-entry')).toHaveCount(2);

    await keepCostPrice(page, '500', dayFromToday(0));
    // Now 500 ₽ counts from today: 2 sold, 1 returned, one unit net, so 800 − 500 = 300 ₽.
    await expect(red.getByTestId('profit-products-profit')).toContainText('300,00');
});

test('every record of the period is listed newest first with its kind, the return among them, and a row opens every amount of it', async ({
    ownerPage: page,
    server
}) => {
    await sellDresses(page, server);

    await openScreen(page, '/profit');
    await page.getByTestId('profit-tab-tab-sales').click();

    await expect(page.getByTestId('profit-sales-row')).toHaveCount(4);
    await expect(page.getByTestId('profit-sales-kind').filter({ hasText: ruText('sales.kind.sale') })).toHaveCount(3);
    await expect(page.getByTestId('profit-sales-kind').filter({ hasText: ruText('sales.kind.return') })).toHaveCount(1);
    const back = page.getByTestId('profit-sales-row').filter({ hasText: ruText('sales.kind.return') });
    await back.getByTestId('profit-sales-link').click();
    const panel = page.getByTestId('profit-details-panel');
    await expect(panel.getByTestId('profit-details-sale-kind')).toHaveText(ruText('sales.kind.return'));
    await expect(panel.getByTestId('profit-details-sale-facts-article')).toHaveText('DRESS-RED');
    await expect(panel.getByTestId('profit-details-sale-facts-payout')).toContainText('800,00');
    await expect(panel.getByTestId('profit-details-sale-no-order')).toBeVisible();
    // The search narrows the list to the blue dress.
    await page.getByTestId('profit-details-close').click();
    await page.getByTestId('profit-filter-heading').click();
    await page.getByTestId('profit-filter-q').fill('BLUE');
    await page.getByTestId('profit-filter-apply').click();
    await expect(page.getByTestId('profit-sales-row')).toHaveCount(1);
});

test('«Обзор» shows the card of the last 30 days, says why the profit is not counted, and counts it once every product has a cost price', async ({
    ownerPage: page,
    server
}) => {
    await sellDresses(page, server);

    await openScreen(page, '/');

    const card = page.getByTestId('overview-sales');
    await expect(card.getByTestId('overview-sales-facts-sold')).toHaveText('3');
    await expect(card.getByTestId('overview-sales-facts-revenue')).toContainText('1 500,00');
    await expect(card.getByTestId('overview-sales-nc-withoutCost')).toBeVisible();
    await expect(card.getByTestId('overview-sales-preliminary')).toHaveText(ruText('profit.preliminary'));
    await card.getByTestId('overview-sales-nc-fix').click();
    await expect(page).toHaveURL(/\/profit\?tab=products&filter=withoutCost$/);

    for (const [barcode, price] of [
        [BARCODE_RED, '300'],
        [BARCODE_BLUE, '200']
    ] as const) {
        await productRow(page, barcode).getByTestId('profit-products-link').click();
        await keepCostPrice(page, price);
        await page.getByTestId('profit-details-close').click();
    }
    await openScreen(page, '/');

    // 1 200 ₽ payable − 300 ₽ (the red dress, net one unit) − 200 ₽ (the blue dress) = 700 ₽.
    await expect(page.getByTestId('overview-sales-facts-profit')).toContainText('700,00');
    await page.getByTestId('overview-sales-open').click();
    await expect(page).toHaveURL(/\/profit$/);
    await expect(page.getByTestId('profit-business-facts-profit')).toContainText('700,00');
});

test('the cost-price file: the table is downloaded, filled, loaded, and the line the wyo server refused is told with its reason', async ({
    ownerPage: page,
    server
}) => {
    await sellDresses(page, server, { catalogue: true });
    await page.goto('/profit?tab=products&filter=all');
    await expect(page.getByTestId('profit-products-row')).toHaveCount(2);
    await expect(page.getByTestId('cost-file')).not.toHaveAttribute('open', '');
    await page.getByTestId('cost-file-heading').click();

    const [download] = await Promise.all([
        page.waitForEvent('download'),
        page.getByTestId('cost-file-download-csv').click()
    ]);
    const table = readFileSync((await download.path())!, 'utf8').replace(/^\uFEFF/, '');
    const lines = table.trim().split(/\r?\n/);
    expect(lines[0]).toBe(
        [
            'Артикул',
            'Название',
            'Штрихкоды',
            'Маркетплейсы',
            'Текущая себестоимость, ₽',
            'Себестоимость, ₽',
            'Действует с'
        ].join(';')
    );
    expect(lines).toHaveLength(3);

    // The owner fills the red dress's price, makes a mistake in the blue dress's and adds a line for a product that does not exist.
    const cells = (line: string) => line.split(';');
    const filled = lines.slice(1).map((line) => {
        const row = cells(line);
        if (row[0] === 'DRESS-RED') row[5] = '350,50';
        if (row[0] === 'DRESS-BLUE') row[5] = 'много';
        return row.join(';');
    });
    const file = [lines[0], ...filled, 'NO-SUCH-PRODUCT;;;;;10;'].join('\n');
    await page.getByTestId('cost-file-picker').setInputFiles({
        name: 'cost-prices.csv',
        mimeType: 'text/csv',
        buffer: Buffer.from(file, 'utf8')
    });
    await page.getByTestId('cost-file-load').click();

    await expect(page.getByTestId('cost-file-saved')).toContainText('Сохранено строк: 1');
    const refused = page.getByTestId('cost-file-refused-line');
    await expect(refused).toHaveCount(2);
    await expect(refused.filter({ hasText: `штрихкод ${BARCODE_BLUE}` })).toContainText(
        ruText('costPrice.row.notNumber')
    );
    await expect(refused.filter({ hasText: 'артикул NO-SUCH-PRODUCT' })).toContainText(
        ruText('costPrice.row.notFound')
    );
    await expect(refused.first()).toContainText('Строка ');
    // The red dress has its price now: 2 sold, 1 returned, one unit net at 350,50 ₽, so 800 − 350,50 = 449,50 ₽.
    await expect(productRow(page, BARCODE_RED).getByTestId('profit-products-profit')).toContainText('449,50');
    await expect(productRow(page, BARCODE_BLUE).getByTestId('profit-products-nc-none')).toBeVisible();
});

test('«Прибыль» fits the phone and stands level at wider sizes', async ({ ownerPage: page, server }) => {
    await sellDresses(page, server);

    await sweepScreen(page, screenOf('/profit'));
});

test('on the phone «Прибыль» is the third tab of the bottom strip, and «Маркетплейсы» waits in «Ещё» and opens from there', async ({
    ownerPage: page
}) => {
    await page.setViewportSize(PHONE);
    await openScreen(page, '/');

    const strip = page.getByTestId('app-tabstrip');
    const labels = await strip.getByTestId('nav-tab-label').allTextContents();
    expect(labels[2]).toBe('Прибыль');
    await expect(strip.getByTestId('nav-marketplaces-tab')).toHaveCount(0);
    await page.getByTestId('nav-more-tab').click();
    await page.getByTestId('nav-marketplaces-more').click();
    await expect(page.getByTestId('marketplaces-loaded')).toBeVisible();

    await strip.getByTestId('nav-profit-tab').click();
    await expect(page.getByTestId('profit')).toBeVisible();
    expect(new URL(page.url()).pathname).toBe('/profit');
});
