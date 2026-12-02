import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushTicks, sendForm } from '$test/support/superform-answer';
import type { TSettingsGroup } from '$lib/validation/settings-group';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { put: vi.fn() }
}));

import { api } from '$lib/api/api';
import TaxSection from './TaxSection.svelte';

const put = vi.mocked(api.put);

/** The registry's group «tax» as the wyo server answers it: the rate in hundredths of a per cent and the base. */
function taxGroup(rate: number, base: string): TSettingsGroup {
    return {
        id: 'tax',
        settings: [
            { key: 'tax.rate', kind: 'integer', value: rate, defaultValue: 0, min: 0, max: 10000 },
            { key: 'tax.base', kind: 'choice', value: base, defaultValue: 'revenue', choices: ['revenue', 'profit'] }
        ]
    };
}

async function openSection(): Promise<HTMLDetailsElement> {
    const section = screen.getByTestId('settings-tax') as HTMLDetailsElement;
    section.open = true;
    await fireEvent(section, new Event('toggle'));
    await flushTicks();
    return section;
}

afterEach(() => {
    put.mockReset();
});

/** The section «Налог» of «Настройки»: the rate typed as per cent, the base chosen, both saved as the registry keeps them. */
describe('TaxSection', () => {
    it('draws a folded section «Налог» whose rate box shows the stored hundredths as per cent and whose base shows the stored choice', async () => {
        render(TaxSection, { props: { lang: 'ru', group: taxGroup(650, 'profit') } });

        const section = screen.getByTestId('settings-tax') as HTMLDetailsElement;
        expect(section.open).toBe(false);
        expect(screen.getByTestId('settings-tax-heading')).toHaveTextContent('Налог');
        await openSection();
        expect(screen.getByTestId('setting-rate-field')).toHaveTextContent('Ставка налога, %');
        expect((screen.getByTestId('setting-rate') as HTMLInputElement).value).toBe('6,5');
        expect(screen.getByTestId('setting-rate-help-button').getAttribute('aria-label')).toContain(
            'число от 0 до 100, можно с двумя знаками после запятой'
        );
        expect((screen.getByTestId('setting-base') as HTMLSelectElement).value).toBe('profit');
    });

    it('sends the typed per cent as hundredths with the chosen base, tells the page the answer, says «Сохранено.» and folds', async () => {
        const saved = taxGroup(650, 'profit');
        put.mockResolvedValue({ ok: true, data: saved });
        const onSaved = vi.fn();
        render(TaxSection, { props: { lang: 'ru', group: taxGroup(0, 'revenue'), onSaved } });
        const section = await openSection();

        await fireEvent.input(screen.getByTestId('setting-rate'), { target: { value: '6,5' } });
        await fireEvent.change(screen.getByTestId('setting-base'), { target: { value: 'profit' } });
        await flushTicks();
        await sendForm(screen.getByTestId('settings-tax-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(saved));
        expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/settings/tax', {
            values: { 'tax.rate': 650, 'tax.base': 'profit' }
        });
        expect(section.open).toBe(false);
        expect(screen.getByTestId('settings-tax-saved')).toHaveTextContent('Сохранено.');
    });

    it('sends 0 for an empty rate box, which means no tax is counted', async () => {
        put.mockResolvedValue({ ok: true, data: taxGroup(0, 'revenue') });
        render(TaxSection, { props: { lang: 'ru', group: taxGroup(600, 'revenue') } });
        await openSection();

        await fireEvent.input(screen.getByTestId('setting-rate'), { target: { value: '' } });
        await sendForm(screen.getByTestId('settings-tax-form'));

        await waitFor(() =>
            expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/settings/tax', {
                values: { 'tax.rate': 0, 'tax.base': 'revenue' }
            })
        );
    });

    it.each([
        ['101', 'Число вне допустимых границ'],
        ['6,555', 'Здесь нужна ставка в процентах']
    ])('refuses the rate «%s» in the browser and sends nothing', async (typed, words) => {
        render(TaxSection, { props: { lang: 'ru', group: taxGroup(600, 'revenue') } });
        await openSection();

        await fireEvent.input(screen.getByTestId('setting-rate'), { target: { value: typed } });
        await sendForm(screen.getByTestId('settings-tax-form'));

        await waitFor(() => expect(screen.getByTestId('setting-rate-field')).toHaveTextContent(words));
        expect(put).not.toHaveBeenCalled();
    });

    it('lays the wyo server’s refusal of the rate onto its box and says it under the buttons', async () => {
        put.mockResolvedValue({
            ok: false,
            status: 422,
            refusal: { code: 'invalid', issues: [{ path: 'values.tax.rate', code: 'out_of_range' }] }
        });
        render(TaxSection, { props: { lang: 'ru', group: taxGroup(600, 'revenue') } });
        await openSection();

        await fireEvent.input(screen.getByTestId('setting-rate'), { target: { value: '7' } });
        await sendForm(screen.getByTestId('settings-tax-form'));

        await waitFor(() =>
            expect(screen.getByTestId('setting-rate-field')).toHaveTextContent('Число вне допустимых границ')
        );
        expect(screen.getByTestId('settings-tax-error')).toHaveTextContent('Значение не подходит.');
    });
});
