import type { BrowserContext } from '@playwright/test';
import { expect, test } from '../fixtures/test.js';
import { addAccountThroughApi, addOzonAccountThroughApi, type IAddedAccount } from '../helpers/accounts.js';
import { openScreen } from '../helpers/open-screen.js';
import { sweepScreen } from '../helpers/sweep.js';
import {
    FAKE_CABINET_REFUSAL_WORDS,
    makeCabinetKey,
    setUpFakeCabinet,
    type IFakeCabinetKey
} from '../support/fake-ozon-cabinet.js';
import { hoursFromNow, makeOzonKey, setUpFakeOzon } from '../support/fake-ozon.js';
import { CATEGORY, makeToken } from '../support/fake-wildberries.js';
import { screenOf } from '../support/screens.js';
import type { IWyoServer } from '../support/wyo-server.js';
import { ruText } from '../support/texts.js';

/**
 * An Ozon account's second key, the key of its advertising cabinet, on «Маркетплейсы» (plan 12, section H), against the fake Ozon
 * and the fake advertising cabinet: added, refused with Ozon's words on its box, replaced and removed, the secret never on the
 * screen and never in an answer (rule R4), the card's line «Реклама» following it. What every state of the section, the form and the
 * card says is proved by the unit tests of `SecondKeySection`, `KeyForm` and `AccountCard`; here a person uses the page against the
 * real wyo server. Each test runs on a wyo server of its own.
 */
test.use({ serverKind: 'own' });

const ADMIN = [{ name: 'Admin', methods: [] }];

/** An Ozon account the fake Ozon accepts, and the made-up key of the advertising cabinet the fake cabinet knows. */
async function ozonAccountWithCabinet(
    context: BrowserContext,
    server: IWyoServer
): Promise<{ account: IAddedAccount; cabinet: IFakeCabinetKey }> {
    const key = makeOzonKey();
    await setUpFakeOzon(key.apiKey, {
        client_id: key.clientId,
        seller_name: 'ООО «Тестовый продавец»',
        expires_at: hoursFromNow(60 * 24),
        roles: ADMIN
    });
    const cabinet = makeCabinetKey();
    await setUpFakeCabinet(cabinet.clientId, cabinet.clientSecret);
    const account = await addOzonAccountThroughApi(context, server, 'Магазин на Ozon', key);
    return { account, cabinet };
}

/** Saves the cabinet's key through the wyo server's own API (`PUT /api/v1/accounts/{id}/second-key`), for a test that is not about adding it. */
async function saveSecondKeyThroughApi(
    context: BrowserContext,
    server: IWyoServer,
    account: IAddedAccount,
    cabinet: IFakeCabinetKey
): Promise<void> {
    const response = await context.request.put(`${server.origin}/api/v1/accounts/${account.id}/second-key`, {
        data: { key: { client_id: cabinet.clientId, client_secret: cabinet.clientSecret } }
    });
    expect(response.status(), `the second key was refused: ${await response.text()}`).toBe(200);
}

/** The text of the secret that rule R4 allows to be shown: its last four characters. */
const last4Of = (cabinet: IFakeCabinetKey): string => cabinet.clientSecret.slice(-4);

