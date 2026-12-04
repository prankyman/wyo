import type { Locator, Page } from '@playwright/test';
import { expect, test } from '../fixtures/test.js';
import { addMegamarketAccountThroughApi } from '../helpers/accounts.js';
import { openScreen } from '../helpers/open-screen.js';
import { dayFromToday, readCatalogueThroughApi, readSalesListThroughApi } from '../helpers/profit.js';
import { openSection } from '../helpers/sections.js';
import { sweepScreen } from '../helpers/sweep.js';
import {
    FAKE_MEGAMARKET_WAREHOUSE,
    makeFakeMegamarketFinancialReport,
    makeFakeMegamarketShipment,
    makeMegamarketToken,
    setUpFakeMegamarket,
    type IFakeMegamarketFinancialRow
} from '../support/fake-megamarket.js';
import { screenOf } from '../support/screens.js';
import type { IWyoServer } from '../support/wyo-server.js';
import { ruText } from '../support/texts.js';

/**
 * Мегамаркет's profit (Plan 16) against the fake Мегамаркет: its sales are read from the delivered shipments, and their money comes
 * only in the «Финансовый отчет» the owner downloads from the cabinet and loads. «Прибыль» says why the profit is not counted and
 * holds the button; a report loaded counts the sales it covers and says how many still wait; a report with a shipment no account read
 * names it; a report removed makes its sales preliminary again. The account's card says how many reports are loaded, the bell names
 * the sales older than 21 days that no report covers, and «Обзор» says why its profit is not counted. Every file is made by the fake's
 * maker of reports (`FinancialReport`), never by hand. What every state of the upload, the coverage line and the list says is proved by
 * the components' unit tests. Each test runs on a wyo server of its own: «Обновить продажи» is answered once in 5 minutes.
 */
test.use({ serverKind: 'own' });

/** Every request of a token waits a second for the one before (the cautious limit), so a test reads for longer than Playwright's 30 seconds. */
test.describe.configure({ timeout: 180_000 });

/**
 * How long the first readings of a new account may take before its sales or its products are in: the history of the sales, the
 * orders, the products and the stock each make requests one second apart, about 20–30 of them before the asked reading's turn.
 */
const FIRST_READINGS_TIMEOUT_MS = 90_000;

const MUG = { offerId: 'MUG', goodsId: 1001, name: 'Кружка', price: 1000 };
const MUG_BARCODE = '4600000016001';

/** A fresh token at the fake whose catalogue holds the mug alone. */
async function freshToken(): Promise<string> {
    const token = makeMegamarketToken();
    await setUpFakeMegamarket(token, {
        cards: [{ offerId: MUG.offerId, goodsId: MUG.goodsId, name: MUG.name, barcodes: [MUG_BARCODE] }]
    });
    return token;
}

/** A moment `days` days ago as RFC 3339, without the fraction of a second. */
function momentDaysAgo(days: number): string {
    return new Date(Date.now() - days * 86_400_000).toISOString().replace(/\.\d{3}Z$/, 'Z');
}

/** A shipment of one mug for 1 000 ₽ that the buyer received; made `daysAgo` days ago and delivered a day later. */
async function deliveredMug(token: string, daysAgo = 0): Promise<string> {
    return makeFakeMegamarketShipment(token, {
        serviceScheme: 'DELIVERY_BY_MERCHANT',
        status: 'DELIVERED',
        location: FAKE_MEGAMARKET_WAREHOUSE,
        ...(daysAgo > 0 ? { creationDate: momentDaysAgo(daysAgo) } : {}),
        items: [{ ...MUG, ...(daysAgo > 0 ? { statusDate: momentDaysAgo(daysAgo - 1) } : {}) }]
    });
}

/** The rows of a shipment in a report: its goods for 1 000 ₽ and the commission, and the delivery when it is given. */
function shipmentRows(shipment: string, commission: string, delivery?: string): IFakeMegamarketFinancialRow[] {
    return [
        { shipment, sellerOrder: `S-${shipment}`, kind: 'Товары продавцов', company: '1000' },
        { shipment, kind: 'Комиссия за товарную категорию', seller: commission },
        ...(delivery === undefined ? [] : [{ shipment, kind: 'Комиссия за логистику', seller: delivery }])
    ];
}

