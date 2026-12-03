import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { purchaseDetailsOf, settingsViewOf } from '$test/support/purchase';
import { flushTicks, sendForm } from '$test/support/superform-answer';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { put: vi.fn() }
}));

import { api } from '$lib/api/api';
import PurchaseSettingsForm from './PurchaseSettingsForm.svelte';
import type { TPurchaseSettingsView } from './types';

const put = vi.mocked(api.put);
const PRODUCT = 'b:2040000000017';

afterEach(() => put.mockReset());

function draw(settings: TPurchaseSettingsView = settingsViewOf(), onSaved = vi.fn()): void {
    render(PurchaseSettingsForm, { props: { lang: 'ru', productId: PRODUCT, settings, onSaved } });
}

async function openSection(): Promise<void> {
    const section = screen.getByTestId('purchase-settings') as HTMLDetailsElement;
    section.open = true;
    await fireEvent(section, new Event('toggle'));
    await flushTicks();
}

/** The five purchase settings of one product: its own value, or blank for the default of «Настройки». */
describe('PurchaseSettingsForm', () => {
    it('starts with the product’s own values in the boxes and leaves blank those that follow the default, saying which is which', async () => {
        draw();
        await openSection();

        expect(screen.getByTestId('purchase-settings-leadDays-box')).toHaveValue('21');
        expect(screen.getByTestId('purchase-settings-leadDays-field')).toHaveTextContent('21 — для этого товара');
        expect(screen.getByTestId('purchase-settings-coverDays-box')).toHaveValue('');
        expect(screen.getByTestId('purchase-settings-coverDays-field')).toHaveTextContent('30 — по умолчанию');
        expect(screen.getByTestId('purchase-settings-safetyDays-field')).toHaveTextContent('7 — по умолчанию');
        expect(screen.getByTestId('purchase-settings-pack-box')).toHaveValue('12');
        expect(screen.getByTestId('purchase-settings-supplier-box')).toHaveValue('Фабрика Север');
        expect(screen.getByTestId('purchase-settings-notBought-box')).not.toBeChecked();
    });

    it('switches the mark to «для этого товара» as a value is typed and back to «по умолчанию» when the box is emptied', async () => {
        draw();
        await openSection();

        await fireEvent.input(screen.getByTestId('purchase-settings-coverDays-box'), { target: { value: '45' } });
        await flushTicks();
        expect(screen.getByTestId('purchase-settings-coverDays-field')).toHaveTextContent('45 — для этого товара');

        await fireEvent.input(screen.getByTestId('purchase-settings-coverDays-box'), { target: { value: '' } });
        await flushTicks();
        expect(screen.getByTestId('purchase-settings-coverDays-field')).toHaveTextContent('30 — по умолчанию');
    });

    it('says only «по умолчанию» for an emptied box whose default the wyo server did not give, because the product has its own value', async () => {
        draw();
        await openSection();

        await fireEvent.input(screen.getByTestId('purchase-settings-leadDays-box'), { target: { value: '' } });
        await flushTicks();

        expect(screen.getByTestId('purchase-settings-leadDays-field')).toHaveTextContent('по умолчанию');
        expect(screen.getByTestId('purchase-settings-leadDays-field')).not.toHaveTextContent('21');
    });

    it('sends the typed whole numbers, leaves out a blank box and keeps the values and tells the page', async () => {
        const kept = purchaseDetailsOf();
        put.mockResolvedValue({ ok: true, data: kept });
        const onSaved = vi.fn();
        draw(settingsViewOf(), onSaved);
        await openSection();

        await fireEvent.input(screen.getByTestId('purchase-settings-leadDays-box'), { target: { value: '25' } });
        await fireEvent.input(screen.getByTestId('purchase-settings-supplier-box'), {
            target: { value: 'Фабрика Юг' }
        });
        await sendForm(screen.getByTestId('purchase-settings-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(kept));
        expect(put).toHaveBeenCalledExactlyOnceWith(
            `/api/v1/purchase/products/${encodeURIComponent(PRODUCT)}/settings`,
            {
                leadDays: 25,
                pack: 12,
                supplier: 'Фабрика Юг'
            }
        );
        expect(screen.getByTestId('purchase-settings-leadDays-box')).toHaveValue('25');
    });

    it('sends «Не закупаю» once the owner ticked it', async () => {
        put.mockResolvedValue({ ok: true, data: purchaseDetailsOf() });
        draw();
        await openSection();

        await fireEvent.click(screen.getByTestId('purchase-settings-notBought-box'));
        await sendForm(screen.getByTestId('purchase-settings-form'));

        await waitFor(() => expect(put).toHaveBeenCalledTimes(1));
        expect(put.mock.calls[0]?.[1]).toMatchObject({ notBought: true });
    });

    it('sends nothing and words the refusal under the box for a number outside its limits', async () => {
        draw();
        await openSection();

        await fireEvent.input(screen.getByTestId('purchase-settings-coverDays-box'), { target: { value: '0' } });
        await sendForm(screen.getByTestId('purchase-settings-form'));

        await waitFor(() =>
            expect(screen.getByTestId('purchase-settings-coverDays-field')).toHaveTextContent(
                'Число вне допустимых границ'
            )
        );
        expect(put).not.toHaveBeenCalled();
    });

    it('words a refusal of the wyo server under the buttons and keeps what was typed', async () => {
        put.mockResolvedValue({ ok: false, status: 409, refusal: { code: 'purchase_no_keys' } });
        draw();
        await openSection();

        await fireEvent.input(screen.getByTestId('purchase-settings-leadDays-box'), { target: { value: '30' } });
        await sendForm(screen.getByTestId('purchase-settings-form'));

        await waitFor(() =>
            expect(screen.getByTestId('purchase-settings-error')).toHaveTextContent('нет ни штрихкода, ни артикула')
        );
        expect(screen.getByTestId('purchase-settings-leadDays-box')).toHaveValue('30');
    });

    it('follows the settings when they change somewhere else (a loaded file), and keeps what is typed while they do not', async () => {
        const { rerender } = render(PurchaseSettingsForm, {
            props: { lang: 'ru', productId: PRODUCT, settings: settingsViewOf(), onSaved: vi.fn() }
        });
        await openSection();
        await fireEvent.input(screen.getByTestId('purchase-settings-coverDays-box'), { target: { value: '45' } });

        await rerender({ settings: settingsViewOf() });
        await flushTicks();
        expect(screen.getByTestId('purchase-settings-coverDays-box')).toHaveValue('45');

        await rerender({ settings: settingsViewOf({ leadDays: { value: 30, own: true }, supplier: 'Фабрика Юг' }) });
        await flushTicks();
        expect(screen.getByTestId('purchase-settings-leadDays-box')).toHaveValue('30');
        expect(screen.getByTestId('purchase-settings-supplier-box')).toHaveValue('Фабрика Юг');
    });

    it('explains every setting behind its «?», with a worked example', async () => {
        draw();
        await openSection();

        for (const key of ['leadDays', 'coverDays', 'safetyDays', 'pack', 'supplier', 'notBought']) {
            await fireEvent.click(screen.getByTestId(`purchase-settings-${key}-help-button`));
            expect(screen.getByTestId(`purchase-settings-${key}-help-tooltip`), key).toHaveTextContent(
                /Например|Включите/
            );
        }
        await fireEvent.click(screen.getByTestId('purchase-settings-pack-help-button'));
        expect(screen.getByTestId('purchase-settings-pack-help-tooltip')).toHaveTextContent('12 × 12 = 144');
    });
});
