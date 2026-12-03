import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { displayZone } from '$lib/i18n/format-date';
import { meta } from '$lib/stores/meta.svelte';
import { flushTicks, sendForm } from '$test/support/superform-answer';
import type { TSettingsGroup } from '$lib/validation/settings-group';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { put: vi.fn() }
}));

import { api } from '$lib/api/api';
import TimeZoneSection from './TimeZoneSection.svelte';

const put = vi.mocked(api.put);

const GROUP: TSettingsGroup = {
    id: 'time',
    settings: [
        {
            key: 'time.zone',
            kind: 'choice',
            value: 'Europe/Moscow',
            defaultValue: 'Europe/Moscow',
            choices: ['Europe/Kaliningrad', 'Europe/Moscow', 'Asia/Omsk']
        }
    ]
};

async function openSection(): Promise<void> {
    const section = screen.getByTestId('settings-time') as HTMLDetailsElement;
    section.open = true;
    await fireEvent(section, new Event('toggle'));
    await flushTicks();
}

afterEach(() => {
    put.mockReset();
    meta.reset();
});

/**
 * «Часовой пояс» of «Настройки»: the group `time` of the registry drawn by `SettingsSection` (tested in its own file), plus what
 * only this group adds: the note while no zone was chosen, and the meta store following a save.
 */
describe('TimeZoneSection', () => {
    it("draws the section «Часовой пояс» with the note that wyo counts in Moscow's time while no zone was chosen", async () => {
        meta.setTimeZone('Europe/Moscow', false);
        render(TimeZoneSection, { props: { lang: 'ru', group: GROUP } });
        await openSection();

        expect(screen.getByTestId('settings-time-heading')).toHaveTextContent('Часовой пояс');
        expect(screen.getByTestId('settings-time-not-chosen')).toHaveTextContent(
            'Часовой пояс не выбран: wyo считает по московскому времени'
        );
        expect((screen.getByTestId('setting-zone') as HTMLSelectElement).value).toBe('Europe/Moscow');
    });

    it('draws no note once a zone was chosen', async () => {
        meta.setTimeZone('Asia/Omsk');
        render(TimeZoneSection, { props: { lang: 'ru', group: GROUP } });
        await openSection();

        expect(screen.queryByTestId('settings-time-not-chosen')).toBeNull();
    });

    it('sends the zone chosen and, once the wyo server has kept it, makes it the zone of the line and of every date at once', async () => {
        const saved: TSettingsGroup = { ...GROUP, settings: [{ ...GROUP.settings[0], value: 'Asia/Omsk' }] };
        put.mockResolvedValue({ ok: true, data: saved });
        const onSaved = vi.fn();
        meta.setTimeZone('Europe/Moscow', false);
        render(TimeZoneSection, { props: { lang: 'ru', group: GROUP, onSaved } });
        await openSection();

        await fireEvent.change(screen.getByTestId('setting-zone'), { target: { value: 'Asia/Omsk' } });
        await flushTicks();
        await sendForm(screen.getByTestId('settings-time-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(saved));
        expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/settings/time', { values: { 'time.zone': 'Asia/Omsk' } });
        expect(meta.timeZone).toEqual({ name: 'Asia/Omsk', chosen: true });
        expect(displayZone()).toBe('Asia/Omsk');
        expect(screen.queryByTestId('settings-time-not-chosen')).toBeNull();
    });

    it('draws no note before the wyo server has said which zone is chosen', async () => {
        render(TimeZoneSection, { props: { lang: 'ru', group: GROUP } });
        await openSection();

        expect(screen.queryByTestId('settings-time-not-chosen')).toBeNull();
    });

    it('leaves the zone as it was when the wyo server refuses the save', async () => {
        meta.setTimeZone('Europe/Moscow', false);
        put.mockResolvedValue({
            ok: false,
            status: 422,
            refusal: { code: 'invalid', issues: [{ path: 'zone', code: 'unknown' }] }
        });
        render(TimeZoneSection, { props: { lang: 'ru', group: GROUP } });
        await openSection();

        await fireEvent.change(screen.getByTestId('setting-zone'), { target: { value: 'Asia/Omsk' } });
        await flushTicks();
        await sendForm(screen.getByTestId('settings-time-form'));

        await waitFor(() => expect(put).toHaveBeenCalledOnce());
        expect(meta.timeZone).toEqual({ name: 'Europe/Moscow', chosen: false });
        expect(screen.getByTestId('settings-time-not-chosen')).toBeInTheDocument();
    });
});
