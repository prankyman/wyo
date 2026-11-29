import { test } from '../fixtures/test.js';
import { expectEveryRequestToGoToTheWyoServer, expectThePolicyToRefuseNothing } from '../helpers/screen-checks.js';
import { SCREENS } from '../support/screens.js';

/**
 * The two pages of the connection to a fulfilment centre, «Внешний API» and «Передачи», exist only while it is switched on, which
 * no release is: this file starts its wyo server with `--test-fulfilment-centre` and runs on them the checks every other page
 * passes in `no-outside-requests.spec.ts` (rule R3) and `csp.spec.ts` (the page's security policy). A worker option is taken only
 * for a whole file, so these two pages have a file of their own.
 */
test.use({ fulfilmentCentre: true });

for (const row of SCREENS.filter((screen) => screen.fulfilmentCentre)) {
    test(`${row.route}: every request goes to the wyo server`, async ({ page, requests, server }) => {
        await expectEveryRequestToGoToTheWyoServer(page, server, requests, row.route);
    });

    test(`${row.route}: the policy refuses nothing the page does`, async ({ page, server }) => {
        await expectThePolicyToRefuseNothing(page, server, row.route);
    });
}
