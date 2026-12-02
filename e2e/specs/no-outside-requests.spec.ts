import writeXlsxFile from 'write-excel-file/node';
import { expect, test } from '../fixtures/test.js';
import { addAccountThroughApi } from '../helpers/accounts.js';
import { visitScreen } from '../helpers/open-screen.js';
import { expectEveryRequestToGoToTheWyoServer } from '../helpers/screen-checks.js';
import { makeToken } from '../support/fake-wildberries.js';
import { SCREENS } from '../support/screens.js';

/**
 * Rule R3 (alone by default): on every page, no request leaves for any address but the wyo server's own. The pages come from the
 * screens table (`e2e/support/screens.ts`), so a new page is covered by adding its row; the pages of a signed-in owner are walked
 * signed in, with their folded sections open. The recorder sees the page's requests, its frames', its workers' and its web sockets
 * (`e2e/helpers/requests.ts`). The two pages of the connection to a fulfilment centre, which exist only while it is switched on,
 * are walked by `fulfilment-centre-pages.spec.ts` on a wyo server that switches it on; every other page here, on one that does not,
 * as a release does not.
 */
for (const row of SCREENS.filter((screen) => !screen.fulfilmentCentre)) {
    test(`${row.route}: every request goes to the wyo server`, async ({ page, requests, server }) => {
        await expectEveryRequestToGoToTheWyoServer(page, server, requests, row.route);
    });
}

test('the recorder sees a request that leaves for another address', async ({ page, requests, baseURL }) => {
    // The address is never reached: the test answers it itself. The recorder must still have seen the request leave the page.
    await page.route('http://outside.invalid/**', (route) =>
        route.fulfill({ status: 200, contentType: 'image/png', body: '' })
    );
    await page.setContent('<img src="http://outside.invalid/pixel.png" alt="">');

    await expect
        .poll(() => requests.outside([baseURL!]).map((item) => item.url))
        .toEqual(['http://outside.invalid/pixel.png']);
});

test.describe('the reader of cost-price files', () => {
    // The page keeps «Себестоимость из файла» for a wyo server that has an account, so this test has a wyo server of its own.
    test.use({ serverKind: 'own' });

    test('/profit: reading a cost-price file loads its reader from the wyo server and from nowhere else', async ({
        page,
        requests,
        server
    }) => {
        await visitScreen(page, server, '/profit');
        await addAccountThroughApi(page.context(), server, 'Магазин на WB', makeToken());
        await page.goto('/profit?tab=products');
        await page.getByTestId('cost-file-heading').click();
        // A real .xlsx file: its reader runs in a worker the browser starts from the wyo server's own files.
        const workbook = await writeXlsxFile([
            ['Артикул', 'Название', 'Штрихкоды', 'Текущая себестоимость, ₽', 'Себестоимость, ₽', 'Действует с'],
            ['NO-SUCH-PRODUCT', '', '', '', '10', '']
        ]).toBuffer();
        await page.getByTestId('cost-file-picker').setInputFiles({
            name: 'cost-prices.xlsx',
            mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
            buffer: workbook
        });
        await page.getByTestId('cost-file-load').click();

        // The file was read and sent: the wyo server answered that it knows no such product.
        await expect(page.getByTestId('cost-file-refused-line')).toHaveCount(1);
        expect(requests.outside([server.origin])).toEqual([]);
    });
});