/** A report № `number` of yesterday's payment, under one contract, paying `paid`. */
async function report(
    token: string,
    number: string,
    paid: string,
    rows: IFakeMegamarketFinancialRow[]
): Promise<Buffer> {
    return makeFakeMegamarketFinancialReport(token, {
        number,
        date: dayFromToday(-1),
        seller: 'ООО «Продавец кружек»',
        contract: 'Договор оферта № 4242',
        paymentNumber: `P-${number}`,
        paymentDate: dayFromToday(-1),
        paid,
        rows
    });
}

/** Chooses the file in the upload `upload` and loads it: the files go to the wyo server one by one, each answered under it. */
async function load(upload: Locator, name: string, file: Buffer): Promise<void> {
    const own = await upload.getAttribute('data-test');
    await upload.getByTestId(`${own}-picker`).setInputFiles({
        name,
        mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        buffer: file
    });
    await upload.getByTestId(`${own}-load`).click();
}

/** Adds the Мегамаркет account through the API and waits until the wyo server holds `sales` records of its sales. */
async function addAndRead(page: Page, server: IWyoServer, token: string, sales: number): Promise<number> {
    const added = await addMegamarketAccountThroughApi(page.context(), server, 'Кабинет на Мегамаркете', token);
    await readSalesListThroughApi(page.context(), server, sales, FIRST_READINGS_TIMEOUT_MS);
    return added.id;
}

test('«Прибыль» says why Мегамаркет’s profit is not counted, a loaded report counts the sales it covers and says how many wait, a shipment of another shop is named, and a removed report makes its sales preliminary again', async ({
    ownerPage: page,
    server,
    requests,
    baseURL
}) => {
    const token = await freshToken();
    const first = await deliveredMug(token);
    const second = await deliveredMug(token);
    await addAndRead(page, server, token, 2);
    await readCatalogueThroughApi(page.context(), server, 1, FIRST_READINGS_TIMEOUT_MS);
    const price = await page.context().request.put(`${server.origin}/api/v1/cost-prices`, {
        data: { product: `b:${MUG_BARCODE}`, price: 50000, from: dayFromToday(-60) }
    });
    expect(price.status(), 'the cost price of the mug is kept').toBe(200);

    await openScreen(page, '/profit');

    // No report yet: the sales and the revenue are there, the profit is not, and the card says why and where the report comes from.
    const card = page.getByTestId('profit-marketplace-megamarket');
    await expect(card.getByTestId('profit-marketplace-megamarket-facts-sold')).toHaveText('2');
    await expect(card.getByTestId('profit-marketplace-megamarket-facts-revenue')).toContainText('2 000,00');
    await expect(card.getByTestId('profit-marketplace-megamarket-facts-profit')).toHaveCount(0);
    await expect(card.getByTestId('profit-marketplace-megamarket-not-counted-noReport')).toContainText(
        'Прибыль Мегамаркета не посчитана'
    );
    await expect(page.getByTestId('profit-business-not-counted-noReport')).toBeVisible();
    const upload = card.getByTestId('profit-marketplace-megamarket-upload');
    await upload.getByTestId('profit-marketplace-megamarket-upload-where').click();
    await expect(upload.getByTestId('profit-marketplace-megamarket-upload-where-text')).toHaveText(
        ruText('marketplace.megamarket.profit.where')
    );

    // Report № 001 covers the first sale: 1 000 ₽ for the goods less 120 ₽ and 80 ₽ is 800 ₽ paid; less the cost price, 300 ₽.
    await load(upload, 'report-001.xlsx', await report(token, '001', '800', shipmentRows(first, '120', '80')));
    const answer = upload.getByTestId('profit-marketplace-megamarket-upload-answer-0');
    await expect(answer.getByTestId('profit-marketplace-megamarket-upload-answer-0-text')).toContainText(
        'Отчёт № 001 от'
    );
    await expect(answer.getByTestId('profit-marketplace-megamarket-upload-answer-0-text')).toContainText(
        'загружен: 1 заказ'
    );
    await expect(answer.getByTestId('profit-marketplace-megamarket-upload-answer-0-mark')).toContainText(
        ruText('profit.control.agrees')
    );
    await expect(card.getByTestId('profit-marketplace-megamarket-coverage-text')).toContainText(
        'Посчитано по 1 продаже из 2'
    );
    await expect(card.getByTestId('profit-marketplace-megamarket-facts-profit')).toContainText('300,00');

    // Report № 002 covers the second sale (1 000 − 120 = 880 ₽ paid, 380 ₽ of profit) and pays 500 ₽ for a shipment of a shop whose
    // token is not in wyo: that money counts in Мегамаркет's profit, in no product's, and the shipment is named.
    const foreign = '900000001';
    await load(
        upload,
        'report-002.xlsx',
        await report(token, '002', '1380', [
            ...shipmentRows(second, '120'),
            { shipment: foreign, kind: 'Товары продавцов', company: '500' }
        ])
    );
    await expect(upload.getByTestId('profit-marketplace-megamarket-upload-answer-0-unmatched')).toContainText(foreign);
    await expect(card.getByTestId('profit-marketplace-megamarket-coverage')).toHaveCount(0);
    await expect(card.getByTestId('profit-marketplace-megamarket-facts-profit')).toContainText('1 180,00');

    // «Отчёты маркетплейса» lists both reports; № 002 removed, its sale waits for a report again.
    const section = page.getByTestId('profit-documents');
    await openSection(page, 'profit-documents');
    const table = section.locator('[data-test$="-files-table"]');
    await expect(table.locator('[data-test$="-mark-badge"]')).toHaveText([
        ruText('profit.control.agrees'),
        ruText('profit.control.agrees')
    ]);
    await expect(section.locator('[data-test$="-files-unmatched"]')).toContainText(foreign);
    await table.locator('tr').filter({ hasText: 'Отчёт № 002' }).locator('[data-test$="-files-remove"]').click();
    await page.getByTestId('profit-documents-remove-window-confirm').click();
    await expect(table.locator('tr').filter({ hasText: 'Отчёт № 002' })).toHaveCount(0);
    await expect(card.getByTestId('profit-marketplace-megamarket-coverage-text')).toContainText(
        'Посчитано по 1 продаже из 2'
    );
    await expect(card.getByTestId('profit-marketplace-megamarket-facts-profit')).toContainText('300,00');

    await sweepScreen(page, screenOf('/profit'));
    expect(requests.outside([baseURL!])).toEqual([]);
});

