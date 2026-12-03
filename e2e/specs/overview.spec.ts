import { expect, test } from '../fixtures/test.js';
import { addAccountThroughApi } from '../helpers/accounts.js';
import { placeRead, readStockThroughApi } from '../helpers/stock.js';
import { addFakeWbProduct, makeToken, setFakeWbSellerStock } from '../support/fake-wildberries.js';
import { sweepScreen } from '../helpers/sweep.js';
import { openScreen } from '../helpers/open-screen.js';
import { screenOf } from '../support/screens.js';
import { ruText } from '../support/texts.js';

/**
 * «Обзор» (`/`): the strip of steps and the three cards of the installation. What each card says in each state is proved once by
 * the unit tests of `installationCards`; here the page is read from the real wyo server's answer (`GET /api/v1/installation`).
 */
test('«Обзор» fits the phone and stands level at every width', async ({ ownerPage: page }) => {
    await sweepScreen(page, screenOf('/'));
});

test('«Обзор» shows where the seller stands and the three cards of a fresh installation', async ({
    ownerPage: page,
    request
}) => {
    const meta = (await (await request.get('/api/v1/meta')).json()) as { version: string; mode: string };
    expect(meta.mode, 'the worker runs the wyo server in test mode').toBe('test');

    await openScreen(page, '/');

    await expect(page.getByTestId('overview-heading')).toHaveText(ruText('overview.title'));
    await expect(page.getByTestId('overview-steps-now')).toHaveText(ruText('overview.now.keys'));
    await expect(page.getByTestId('overview-next')).toHaveText(ruText('overview.next'));

    const version = page.getByTestId('overview-card-version');
    await expect(version.getByTestId('overview-card-version-state')).toHaveText(ruText('overview.version.ok'));
    await expect(version.getByTestId('overview-card-version-sentence')).toContainText(`версия ${meta.version}`);
    // A server in test mode has no domain: no certificate is asked for. It has made no copy yet.
    await expect(page.getByTestId('overview-card-certificate-state')).toHaveText(ruText('overview.certificate.none'));
    await expect(page.getByTestId('overview-card-backups-state')).toHaveText(ruText('overview.backups.none'));
    await expect(page.getByTestId('nav-version')).toHaveText(ruText('shell.nav.version', { version: meta.version }));
});

test('the action of a card opens «Настройки»', async ({ ownerPage: page }) => {
    await openScreen(page, '/');

    await page.getByTestId('overview-card-version-action').click();

    await expect(page.getByTestId('settings-sections')).toBeVisible();
    expect(new URL(page.url()).pathname).toBe('/settings');
});

test.describe('with a wyo server of its own', () => {
    test.use({ serverKind: 'own' });

    test('the card «Закупка» asks for an account first, and once one is added and its stock read it says there is nothing to buy and opens «Закупка»', async ({
        ownerPage: page,
        server
    }) => {
        await openScreen(page, '/');

        await expect(page.getByTestId('overview-purchase-none')).toHaveText(ruText('overview.purchase.none'));
        await expect(page.getByTestId('overview-purchase-open')).toHaveCount(0);

        const token = makeToken();
        await addAccountThroughApi(page.context(), server, 'Магазин на WB', token);
        const product = await addFakeWbProduct(token, {
            article: 'DRESS-RED',
            title: 'Платье красное',
            tech_size: '42',
            skus: ['4600000090001']
        });
        await setFakeWbSellerStock(token, { warehouse_id: 1001, chrt_id: product.chrt_id, amount: 30 });
        await readStockThroughApi(page.context(), server, (places) => placeRead(places, 'Seller warehouse'));
        await openScreen(page, '/');

        await expect(page.getByTestId('overview-purchase-none')).toHaveCount(0);
        await expect(page.getByTestId('overview-purchase-nothing')).toHaveText(ruText('overview.purchase.nothing'));
        await page.getByTestId('overview-purchase-open').click();
        await expect(page).toHaveURL(/\/purchase$/);
    });
});
