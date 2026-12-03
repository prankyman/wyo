import { expect, test } from '../fixtures/test.js';
import { addAccountThroughApi } from '../helpers/accounts.js';
import { openScreen } from '../helpers/open-screen.js';
import { openSection } from '../helpers/sections.js';
import { makeToken } from '../support/fake-wildberries.js';
import { ruText } from '../support/texts.js';

/**
 * The time zone the owner chooses (Plan 12, section J): the line under the top bar says that no zone was chosen and that wyo
 * counts in Moscow's time, a link on it opens the section «Часовой пояс» of «Настройки», and once a zone is saved the line, a time
 * in «Журнал запросов» and «7 дней» of «Прибыль» all follow it. What the wyo server does with the days of the sales when the zone
 * changes is proved by its Go tests; here a person chooses a zone and looks. The test changes the setting, so it runs on a wyo
 * server of its own.
 *
 * The browser's clock is fixed at 20:30 UTC on 18 November 2026, the hour at which Moscow (UTC+3) is still on the 18th, at 23:30,
 * while Vladivostok (UTC+10) is already on the 19th, at 06:30, so the day «7 дней» ends on tells the two zones apart at any hour
 * the test is run.
 */
test.use({ serverKind: 'own' });

const NOW = new Date('2026-11-18T20:30:00.000Z');

/** The hour and the minute `moment` has on the clock of `zone`, written as the wyo interface writes a time: `06:30`. */
function clockOf(moment: string, zone: string): string {
    return new Intl.DateTimeFormat('ru', {
        timeZone: zone,
        hour: '2-digit',
        minute: '2-digit',
        hourCycle: 'h23'
    }).format(new Date(moment));
}

test('the line under the top bar, a journal time and «7 дней» of «Прибыль» follow the zone chosen on «Настройки»', async ({
    ownerPage: page,
    server
}) => {
    await addAccountThroughApi(page.context(), server, 'Магазин для часового пояса', makeToken());
    const journal = (await (await page.context().request.get(`${server.origin}/api/v1/journal`)).json()) as {
        entries: { id: number; at: string }[];
    };
    const entry = journal.entries[0];
    await page.clock.setFixedTime(NOW);

    // No zone was chosen: Moscow's time, said on the line, and the line's link opens the section that chooses one.
    await openScreen(page, '/');
    const line = page.getByTestId('zone-clock');
    await expect(line).toHaveText(
        `23:30 · ${ruText('zone.city.Europe/Moscow')}, UTC+3 · ${ruText('shell.zoneClock.notChosen')}`
    );
    await page.getByTestId('zone-clock-choose').click();
    await expect(page.getByTestId('settings-time')).toHaveAttribute('open', '');
    await expect(page.getByTestId('settings-time-not-chosen')).toHaveText(ruText('settings.time.zone.notChosen'));

    // The journal and «7 дней» are Moscow's.
    await openScreen(page, '/journal');
    await expect(page.locator(`[data-test="journal-list-row"][data-entry-id="${entry.id}"]`)).toContainText(
        clockOf(entry.at, 'Europe/Moscow')
    );
    await openScreen(page, '/profit');
    await page.getByTestId('profit-period-tab-week').click();
    await expect(page).toHaveURL(/from=2026-11-12&to=2026-11-18/);

    // A zone is chosen and saved: the line follows at once, with no reload, and the note is gone.
    await openScreen(page, '/settings');
    await openSection(page, 'settings-time');
    // The list holds every zone of the world, so the zone is found through the search box by part of its city.
    await page.getByTestId('setting-zone-trigger').click();
    await page.getByTestId('setting-zone-trigger').fill('Владив');
    await page.getByTestId('setting-zone-option-Asia/Vladivostok').click();
    const [saved] = await Promise.all([
        page.waitForResponse(
            (response) => response.url().endsWith('/api/v1/settings/time') && response.request().method() === 'PUT'
        ),
        page.getByTestId('settings-time-save').click()
    ]);
    expect(saved.status()).toBe(200);
    await expect(page.getByTestId('settings-time-saved')).toHaveText(ruText('common.disclosure.saved'));
    await expect(line).toHaveText(`06:30 · ${ruText('zone.city.Asia/Vladivostok')}, UTC+10`);
    await expect(page.getByTestId('settings-time-not-chosen')).toHaveCount(0);
    const meta = (await (await page.context().request.get(`${server.origin}/api/v1/meta`)).json()) as {
        timeZone: { name: string; chosen: boolean };
    };
    expect(meta.timeZone).toEqual({ name: 'Asia/Vladivostok', chosen: true });

    // The journal's time and «7 дней» are the zone's now, after the pages are opened again.
    await openScreen(page, '/journal');
    await expect(page.locator(`[data-test="journal-list-row"][data-entry-id="${entry.id}"]`)).toContainText(
        clockOf(entry.at, 'Asia/Vladivostok')
    );
    await openScreen(page, '/profit');
    await page.getByTestId('profit-period-tab-week').click();
    await expect(page).toHaveURL(/from=2026-11-13&to=2026-11-19/);
    await expect(page.getByTestId('zone-clock')).toHaveText(`06:30 · ${ruText('zone.city.Asia/Vladivostok')}, UTC+10`);
});