test('the bell and «Обзор» name a Мегамаркет sale older than 21 days without a report, and a report loaded on the account’s card counts it and quiets the bell', async ({
    ownerPage: page,
    server
}) => {
    const token = await freshToken();
    const shipment = await deliveredMug(token, 26);
    await addAndRead(page, server, token, 1);

    await openScreen(page, '/');
    await expect(page.getByTestId('overview-sales-nc-noReport')).toBeVisible();
    await page.getByTestId('notification-bell').click();
    const line = page.locator('[data-test="notification-line"][data-kind="money_file_missing"]');
    await expect(line.getByTestId('notification-line-text')).toHaveText(
        ruText('notices.money_file_missing.one', { marketplace: 'Мегамаркет', count: 1, daysText: '21 дня' })
    );
    await line.getByTestId('notification-line-link').click();
    await expect(page).toHaveURL(/\/profit/);

    await openScreen(page, '/marketplaces');
    const money = page.getByTestId('account-facts-money');
    await expect(money).toContainText(ruText('accounts.fact.money.value.fileNone'));

    const upload = page.getByTestId('account-upload');
    await load(upload, 'report-001.xlsx', await report(token, '001', '880', shipmentRows(shipment, '120')));
    await expect(upload.getByTestId('account-upload-answer-0-mark')).toContainText(ruText('profit.control.agrees'));
    const [year, month, day] = dayFromToday(-1).split('-');
    await expect(money).toContainText(
        ruText('accounts.fact.money.value.file', { count: 1, paid: `${day}.${month}.${year}` })
    );
    await sweepScreen(page, screenOf('/marketplaces'));

    await openScreen(page, '/');
    await expect(page.getByTestId('overview-sales-nc-noReport')).toHaveCount(0);
    await page.getByTestId('notification-bell').click();
    await expect(page.locator('[data-test="notification-line"][data-kind="money_file_missing"]')).toHaveCount(0);
});
