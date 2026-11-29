import { expect, test } from '../fixtures/test.js';
import { addAccountThroughApi, readOrdersThroughApi } from '../helpers/accounts.js';
import { openScreen, visitScreen } from '../helpers/open-screen.js';
import { PHONE } from '../helpers/phone.js';
import { openAllSections } from '../helpers/sections.js';
import { makeFakeOrder, makeToken } from '../support/fake-wildberries.js';
import { needsSignIn, SCREENS } from '../support/screens.js';

/**
 * Plan 8a: the connection to a fulfilment centre («Внешний API», the exchange, the hand-overs) is switched off in every release,
 * and then nothing of it is on any screen. This file starts its wyo server as a release has it, without
 * `--test-fulfilment-centre`: with a Wildberries account and an FBS order, which the exchange would pass on, no page of the owner
 * links to «Внешний API» or «Передачи» or shows the connection's words, the order's details hold no exchange, the phone's «Ещё»
 * sheet holds neither page, and both pages opened by their address are pages that do not exist. Each test has its own wyo server.
 */
test.use({ serverKind: 'own' });

/** The words of the connection that no screen shows while it is switched off. */
const WORDS = [/фулфилмент/i, /Внешний API/, /Передачи/, /Обмен/];

/** The links to the pages of the connection. */
const LINKS = 'a[href$="/external-api"], a[href$="/handovers"]';

test('no page of the owner links to the connection or names it, with an account and an order on them', async ({
    ownerPage: page,
    server
}) => {
    const token = makeToken();
    await addAccountThroughApi(page.context(), server, 'Магазин одежды', token);
    await makeFakeOrder(token, { article: 'ART-HIDDEN-1', skus: ['4600000000901'] });
    await readOrdersThroughApi(page.context(), server, 1);

    for (const row of SCREENS.filter((screen) => !screen.fulfilmentCentre && needsSignIn(screen.route))) {
        await visitScreen(page, server, row.route);
        await openAllSections(page);
        await expect(page.locator(LINKS), `${row.route} links to a page of the connection`).toHaveCount(0);
        const text = (await page.locator('body').textContent()) ?? '';
        for (const word of WORDS) expect(text, `${row.route} shows ${word}`).not.toMatch(word);
    }

    await openScreen(page, '/orders');
    await page.getByTestId('orders-list-link').first().click();
    const panel = page.getByTestId('order-details-panel');
    await expect(panel.getByTestId('order-details')).toBeVisible();
    await expect(panel.getByTestId('order-exchange')).toHaveCount(0);
    const details = (await panel.textContent()) ?? '';
    for (const word of WORDS) expect(details, `the order's details show ${word}`).not.toMatch(word);
});

test('the phone’s «Ещё» sheet holds neither page of the connection', async ({ ownerPage: page }) => {
    await page.setViewportSize(PHONE);
    await openScreen(page, '/');
    await page.getByTestId('nav-more-tab').click();
    const sheet = page.getByTestId('nav-more-sheet-panel');
    await expect(sheet).toBeVisible();
    await expect(sheet.locator(LINKS)).toHaveCount(0);
});

test('«Внешний API» and «Передачи» opened by their address are pages that do not exist', async ({
    ownerPage: page
}) => {
    for (const route of ['/external-api', '/handovers']) {
        await page.goto(route);
        await expect(page.getByTestId('error-page'), `${route} is not «page not found»`).toBeVisible();
        await expect(page.getByTestId('error-status')).toHaveText('404');
    }
});
