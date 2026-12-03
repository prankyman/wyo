import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushTicks, sendForm } from '$test/support/superform-answer';
import type { TSettingsGroup } from '$lib/validation/settings-group';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { put: vi.fn() }
}));

import { api } from '$lib/api/api';
import SettingsSection from './SettingsSection.svelte';

const put = vi.mocked(api.put);

const UPDATES: TSettingsGroup = {
    id: 'updates',
    settings: [{ key: 'updates.auto', kind: 'boolean', value: true, defaultValue: true }]
};
const SECURITY: TSettingsGroup = {
    id: 'security',
    settings: [{ key: 'security.idleMinutes', kind: 'integer', value: 60, defaultValue: 60, min: 5, max: 720 }]
};
const CHOICE: TSettingsGroup = {
    id: 'tax',
    settings: [
        { key: 'tax.base', kind: 'choice', value: 'revenue', defaultValue: 'revenue', choices: ['revenue', 'profit'] }
    ]
};
const PURCHASE: TSettingsGroup = {
    id: 'purchase',
    settings: [
        {
            key: 'purchase.window',
            kind: 'choice',
            value: '30',
            defaultValue: '30',
            choices: ['7', '14', '30', '60']
        },
        { key: 'purchase.leadDays', kind: 'integer', value: 14, defaultValue: 14, min: 0, max: 365 },
        { key: 'purchase.coverDays', kind: 'integer', value: 30, defaultValue: 30, min: 1, max: 365 },
        { key: 'purchase.safetyDays', kind: 'integer', value: 7, defaultValue: 7, min: 0, max: 365 },
        { key: 'purchase.pack', kind: 'integer', value: 1, defaultValue: 1, min: 1, max: 100000 }
    ]
};
const extra = createRawSnippet(() => ({ render: () => '<p data-test="extra-part">Версия</p>' }));

async function openSection(id: string): Promise<HTMLDetailsElement> {
    const section = screen.getByTestId(id) as HTMLDetailsElement;
    section.open = true;
    await fireEvent(section, new Event('toggle'));
    await flushTicks();
    return section;
}

afterEach(() => {
    put.mockReset();
});

