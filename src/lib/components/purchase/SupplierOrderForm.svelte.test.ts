import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { purchaseDetailsOf } from '$test/support/purchase';
import { sendForm } from '$test/support/superform-answer';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { post: vi.fn() }
}));

import { api } from '$lib/api/api';
import SupplierOrderForm from './SupplierOrderForm.svelte';

const post = vi.mocked(api.post);
const PRODUCT = 'b:2040000000017';

afterEach(() => post.mockReset());

function draw(units: number | null = 144, onSaved = vi.fn()): void {
    render(SupplierOrderForm, {
        props: { lang: 'ru', productId: PRODUCT, units: units ?? undefined, expectedOn: '2026-12-24', onSaved }
    });
}

/** «Заказал»: one entry of «Заказано у поставщика», with the units of «Купить» and the day of the delivery put in beforehand. */
describe('SupplierOrderForm', () => {
    it('starts with the units of «Купить», the day the delivery is expected and an empty note', () => {
        draw();

        expect(screen.getByTestId('purchase-order-units-box')).toHaveValue('144');
        expect(screen.getByTestId('purchase-order-expectedOn-box')).toHaveValue('2026-12-24');
        expect(screen.getByTestId('purchase-order-note-box')).toHaveValue('');
    });

    it('starts with an empty units box for a product with nothing to buy', () => {
        draw(null);
        expect(screen.getByTestId('purchase-order-units-box')).toHaveValue('');
        cleanup();
        draw(0);

        expect(screen.getByTestId('purchase-order-units-box')).toHaveValue('');
    });

    it('sends the units, the day and the note, and tells the page the product as the wyo server counted it', async () => {
        const kept = purchaseDetailsOf();
        post.mockResolvedValue({ ok: true, data: kept });
        const onSaved = vi.fn();
        draw(144, onSaved);

        await fireEvent.input(screen.getByTestId('purchase-order-units-box'), { target: { value: '120' } });
        await fireEvent.input(screen.getByTestId('purchase-order-note-box'), { target: { value: 'Счёт 14' } });
        await sendForm(screen.getByTestId('purchase-order'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(kept));
        expect(post).toHaveBeenCalledExactlyOnceWith(
            `/api/v1/purchase/products/${encodeURIComponent(PRODUCT)}/orders`,
            {
                units: 120,
                expectedOn: '2026-12-24',
                note: 'Счёт 14'
            }
        );
    });

    it('leaves the note out when it is empty', async () => {
        post.mockResolvedValue({ ok: true, data: purchaseDetailsOf() });
        draw();

        await sendForm(screen.getByTestId('purchase-order'));

        await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
        expect(post.mock.calls[0]?.[1]).toEqual({ units: 144, expectedOn: '2026-12-24' });
    });

    it('requires the units: an empty box sends nothing and says so', async () => {
        draw(null);

        await sendForm(screen.getByTestId('purchase-order'));

        await waitFor(() =>
            expect(screen.getByTestId('purchase-order-units-field')).toHaveTextContent('Это поле нужно заполнить.')
        );
        expect(post).not.toHaveBeenCalled();
    });

    it('sends nothing for zero units, which are not an order', async () => {
        draw(null);

        await fireEvent.input(screen.getByTestId('purchase-order-units-box'), { target: { value: '0' } });
        await sendForm(screen.getByTestId('purchase-order'));

        await waitFor(() =>
            expect(screen.getByTestId('purchase-order-units-field')).toHaveTextContent('Число вне допустимых границ')
        );
        expect(post).not.toHaveBeenCalled();
    });

    it('words the wyo server’s refusal under the form and keeps what was typed', async () => {
        post.mockResolvedValue({ ok: false, status: 409, refusal: { code: 'purchase_no_keys' } });
        draw();

        await fireEvent.input(screen.getByTestId('purchase-order-note-box'), { target: { value: 'Счёт 14' } });
        await sendForm(screen.getByTestId('purchase-order'));

        await waitFor(() =>
            expect(screen.getByTestId('purchase-order-answer-error')).toHaveTextContent('нет ни штрихкода, ни артикула')
        );
        expect(screen.getByTestId('purchase-order-note-box')).toHaveValue('Счёт 14');
    });

    it('explains the three boxes behind their «?» with a worked example', async () => {
        draw();

        for (const key of ['units', 'expectedOn', 'note']) {
            await fireEvent.click(screen.getByTestId(`purchase-order-${key}-help-button`));
            expect(screen.getByTestId(`purchase-order-${key}-help-tooltip`), key).toHaveTextContent(/wyo/);
        }
        await fireEvent.click(screen.getByTestId('purchase-order-units-help-button'));
        expect(screen.getByTestId('purchase-order-units-help-tooltip')).toHaveTextContent(
            'wyo предлагала купить 144, а вы заказали 120: впишите 120'
        );
    });
});
