import { readFileSync } from 'node:fs';
import { expect, test } from '../fixtures/test.js';
import {
    addAccountThroughApi,
    addOzonAccountThroughApi,
    addYandexAccountThroughApi,
    readAdvertisingNow,
    readMoneyNow
} from '../helpers/accounts.js';
import { openScreen } from '../helpers/open-screen.js';
import { openAllSections, openSection } from '../helpers/sections.js';
import { PHONE } from '../helpers/phone.js';
import { dayFromToday, readCatalogueThroughApi, readSalesListThroughApi } from '../helpers/profit.js';
import { sweepScreen } from '../helpers/sweep.js';
import type { Page } from '@playwright/test';
import type { IWyoServer } from '../support/wyo-server.js';
import {
    addFakeWbProduct,
    makeToken,
    returnFakeSale,
    runFakeAdvertising,
    sellFakeProduct
} from '../support/fake-wildberries.js';
import {
    hoursFromNow,
    makeFakeOzonPosting,
    makeOzonKey,
    setUpFakeOzon,
    settleFakeOzonPosting,
    shiftFakeOzonBalance
} from '../support/fake-ozon.js';
import {
    deliverFakeYandexOrder,
    FAKE_YANDEX_CABINET,
    FAKE_YANDEX_SHOP_FBS,
    makeFakeYandexOrder,
    makeYandexKey,
    setUpFakeYandex,
    settleFakeYandexOrder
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
    // On a computer «Обзор» lays its cards three across: no figure of the card runs past the card's border.
    const outside = await card.evaluate((section) => {
        const edge = section.getBoundingClientRect().right;
        return [...section.querySelectorAll('*')]
            .filter((element) => element.getBoundingClientRect().right > edge + 0.5)
            .map(
                (element) =>
                    `${element.textContent?.trim()} ends ${element.getBoundingClientRect().right - edge} px past the card`
            );
    });
    expect(outside, 'what runs past the border of «Продажи за 30 дней»').toEqual([]);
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

/**
 * An Ozon seller with two delivered postings of one shirt each (1 200 ₽, commission 240 ₽, payout 960 ₽ in the list of sales), of which
 * `settled` are put into the accruals of the day (`settleFakeOzonPosting`): the fake gives each the sale, the commission, a delivery of
 * 60 ₽, an item fee of 15 ₽ and one fee of 100 ₽ that belongs to no product. Returns the key.
 */
async function sellShirts(
    page: Page,
    server: IWyoServer,
    settled: string[],
    { catalogue = false } = {}
): Promise<string> {
    const ozon = makeOzonKey();
    await setUpFakeOzon(ozon.apiKey, {
        client_id: ozon.clientId,
        seller_name: 'ООО «Тестовый продавец»',
        expires_at: hoursFromNow(60 * 24),
        roles: [{ name: 'Admin', methods: [] }],
        warehouses: [{ id: 1001, name: 'Склад FBS' }],
        products: [{ sku: 2001, offer_id: 'SHIRT-OZ', name: 'Рубашка', barcodes: ['4600000092001'] }]
    });
    for (const number of ['9001-0001-1', '9001-0002-1']) {
        await makeFakeOzonPosting(ozon.apiKey, {
            posting_number: number,
            order_number: number.slice(0, 9),
            warehouse_id: 1001,
            status: 'delivered',
            in_process_at: hoursFromNow(-3),
            shipment_date: hoursFromNow(-1),
            products: [{ sku: 2001, offer_id: 'SHIRT-OZ', name: 'Рубашка', quantity: 1 }],
            finance: [{ sku: 2001, price: '1200.00', commission: '240.00', payout: '960.00', currency: 'RUB' }]
        });
    }
    await addOzonAccountThroughApi(page.context(), server, 'Кабинет Ozon', ozon);
    // The catalogue names the shirt by its barcode, so a charge of the shirt finds the shirt the sales were counted for.
    if (catalogue) await readCatalogueThroughApi(page.context(), server, 1);
    await readSalesListThroughApi(page.context(), server, 2);
    for (const number of settled) await settleFakeOzonPosting(ozon.apiKey, number);
    await readMoneyNow(page.context(), server);
    return ozon.apiKey;
}

test('the accruals of Ozon make the sums final, split what the marketplace kept by its own kinds and show the charge beyond the payout, in no product', async ({
    ownerPage: page,
    server
}) => {
    await sellShirts(page, server, ['9001-0001-1', '9001-0002-1']);

    await openScreen(page, '/profit');

    const card = page.getByTestId('profit-marketplace-ozon');
    // Both postings are in the accruals: the card is final, and so is the note above the cards.
    await expect(card.getByTestId('profit-marketplace-ozon-final')).toHaveText(ruText('profit.final'));
    await expect(card.getByTestId('profit-marketplace-ozon-preliminary')).toHaveCount(0);
    await expect(page.getByTestId('profit-stage-final')).toBeVisible();
    // Each posting: 1 200 ₽ of revenue, 240 ₽ commission and 60 ₽ delivery kept inside the payout, 900 ₽ paid.
    await expect(card.getByTestId('profit-marketplace-ozon-facts-revenue')).toContainText('2 400,00');
    await expect(card.getByTestId('profit-marketplace-ozon-facts-payout')).toContainText('1 800,00');
    const inside = card.getByTestId('profit-marketplace-ozon-facts-charges-breakdown');
    await expect(inside.getByTestId('profit-marketplace-ozon-facts-charges-breakdown-commission-amount')).toContainText(
        '480,00'
    );
    await expect(inside.getByTestId('profit-marketplace-ozon-facts-charges-breakdown-delivery-amount')).toContainText(
        '120,00'
    );
    await expect(inside.getByTestId('profit-marketplace-ozon-facts-charges-breakdown-total-amount')).toContainText(
        '600,00'
    );
    // The group opens on the kinds in Ozon's own words, and its «?» says what the group is.
    await inside.getByTestId('profit-marketplace-ozon-facts-charges-breakdown-delivery-heading').click();
    await expect(
        inside.locator(
            '[data-test^="profit-marketplace-ozon-facts-charges-breakdown-delivery-kinds-"][data-test$="-amount"]'
        )
    ).toHaveCount(1);
    // Beyond the payout: the item fee of each shirt (15 ₽) and the fee that belongs to no product (100 ₽ each), 230 ₽ in all.
    const beyond = card.getByTestId('profit-marketplace-ozon-facts-beyond-breakdown');
    await expect(beyond.getByTestId('profit-marketplace-ozon-facts-beyond-breakdown-total-amount')).toContainText(
        '230,00'
    );
    await expect(
        beyond.getByTestId('profit-marketplace-ozon-facts-beyond-breakdown-without-product-amount')
    ).toContainText('200,00');
});

test('«Отчёты маркетплейса» lists Ozon’s months with the balance and its days counted in them, closed until it is opened, and, when the fake’s balance is moved, the month that does not agree', async ({
    ownerPage: page,
    server
}) => {
    const apiKey = await sellShirts(page, server, ['9001-0001-1', '9001-0002-1']);

    await openScreen(page, '/profit');

    const section = page.getByTestId('profit-documents');
    await expect(section, 'the section is closed until it is opened').not.toHaveAttribute('open', '');
    await openSection(page, 'profit-documents');
    const account = section.locator('[data-test^="profit-documents-"][data-test$="-name"]');
    await expect(account).toContainText('Кабинет Ozon');
    // Ozon's days stand as their months: every day read lies inside a month whose balance was read (the last month and this one),
    // so no day is listed apart; the day both postings were settled is this month's, whose balance agrees with its days.
    await expect(section.locator('[data-test$="-periods-table"]')).toBeVisible();
    await expect(section.locator('[data-test$="-documents-table"]')).toHaveCount(0);
    await expect(section.locator('[data-test$="-periods-table"] [data-test$="-mark-badge"]').first()).toHaveText(
        ruText('profit.control.agrees')
    );

    // Ozon's balance of the month now disagrees with the days by 10 ₽: the mark says so, and says by how much.
    await shiftFakeOzonBalance(apiKey, '10.00');
    await readMoneyNow(page.context(), server);
    await page.reload();
    await openSection(page, 'profit-documents');
    await expect(section.locator('[data-test$="-periods-table"] [data-test$="-mark-badge"]').first()).toContainText(
        'Не сходится на 10'
    );
});

test('a day Ozon has not settled yet leaves the card partly preliminary, and the note above the cards says so', async ({
    ownerPage: page,
    server
}) => {
    await sellShirts(page, server, ['9001-0001-1']);

    await openScreen(page, '/profit');

    const card = page.getByTestId('profit-marketplace-ozon');
    await expect(card.getByTestId('profit-marketplace-ozon-partly')).toHaveText(ruText('profit.partly'));
    await expect(card.getByTestId('profit-marketplace-ozon-final')).toHaveCount(0);
    await expect(page.getByTestId('profit-stage-partly')).toBeVisible();
    // The list of records names the stage of each: one final, one still preliminary.
    await page.getByTestId('profit-tab-tab-sales').click();
    await expect(page.getByTestId('profit-sales-row')).toHaveCount(2);
    await expect(
        page
            .getByTestId('profit-sales-table')
            .getByTestId('profit-sales-stage-badge')
            .filter({ hasText: ruText('sales.stage.final.label') })
    ).toHaveCount(1);
    await expect(
        page
            .getByTestId('profit-sales-table')
            .getByTestId('profit-sales-stage-badge')
            .filter({ hasText: ruText('sales.stage.preliminary.label') })
    ).toHaveCount(1);
});

test('a charge of a product beyond the payout is in the details of its row, and the profit is the payout less it and the cost price', async ({
    ownerPage: page,
    server
}) => {
    await sellShirts(page, server, ['9001-0001-1', '9001-0002-1'], { catalogue: true });
    await page.goto('/profit?tab=products&row=b%3A4600000092001');
    await expect(page.getByTestId('profit-details-panel')).toBeVisible();
    await keepCostPrice(page, '300');

    // 1 800 ₽ paid, less the item fees of the shirt (2 × 15 ₽) beyond the payout (the 2 × 100 ₽ of the fee of no product are not
    // the shirt's), less 2 × 300 ₽ of cost: 1 800 − 30 − 600 = 1 170 ₽.
    const row = page.getByTestId('profit-products-table').locator('[data-row-id="b:4600000092001"]');
    await expect(row.getByTestId('profit-products-profit')).toContainText('1 170,00');
    await expect(page.getByTestId('profit-details-product-ozon-beyond-breakdown-total-amount')).toContainText('30,00');
    // The business card also takes the 200 ₽ that no product holds: 1 170 − 200 = 970 ₽.
    await openScreen(page, '/profit');
    await expect(page.getByTestId('profit-business-facts-profit')).toContainText('970,00');
});

test('a Yandex Market key without the financial level is accepted, its sums stay preliminary and the page and the card say what to add', async ({
    ownerPage: page,
    server
}) => {
    const yandex = makeYandexKey();
    await setUpFakeYandex(yandex, {
        ...FAKE_YANDEX_CABINET,
        scopes: ['INVENTORY_AND_ORDER_PROCESSING'],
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
    await settleFakeYandexOrder(yandex, 880001);
    const added = await addYandexAccountThroughApi(page.context(), server, 'Кабинет Маркета', yandex);
    await readSalesListThroughApi(page.context(), server, 1);
    await readMoneyNow(page.context(), server);

    await openScreen(page, '/profit');

    await expect(page.getByTestId('profit-marketplace-yandex-preliminary')).toHaveText(ruText('profit.preliminary'));
    await expect(page.getByTestId('profit-marketplace-yandex-final')).toHaveCount(0);
    await expect(page.getByTestId(`profit-note-missing-${added.id}`)).toContainText(
        'Просмотр финансовой информации и отчётности'
    );
    await openScreen(page, '/marketplaces');
    await expect(page.getByTestId('account-note-missing-finance')).toHaveText(
        ruText('marketplace.yandex.note.missing.finance')
    );
    await expect(page.getByTestId('account-facts-money')).toHaveText(ruText('accounts.fact.money.value.partial'));
});

test('the card of an account says that the financial reports are read, and when', async ({
    ownerPage: page,
    server
}) => {
    await sellShirts(page, server, ['9001-0001-1']);

    await openScreen(page, '/marketplaces');

    const line = page.getByTestId('account-facts-money');
    await expect(line).toContainText('Читаются раз в сутки, последний раз');
});

/**
 * A Wildberries seller whose red dress (card 777001) sold once (1 000 ₽, 800 ₽ payable) and was advertised yesterday by the
 * campaign «Осенние платья»: Wildberries charged it 400 ₽, 100 ₽ of them from the bonuses, and tied 200,10 ₽ of it to the dress.
 */
async function advertiseDress(page: Page, server: IWyoServer): Promise<void> {
    const token = makeToken();
    const card = await addFakeWbProduct(token, {
        article: RED.article,
        title: 'Платье красное',
        tech_size: '42',
        skus: [BARCODE_RED]
    });
    await addAccountThroughApi(page.context(), server, 'Магазин платьев', token);
    await readCatalogueThroughApi(page.context(), server, 1);
    await sellFakeProduct(token, {
        ...RED,
        nm_id: card.nm_id,
        price_with_disc: 100000,
        finished_price: 95000,
        for_pay: 80000
    });
    await readSalesListThroughApi(page.context(), server, 1);
    await runFakeAdvertising(token, { day: dayFromToday(-1), name: 'Осенние платья', nm_id: card.nm_id });
    await readAdvertisingNow(page.context(), server);
}

test('«Реклама» of Wildberries is counted once on «По маркетплейсам», with its campaign, and the part tied to a product is on its row in «По товарам», at every width', async ({
    ownerPage: page,
    server
}) => {
    // One reading of the advertising asks Wildberries' statistics twice, for the recent days and for the history, and Wildberries
    // takes one such request in 20 seconds (`fullstats`, 3 a minute): the set-up alone takes over 20 seconds.
    test.setTimeout(60_000);
    await advertiseDress(page, server);

    // «По маркетплейсам»: the 400 ₽ charged, of which 199,90 ₽ is no product's and 100 ₽ was paid with the bonuses; the business
    // card holds the same, counted once.
    await openScreen(page, '/profit');
    const facts = 'profit-marketplace-wildberries-facts';
    await expect(page.getByTestId(`${facts}-advertising`)).toContainText('400,00');
    await expect(page.getByTestId(`${facts}-advertisingWithoutProduct`)).toContainText('199,90');
    await expect(page.getByTestId(`${facts}-advertisingBonus`)).toContainText('100,00');
    await expect(page.getByTestId(`${facts}-advertisingCabinet`)).toHaveCount(0);
    await expect(page.getByTestId('profit-business-facts-advertising')).toContainText('400,00');

    // «Рекламные кампании», closed until it is opened: the campaign with what was charged, the bonuses and the dress's part.
    await expect(page.getByTestId('profit-campaigns-table')).toBeHidden();
    await openSection(page, 'profit-campaigns');
    const campaign = page.getByTestId('profit-campaigns-table').locator('tbody tr');
    await expect(campaign).toHaveCount(1);
    await expect(campaign.getByTestId('profit-campaigns-campaign')).toContainText('Осенние платья');
    await expect(campaign.getByTestId('profit-campaigns-billed')).toContainText('400,00');
    await expect(campaign.getByTestId('profit-campaigns-bonus')).toContainText('100,00');
    await expect(campaign.getByTestId('profit-campaigns-attributed')).toContainText('200,10');

    // «По товарам»: the dress's row carries the 200,10 ₽ tied to it, and its details name the campaign.
    await page.getByTestId('profit-tab-tab-products').click();
    const red = productRow(page, BARCODE_RED);
    await expect(red.getByTestId('profit-products-advertising')).toContainText('200,10');
    await red.getByTestId('profit-products-link').click();
    await expect(page.getByTestId('profit-details-product-wildberries-advertising')).toContainText('200,10');
    await openSection(page, 'profit-details-product-campaigns');
    const own = page.getByTestId('profit-details-product-campaigns-table').locator('tbody tr');
    await expect(own).toHaveCount(1);
    await expect(own.getByTestId('profit-details-product-campaigns-campaign')).toContainText('Осенние платья');
    await expect(own.getByTestId('profit-details-product-campaigns-attributed')).toContainText('200,10');

    // Both tabs with «Реклама» and the campaigns open fit the phone and stand level at the wider widths.
    await sweepScreen(page, screenOf('/profit'), { before: openAllSections });
    await sweepScreen(
        page,
        { ...screenOf('/profit'), route: `/profit?tab=products&row=${encodeURIComponent(`b:${BARCODE_RED}`)}` },
        // The open details make the page behind them inert: only their own section is opened.
        { before: (opened) => openSection(opened, 'profit-details-product-campaigns') }
    );
});

test('«Рекламные кампании» and «Реклама этого товара» show the shows, clicks, CTR, orders from advertising and ДРР that Wildberries gave, and the share of advertising in the revenue', async ({
    ownerPage: page,
    server
}) => {
    // The same set-up as the test above: one reading of the advertising asks Wildberries' statistics twice, 20 seconds apart.
    test.setTimeout(60_000);
    await advertiseDress(page, server);

    // The fake's campaign has two rows of the dress that Wildberries ties to it directly: the search row (260 shows, 12 clicks,
    // 5 additions to the cart, 1 order for 1 299 ₽) and the recommendations row (40 shows, 3 clicks, 1 addition); the orders of
    // other products that the advertising brought are not the dress's and not the campaign's own.
    await openScreen(page, '/profit');
    await openSection(page, 'profit-campaigns');
    const campaign = page.getByTestId('profit-campaigns-table').locator('tbody tr');
    await expect(campaign).toHaveCount(1);
    await expect(campaign.getByTestId('profit-campaigns-shows')).toHaveText('300');
    await expect(campaign.getByTestId('profit-campaigns-clicks')).toHaveText('15');
    // 15 ÷ 300 = 5,0 %.
    await expect(campaign.getByTestId('profit-campaigns-ctr')).toContainText('5,0');
    await expect(campaign.getByTestId('profit-campaigns-orders')).toHaveText('1');
    await expect(campaign.getByTestId('profit-campaigns-orderSum')).toContainText('1 299,00');
    // The 400 ₽ billed ÷ 1 299 ₽ = 30,8 %.
    await expect(campaign.getByTestId('profit-campaigns-drr')).toContainText('30,8');

    // The dress's own details: the statistics of its campaigns added up above their list; ДРР divides the 200,10 ₽ tied to the dress
    // (200,10 ÷ 1 299 = 15,4 %), and the share divides the same 200,10 ₽ by the dress's revenue of 1 000 ₽ (20,0 %).
    await page.getByTestId('profit-tab-tab-products').click();
    await productRow(page, BARCODE_RED).getByTestId('profit-products-link').click();
    await openSection(page, 'profit-details-product-campaigns');
    const stats = 'profit-details-product-campaigns-stats';
    await expect(page.getByTestId(`${stats}-shows`)).toHaveText('300');
    await expect(page.getByTestId(`${stats}-clicks`)).toHaveText('15');
    await expect(page.getByTestId(`${stats}-ctr`)).toContainText('5,0');
    await expect(page.getByTestId(`${stats}-ctr`)).toContainText('посчитано wyo');
    await expect(page.getByTestId(`${stats}-orders`)).toHaveText('1');
    await expect(page.getByTestId(`${stats}-orderSum`)).toContainText('1 299,00');
    await expect(page.getByTestId(`${stats}-drr`)).toContainText('15,4');
    await expect(page.getByTestId(`${stats}-share`)).toContainText('20,0');
    const own = page.getByTestId('profit-details-product-campaigns-table').locator('tbody tr');
    await expect(own.getByTestId('profit-details-product-campaigns-shows')).toHaveText('300');
    await expect(own.getByTestId('profit-details-product-campaigns-drr')).toContainText('15,4');
});

test('«Прибыль» with final sums, their breakdown and «Отчёты маркетплейса» open fits the phone and stands level at wider sizes', async ({
    ownerPage: page,
    server
}) => {
    await sellShirts(page, server, ['9001-0001-1']);

    await sweepScreen(page, screenOf('/profit'), {
        before: async (opened) => {
            await openAllSections(opened);
            const groups = opened.locator('details:not([open]):not([data-collapsible]) > summary');
            for (let remaining = await groups.count(); remaining > 0; remaining = await groups.count()) {
                await groups.first().click();
                await expect(groups).toHaveCount(remaining - 1);
            }
        }
    });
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
