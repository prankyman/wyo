import { expect, type Page } from '@playwright/test';
import { needsSignIn } from '../support/screens.js';
import type { IWyoServer } from '../support/wyo-server.js';
import { visitScreen } from './open-screen.js';
import { policyViolations, watchPolicyViolations } from './policy-violations.js';
import type { IRequestLog } from './requests.js';
import { openAllSections } from './sections.js';

/**
 * The two checks every page of the screens table passes, each written once: `no-outside-requests.spec.ts` and `csp.spec.ts` run
 * them on the pages that exist in a release, and `fulfilment-centre-pages.spec.ts` on the two pages of the connection to a
 * fulfilment centre, which exist only while it is switched on (a worker option, which Playwright takes only for a whole file).
 */

/**
 * Rule R3 (alone by default) on the page of `route`: drawn, signed in when it needs it, with its folded sections open, it asked for
 * its own files and sent no request to any address but the wyo server's own (`e2e/helpers/requests.ts` sees the page's requests,
 * its frames', its workers' and its web sockets).
 */
export async function expectEveryRequestToGoToTheWyoServer(
    page: Page,
    server: IWyoServer,
    requests: IRequestLog,
    route: string
): Promise<void> {
    await visitScreen(page, server, route);
    await openAllSections(page);

    const asked = requests.all();
    expect(asked.length, 'the page asked for at least its own files').toBeGreaterThan(0);
    expect(requests.outside([server.origin])).toEqual([]);
}

/**
 * The page's security policy (`svelte.config.js`, `kit.csp`) on the page of `route`: drawn, with its folded sections open and, for
 * a signed-in owner's page, the bell's panel open, the browser reported no refusal by the policy.
 */
export async function expectThePolicyToRefuseNothing(page: Page, server: IWyoServer, route: string): Promise<void> {
    await watchPolicyViolations(page);
    await visitScreen(page, server, route);
    await openAllSections(page);
    if (needsSignIn(route)) {
        await page.getByTestId('notification-bell').click();
        await expect(page.getByTestId('notification-panel-body')).toBeVisible();
    }

    expect(await policyViolations(page)).toEqual([]);
}
