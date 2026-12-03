import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { supplierOrderOf } from '$test/support/purchase';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { post: vi.fn(), delete: vi.fn() }
}));

import { api } from '$lib/api/api';
import SupplierOrderItem from './SupplierOrderItem.svelte';
import type { TSupplierOrder } from './types';

const post = vi.mocked(api.post);
const remove = vi.mocked(api.delete);

afterEach(() => {
    post.mockReset();
    remove.mockReset();
});

function draw(order: TSupplierOrder = supplierOrderOf(), today = '2026-12-03', onChanged = vi.fn()): void {
    render(SupplierOrderItem, { props: { lang: 'ru', order, today, onChanged } });
}

/** One entry of «Заказано у поставщика»: its units, its expected day and note, «Пришло» and «Удалить». */
describe('SupplierOrderItem', () => {
    it('shows the units, the expected day and the note, and no reminder while the day has not passed', () => {
        draw();

        expect(screen.getByTestId('purchase-order-item-units')).toHaveTextContent('Заказано единиц товара: 20');
        expect(screen.getByTestId('purchase-order-item-expected')).toHaveTextContent('Ожидается: 10 дек. 2026 г.');
        expect(screen.getByTestId('purchase-order-item-note')).toHaveTextContent('Заметка: Счёт 14');
        expect(screen.queryByTestId('purchase-order-item-late')).toBeNull();
    });

    it('leaves the note out when there is none', () => {
        draw(supplierOrderOf({ note: '' }));

        expect(screen.queryByTestId('purchase-order-item-note')).toBeNull();
    });

    it('does not remind on the expected day itself', () => {
        draw(supplierOrderOf({ expectedOn: '2026-12-03' }), '2026-12-03');

        expect(screen.queryByTestId('purchase-order-item-late')).toBeNull();
    });

    it('reminds, with the days counted in the right form, once the expected day has passed', () => {
        draw(supplierOrderOf({ expectedOn: '2026-11-30' }), '2026-12-03');

        expect(screen.getByTestId('purchase-order-item-late')).toHaveTextContent(
            'Срок прошёл 3 дня назад — товар пришёл? Нажмите «Пришло».'
        );
    });

    it('says one day for one day late', () => {
        draw(supplierOrderOf({ expectedOn: '2026-12-02' }), '2026-12-03');

        expect(screen.getByTestId('purchase-order-item-late')).toHaveTextContent('Срок прошёл 1 день назад');
    });

    it('asks before «Пришло» and, when the goods went to a warehouse no marketplace knows, adds them to «На моём складе»', async () => {
        post.mockResolvedValue({ ok: true, data: undefined });
        const onChanged = vi.fn();
        draw(supplierOrderOf(), '2026-12-03', onChanged);

        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived'));
        expect(screen.getByTestId('purchase-order-item-arrived-window')).toHaveTextContent(
            'Заказано единиц товара: 20'
        );
        expect(post).not.toHaveBeenCalled();
        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived-add'));
        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived-window-confirm'));

        await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/purchase/orders/5/arrived', { addToMine: true });
    });

    it('does not add the units to «На моём складе» unless the owner ticks it', async () => {
        post.mockResolvedValue({ ok: true, data: undefined });
        draw();

        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived'));
        expect(screen.getByTestId('purchase-order-item-arrived-add')).not.toBeChecked();
        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived-window-confirm'));

        await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
        expect(post.mock.calls[0]?.[1]).toEqual({ addToMine: false });
    });

    it('explains the tick box behind its «?», with the example of 30 and 50 units', async () => {
        draw();

        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived'));
        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived-add-help-button'));

        expect(screen.getByTestId('purchase-order-item-arrived-add-help-tooltip')).toHaveTextContent(
            'станет 30 + 50 = 80'
        );
    });

    it('keeps «Пришло» open and words the refusal when the wyo server refuses', async () => {
        post.mockResolvedValue({ ok: false, status: 404, refusal: { code: 'not_found' } });
        const onChanged = vi.fn();
        draw(supplierOrderOf(), '2026-12-03', onChanged);

        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived'));
        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived-window-confirm'));

        await waitFor(() => expect(screen.getByTestId('purchase-order-item-arrived-answer-error')).toBeInTheDocument());
        expect(onChanged).not.toHaveBeenCalled();
        expect(screen.getByTestId('purchase-order-item-arrived-window')).toBeInTheDocument();
    });

    it('deletes the entry only after the question is answered, and tells the page', async () => {
        remove.mockResolvedValue({ ok: true, data: undefined });
        const onChanged = vi.fn();
        draw(supplierOrderOf(), '2026-12-03', onChanged);

        await fireEvent.click(screen.getByTestId('purchase-order-item-delete'));
        expect(remove).not.toHaveBeenCalled();
        expect(screen.getByTestId('purchase-order-item-delete-window')).toHaveTextContent('Заказано единиц товара: 20');
        await fireEvent.click(screen.getByTestId('purchase-order-item-delete-window-confirm'));

        await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
        expect(remove).toHaveBeenCalledExactlyOnceWith('/api/v1/purchase/orders/5');
    });

    it('does not delete when the question is answered «Отмена»', async () => {
        draw();

        await fireEvent.click(screen.getByTestId('purchase-order-item-delete'));
        await fireEvent.click(screen.getByTestId('purchase-order-item-delete-window-cancel'));

        expect(remove).not.toHaveBeenCalled();
    });

    it('explains both buttons behind their «?»', async () => {
        draw();

        await fireEvent.click(screen.getByTestId('purchase-order-item-arrived-help-button'));
        expect(screen.getByTestId('purchase-order-item-arrived-help-tooltip')).toHaveTextContent(
            'перестанет считать его заказанным'
        );
        await fireEvent.click(screen.getByTestId('purchase-order-item-delete-help-button'));
        expect(screen.getByTestId('purchase-order-item-delete-help-tooltip')).toHaveTextContent(
            'Заказ у поставщика это не отменяет'
        );
    });
});
