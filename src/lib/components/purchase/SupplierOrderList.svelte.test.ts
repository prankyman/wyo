import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { purchaseDetailsOf, supplierOrderOf } from '$test/support/purchase';
import { sendForm } from '$test/support/superform-answer';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { post: vi.fn(), delete: vi.fn() }
}));

import { api } from '$lib/api/api';
import SupplierOrderList from './SupplierOrderList.svelte';
import type { TSupplierOrder } from './types';

const post = vi.mocked(api.post);

afterEach(() => post.mockReset());

function draw(orders: TSupplierOrder[], extra: Record<string, unknown> = {}): void {
    render(SupplierOrderList, {
        props: {
            lang: 'ru',
            productId: 'b:2040000000017',
            orders,
            today: '2026-12-03',
            buy: 144,
            leadDays: 21,
            onSaved: vi.fn(),
            onChanged: vi.fn(),
            ...extra
        }
    });
}

/** «Заказано у поставщика» of one product: its open entries and «Заказал». */
describe('SupplierOrderList', () => {
    it('lists the open entries and none of the entries that arrived', () => {
        draw([
            supplierOrderOf({ id: 5, units: 20 }),
            supplierOrderOf({ id: 6, units: 50, state: 'arrived' }),
            supplierOrderOf({ id: 7, units: 30, expectedOn: '2026-12-20' })
        ]);

        const items = screen.getAllByTestId('purchase-orders-item');
        expect(items.map((item) => item.dataset.orderId)).toEqual(['5', '7']);
    });

    it('says what to press when nothing is ordered', () => {
        draw([]);

        expect(screen.getByTestId('purchase-orders-none')).toHaveTextContent(
            'Когда вы закажете товар, нажмите «Заказал»'
        );
        expect(screen.queryByTestId('purchase-orders-item')).toBeNull();
    });

    it('says the same when every entry has arrived', () => {
        draw([supplierOrderOf({ state: 'arrived' })]);

        expect(screen.getByTestId('purchase-orders-none')).toBeInTheDocument();
    });

    it('opens «Заказал» with the units of «Купить» and the day today plus the delivery, and adds the entry', async () => {
        const kept = purchaseDetailsOf();
        post.mockResolvedValue({ ok: true, data: kept });
        const onSaved = vi.fn();
        draw([], { onSaved });

        await fireEvent.click(screen.getByTestId('purchase-orders-add-open'));
        expect(screen.getByTestId('purchase-orders-add-units-box')).toHaveValue('144');
        expect(screen.getByTestId('purchase-orders-add-expectedOn-box')).toHaveValue('2026-12-24');
        await sendForm(screen.getByTestId('purchase-orders-add'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(kept));
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/purchase/products/b%3A2040000000017/orders', {
            units: 144,
            expectedOn: '2026-12-24'
        });
    });

    it('closes «Заказал» after the entry is added and says so beside the button', async () => {
        post.mockResolvedValue({ ok: true, data: purchaseDetailsOf() });
        draw([]);

        await fireEvent.click(screen.getByTestId('purchase-orders-add-open'));
        await sendForm(screen.getByTestId('purchase-orders-add'));

        await waitFor(() => expect(screen.getByTestId('purchase-orders-add-open')).toBeInTheDocument());
        expect(screen.getByTestId('purchase-orders-adding-saved')).toBeInTheDocument();
    });

    it('draws «Заказал» without a number of units for a product with nothing to buy', async () => {
        draw([], { buy: undefined });

        await fireEvent.click(screen.getByTestId('purchase-orders-add-open'));

        expect(screen.getByTestId('purchase-orders-add-units-box')).toHaveValue('');
    });

    it('tells the page when an entry arrives or is deleted', async () => {
        post.mockResolvedValue({ ok: true, data: undefined });
        const onChanged = vi.fn();
        draw([supplierOrderOf()], { onChanged });

        await fireEvent.click(screen.getByTestId('purchase-orders-item-arrived'));
        await fireEvent.click(screen.getByTestId('purchase-orders-item-arrived-window-confirm'));

        await waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    });

    it('explains the block behind its «?»', async () => {
        draw([]);

        await fireEvent.click(screen.getByTestId('purchase-orders-help-button'));

        expect(screen.getByTestId('purchase-orders-help-tooltip')).toHaveTextContent('Если забыть нажать «Пришло»');
    });
});