describe('SettingsSection', () => {
    it('draws one registry group as a folded section with its title, its help and a switch for a boolean setting', async () => {
        render(SettingsSection, { props: { lang: 'ru', group: UPDATES, extra } });

        const section = screen.getByTestId('settings-updates') as HTMLDetailsElement;
        expect(section.open).toBe(false);
        expect(screen.getByTestId('settings-updates-heading')).toHaveTextContent('Обновления');
        await openSection('settings-updates');
        const toggle = screen.getByTestId('setting-auto');
        expect(toggle).toHaveAttribute('role', 'switch');
        expect(toggle).toBeChecked();
        expect(screen.getByTestId('setting-auto-field')).toHaveTextContent('Обновлять автоматически');
        expect(screen.getByTestId('extra-part')).toBeInTheDocument();
        expect(screen.queryByTestId('settings-updates-save')).toBeNull();
    });

    it('saves a changed switch through the group’s call, tells the page the answer, says «Сохранено.» and folds', async () => {
        const saved: TSettingsGroup = { ...UPDATES, settings: [{ ...UPDATES.settings[0], value: false }] };
        put.mockResolvedValue({ ok: true, data: saved });
        const onSaved = vi.fn();
        render(SettingsSection, { props: { lang: 'ru', group: UPDATES, onSaved } });
        const section = await openSection('settings-updates');

        await fireEvent.click(screen.getByTestId('setting-auto'));
        await flushTicks();
        await sendForm(screen.getByTestId('settings-updates-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(saved));
        expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/settings/updates', { values: { 'updates.auto': false } });
        expect(section.open).toBe(false);
        expect(screen.getByTestId('settings-updates-saved')).toHaveTextContent('Сохранено.');
    });

    it('checks a number in the browser against the registry’s bounds and sends it as a number once it fits', async () => {
        put.mockResolvedValue({ ok: true, data: SECURITY });
        render(SettingsSection, { props: { lang: 'ru', group: SECURITY } });
        await openSection('settings-security');
        const box = screen.getByTestId('setting-idleMinutes') as HTMLInputElement;

        await fireEvent.input(box, { target: { value: '4' } });
        await sendForm(screen.getByTestId('settings-security-form'));
        await waitFor(() =>
            expect(screen.getByTestId('setting-idleMinutes-field')).toHaveTextContent('Число вне допустимых границ')
        );
        expect(put).not.toHaveBeenCalled();

        await fireEvent.input(box, { target: { value: '90' } });
        await sendForm(screen.getByTestId('settings-security-form'));
        await waitFor(() =>
            expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/settings/security', {
                values: { 'security.idleMinutes': 90 }
            })
        );
    });

    it('lays the wyo server’s refusal of one setting onto its field and says it under the buttons', async () => {
        put.mockResolvedValue({
            ok: false,
            status: 422,
            refusal: { code: 'invalid', issues: [{ path: 'idleMinutes', code: 'out_of_range' }] }
        });
        render(SettingsSection, { props: { lang: 'ru', group: SECURITY } });
        await openSection('settings-security');

        await fireEvent.input(screen.getByTestId('setting-idleMinutes'), { target: { value: '100' } });
        await sendForm(screen.getByTestId('settings-security-form'));

        await waitFor(() =>
            expect(screen.getByTestId('setting-idleMinutes-field')).toHaveTextContent('Число вне допустимых границ')
        );
        expect(screen.getByTestId('settings-security-error')).toHaveTextContent('Значение не подходит.');
    });

    it('draws a choice as a drop-down of the texts the registry lists and sends the text chosen', async () => {
        put.mockResolvedValue({
            ok: true,
            data: { ...CHOICE, settings: [{ ...CHOICE.settings[0], value: 'profit' }] }
        });
        render(SettingsSection, { props: { lang: 'ru', group: CHOICE } });
        await openSection('settings-tax');
        const box = screen.getByTestId('setting-base') as HTMLSelectElement;
        expect(box.value).toBe('revenue');

        await fireEvent.change(box, { target: { value: 'profit' } });
        await flushTicks();
        await sendForm(screen.getByTestId('settings-tax-form'));

        await waitFor(() =>
            expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/settings/tax', { values: { 'tax.base': 'profit' } })
        );
    });

    describe('the group «Закупка»', () => {
        it('draws the period as a drop-down of 7, 14, 30 and 60 days and the four defaults of a product as whole numbers', async () => {
            render(SettingsSection, { props: { lang: 'ru', group: PURCHASE } });
            await openSection('settings-purchase');

            expect(screen.getByTestId('settings-purchase-heading')).toHaveTextContent('Закупка');
            const window = screen.getByTestId('setting-window') as HTMLSelectElement;
            expect(window.value).toBe('30');
            expect([...window.options].map((option) => option.textContent?.trim())).toEqual([
                '7 дней',
                '14 дней',
                '30 дней',
                '60 дней'
            ]);
            expect(screen.getByTestId('setting-leadDays')).toHaveValue('14');
            expect(screen.getByTestId('setting-coverDays')).toHaveValue('30');
            expect(screen.getByTestId('setting-safetyDays')).toHaveValue('7');
            expect(screen.getByTestId('setting-pack')).toHaveValue('1');
        });

        it('explains every setting behind its «?», the period with a short and a long period counted from the same sales', async () => {
            render(SettingsSection, { props: { lang: 'ru', group: PURCHASE } });
            await openSection('settings-purchase');

            const wording: Record<string, string[]> = {
                window: ['(23 × 2 + 7 × 6) ÷ 30 = 2,9 в день', '(53 × 2 + 7 × 6) ÷ 60 = 2,5 в день'],
                leadDays: ['Допустимо от 0 до 365', 'Например'],
                coverDays: ['Допустимо от 1 до 365', 'Например'],
                safetyDays: ['Допустимо от 0 до 365', 'Например'],
                pack: ['Допустимо от 1 до 100', 'Например']
            };
            for (const [name, texts] of Object.entries(wording)) {
                await fireEvent.click(screen.getByTestId(`setting-${name}-help-button`));
                for (const text of texts) {
                    expect(screen.getByTestId(`setting-${name}-help-tooltip`), name).toHaveTextContent(text);
                }
            }
        });

        it('refuses a lead time above 365 days and sends nothing', async () => {
            render(SettingsSection, { props: { lang: 'ru', group: PURCHASE } });
            await openSection('settings-purchase');

            await fireEvent.input(screen.getByTestId('setting-leadDays'), { target: { value: '400' } });
            await sendForm(screen.getByTestId('settings-purchase-form'));

            await waitFor(() =>
                expect(screen.getByTestId('setting-leadDays-field')).toHaveTextContent('Число вне допустимых границ')
            );
            expect(put).not.toHaveBeenCalled();
        });
    });
});
