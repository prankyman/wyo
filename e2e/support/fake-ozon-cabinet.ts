import { randomUUID } from 'node:crypto';
import { fakeControl } from './fake-control.js';

/**
 * The browser tests' side of the fake Ozon advertising cabinet (`internal/fakes/ozonperformance`, `docs/development.md`, «The
 * fakes»): made-up keys of the cabinet and the fake's control calls. The fake cabinet shares the address of the fake marketplaces
 * and is told apart by the host of Ozon's advertising cabinet, the first part of the path; it keeps a state for every client ID (the
 * `Authorization` header of a control call), so every test makes a key of its own with `makeCabinetKey`. Fake-only: nothing here
 * ever reaches the real cabinet (rule R3).
 */

/** The host of Ozon's advertising cabinet: the first part of every path the fake cabinet answers (`ozonperformance.Host`). */
export const FAKE_CABINET_HOST = 'api-performance.ozon.ru';

/** What the fake cabinet answers a client ID or secret it does not know with (`wordsCredentials`), which Ozon's refusal repeats. */
export const FAKE_CABINET_REFUSAL_WORDS = 'invalid client_id or client_secret';

/** A made-up key of the advertising cabinet: the two values the seller copies from Ozon. */
export interface IFakeCabinetKey {
    clientId: string;
    clientSecret: string;
}

/** A key of no real cabinet, new on every call, so no two tests share the state the fake keeps per client. */
export function makeCabinetKey(): IFakeCabinetKey {
    return {
        clientId: `${100000 + Math.floor(Math.random() * 900000)}@advertising.performance.ozon.ru`,
        clientSecret: randomUUID()
    };
}

/** Sets the client up (`/__control/setup`): from now on a token is given for this secret and for no other. */
export async function setUpFakeCabinet(clientId: string, clientSecret: string): Promise<void> {
    await fakeControl('the fake cabinet', FAKE_CABINET_HOST, clientId, 'setup', { client_secret: clientSecret });
}