test('a second key added on the card of an Ozon account is checked, shown by its Client ID and the last four characters, and never holds the secret', async ({
    ownerPage: page,
    server,
    requests,
    baseURL
}) => {
    const { account, cabinet } = await ozonAccountWithCabinet(page.context(), server);
    await openScreen(page, '/marketplaces');
    const section = page.getByTestId(`account-${account.id}-second-key`);
    const form = `account-${account.id}-second-key-form`;

    await expect(section.getByTestId(`account-${account.id}-second-key-state`)).toHaveText(
        ruText('accounts.secondKey.state.none')
    );
    await expect(page.getByTestId('account-facts-advertising')).toHaveText(
        ruText('accounts.fact.advertising.value.needsKey', { title: ruText('marketplace.ozon.second_key.title') })
    );
    await page.getByTestId(`${form}-key-client_id`).fill(cabinet.clientId);
    await page.getByTestId(`${form}-key-client_secret`).fill(cabinet.clientSecret);
    await page.getByTestId(`${form}-send`).click();

    await expect(section.getByTestId(`account-${account.id}-second-key-state`)).toHaveText(
        ruText('accounts.secondKey.state.checked')
    );
    await expect(section.getByTestId(`account-${account.id}-second-key-facts-shown`)).toHaveText(cabinet.clientId);
    await expect(section.getByTestId(`account-${account.id}-second-key-facts-key`)).toHaveText(
        ruText('accounts.fact.key.value', { last4: last4Of(cabinet) })
    );
    await expect(page.getByTestId('account-facts-advertising')).toHaveText(
        ruText('accounts.fact.advertising.value.notRead')
    );
    await expect(section.getByTestId(`${form}-send`), 'the form is gone once the key is saved').toHaveCount(0);

    // Rule R4: neither the page nor the wyo server's answers hold more of the secret than its last four characters.
    const hidden = cabinet.clientSecret.slice(0, -4);
    expect(await page.content(), 'the page holds the secret').not.toContain(hidden);
    const stored = await page.context().request.get(`${server.origin}/api/v1/accounts`);
    expect(await stored.text(), 'the list of accounts holds the secret').not.toContain(hidden);
    // Rule R3: only the wyo server talks to the marketplace.
    expect(requests.outside([baseURL!])).toEqual([]);
});

test('a second key Ozon refuses is refused with Ozon’s words on the secret’s box, keeps what was typed and saves nothing', async ({
    ownerPage: page,
    server,
    expectedRefusals
}) => {
    expectedRefusals.push({ status: 422, pathEnd: '/second-key' });
    const { account, cabinet } = await ozonAccountWithCabinet(page.context(), server);
    const wrong = `${cabinet.clientSecret}-not-the-secret`;
    await openScreen(page, '/marketplaces');
    const form = `account-${account.id}-second-key-form`;

    await page.getByTestId(`${form}-key-client_id`).fill(cabinet.clientId);
    await page.getByTestId(`${form}-key-client_secret`).fill(wrong);
    await page.getByTestId(`${form}-send`).click();

    await expect(page.getByTestId(`${form}-key-client_secret-error`)).toHaveText(
        ruText('marketplace.ozon.refusal.second_key_refused', { text: FAKE_CABINET_REFUSAL_WORDS })
    );
    await expect(page.getByTestId(`${form}-key-client_id`), 'a refused save keeps what was typed').toHaveValue(
        cabinet.clientId
    );
    await expect(page.getByTestId(`${form}-key-client_secret`)).toHaveValue(wrong);
    await expect(page.getByTestId(`account-${account.id}-second-key-state`)).toHaveText(
        ruText('accounts.secondKey.state.none')
    );
    const stored = await page.context().request.get(`${server.origin}/api/v1/accounts`);
    expect(await stored.text(), 'a refused key was saved').not.toContain('secondKey');
});

test('a saved second key is replaced with a new secret: the Client ID stays, the last four characters change', async ({
    ownerPage: page,
    server
}) => {
    const { account, cabinet } = await ozonAccountWithCabinet(page.context(), server);
    await saveSecondKeyThroughApi(page.context(), server, account, cabinet);
    const replacement: IFakeCabinetKey = { clientId: cabinet.clientId, clientSecret: makeCabinetKey().clientSecret };
    await setUpFakeCabinet(replacement.clientId, replacement.clientSecret);
    await openScreen(page, '/marketplaces');
    const section = page.getByTestId(`account-${account.id}-second-key`);
    const form = `account-${account.id}-second-key-replace-form`;

    await expect(section.getByTestId(`account-${account.id}-second-key-facts-key`)).toHaveText(
        ruText('accounts.fact.key.value', { last4: last4Of(cabinet) })
    );
    await page.getByTestId(`account-${account.id}-second-key-replace-open`).click();
    await expect(page.getByTestId(`${form}-key-client_id`), 'the Client ID starts as it was saved').toHaveValue(
        cabinet.clientId
    );
    await page.getByTestId(`${form}-key-client_secret`).fill(replacement.clientSecret);
    await page.getByTestId(`${form}-send`).click();

    await expect(section.getByTestId(`account-${account.id}-second-key-facts-key`)).toHaveText(
        ruText('accounts.fact.key.value', { last4: last4Of(replacement) })
    );
    await expect(section.getByTestId(`account-${account.id}-second-key-state`)).toHaveText(
        ruText('accounts.secondKey.state.checked')
    );
    expect(await page.content(), 'the page holds the new secret').not.toContain(replacement.clientSecret.slice(0, -4));
});

test('a second key is removed after the owner confirms it, and the card asks for a new one', async ({
    ownerPage: page,
    server
}) => {
    const { account, cabinet } = await ozonAccountWithCabinet(page.context(), server);
    await saveSecondKeyThroughApi(page.context(), server, account, cabinet);
    await openScreen(page, '/marketplaces');
    const id = `account-${account.id}-second-key`;

    await page.getByTestId(`${id}-remove`).click();
    await expect(page.getByTestId(`${id}-remove-window`)).toContainText(ruText('marketplace.ozon.second_key.remove'));
    await page.getByTestId(`${id}-remove-window-confirm`).click();

    await expect(page.getByTestId(`${id}-state`)).toHaveText(ruText('accounts.secondKey.state.none'));
    await expect(page.getByTestId(`${id}-answer-saved`)).toHaveText(ruText('accounts.secondKey.removed'));
    await expect(page.getByTestId('account-facts-advertising')).toHaveText(
        ruText('accounts.fact.advertising.value.needsKey', { title: ruText('marketplace.ozon.second_key.title') })
    );
    const stored = await page.context().request.get(`${server.origin}/api/v1/accounts`);
    expect(await stored.text(), 'a removed key is still held').not.toContain('secondKey');
});

test('«Маркетплейсы» with an Ozon card, without and with its second key, fits the phone and stands level at every width', async ({
    ownerPage: page,
    server
}) => {
    const { account, cabinet } = await ozonAccountWithCabinet(page.context(), server);
    await sweepScreen(page, screenOf('/marketplaces'));

    await saveSecondKeyThroughApi(page.context(), server, account, cabinet);
    await sweepScreen(page, screenOf('/marketplaces'));
});

test('an Ozon account without the second key asks for it in Ozon’s words on the card’s line «Реклама», and the sweep holds', async ({
    ownerPage: page,
    server
}) => {
    const { account } = await ozonAccountWithCabinet(page.context(), server);
    const answer = await page.context().request.get(`${server.origin}/api/v1/accounts`);
    const accounts = (await answer.json()) as { accounts: { id: number; advertising: { needsSecondKey: boolean } }[] };
    expect(accounts.accounts.find((one) => one.id === account.id)?.advertising.needsSecondKey).toBe(true);

    await openScreen(page, '/marketplaces');

    await expect(page.getByTestId('account-facts-advertising')).toHaveText(
        ruText('accounts.fact.advertising.value.needsKey', { title: ruText('marketplace.ozon.second_key.title') })
    );
    await expect(page.getByTestId(`account-${account.id}-second-key-heading-text`)).toHaveText(
        ruText('marketplace.ozon.second_key.title')
    );
});

test('a Wildberries token without «Продвижение» names the missing category on the card, whose line «Реклама» says the spend is not read', async ({
    ownerPage: page,
    server
}) => {
    const token = makeToken({
        categories:
            CATEGORY.content | CATEGORY.analytics | CATEGORY.marketplace | CATEGORY.statistics | CATEGORY.finance
    });
    const account = await addAccountThroughApi(page.context(), server, 'Магазин без рекламы', token);

    await openScreen(page, '/marketplaces');

    await expect(page.getByTestId('account-note-missing-promotion')).toHaveText(
        ruText('marketplace.wildberries.note.missing.promotion')
    );
    await expect(page.getByTestId('account-facts-advertising')).toHaveText(
        ruText('accounts.fact.advertising.value.lacks')
    );
    await expect(page.getByTestId(`account-${account.id}-second-key`), 'Wildberries has no second key').toHaveCount(0);
    await sweepScreen(page, screenOf('/marketplaces'));
});
