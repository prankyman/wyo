import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { MARKETPLACE, SECOND_MARKETPLACE } from '$test/support/marketplaces';
import { placeOf, realWarehouseOf, secondPlaceOf } from '$test/support/stock';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { post: vi.fn(), put: vi.fn(), delete: vi.fn() }
}));

import { api } from '$lib/api/api';
import RealWarehouseItem from './RealWarehouseItem.svelte';

const del = vi.mocked(api.delete);
const PLACES = [
    placeOf({ realId: 3, realName: 'Склад на Ленина' }),
    secondPlaceOf({ realId: 3, realName: 'Склад на Ленина' })
];
const props = (overrides: Record<string, unknown> = {}) => ({
    lang: 'ru' as const,
    warehouse: realWarehouseOf(),
    places: PLACES,
    marketplaces: [MARKETPLACE, SECOND_MARKETPLACE],
    onChanged: vi.fn(),
    ...overrides
});

afterEach(() => del.mockReset());

/** One real warehouse of the section: its name, its places, «Изменить» and «Разъединить». */
describe('RealWarehouseItem', () => {
    it('names the real warehouse and lists each of its places with its account and warehouse name', () => {
        render(RealWarehouseItem, { props: props() });

        expect(screen.getByTestId('stock-real-item-name')).toHaveTextContent('Склад на Ленина');
        const places = screen.getAllByTestId('stock-real-item-place');
        expect(places).toHaveLength(2);
        expect(places[0]).toHaveTextContent('Магазин одежды');
        expect(places[0]).toHaveTextContent('Склад на Ленина');
        expect(places[1]).toHaveTextContent('Магазин платьев');
        expect(places[1]).toHaveTextContent('Основной');
    });

    it('says so when a place of the real warehouse is no longer among the places the accounts list', () => {
        render(RealWarehouseItem, { props: props({ places: [PLACES[0]] }) });

        expect(screen.getAllByTestId('stock-real-item-place')).toHaveLength(2);
        expect(screen.getByTestId('stock-real-item-place-unknown')).toHaveTextContent(
            'Склад 9 аккаунта 8: wyo не нашла его среди складов аккаунтов'
        );
    });

    it('opens «Изменить» as the form of this warehouse, with its «?» on «Разъединить»', async () => {
        render(RealWarehouseItem, { props: props() });

        expect(screen.queryByTestId('stock-real-item-3-form')).toBeNull();
        await fireEvent.click(screen.getByTestId('stock-real-item-edit-open'));

        expect(screen.getByTestId('stock-real-item-3-form-name')).toHaveValue('Склад на Ленина');
        expect(screen.getByTestId('stock-real-item-split-help-button')).toBeInTheDocument();
    });

    it('splits the warehouse only after the owner confirms in a window, then tells the page', async () => {
        del.mockResolvedValue({ ok: true, data: undefined });
        const shown = props();
        render(RealWarehouseItem, { props: shown });

        await fireEvent.click(screen.getByTestId('stock-real-item-split'));
        expect(screen.getByTestId('stock-real-item-split-window')).toHaveTextContent(
            'Разъединить склад «Склад на Ленина»?'
        );
        expect(del).not.toHaveBeenCalled();
        await fireEvent.click(screen.getByTestId('stock-real-item-split-window-confirm'));

        await waitFor(() => expect(shown.onChanged).toHaveBeenCalledOnce());
        expect(del).toHaveBeenCalledExactlyOnceWith('/api/v1/stock/real-warehouses/3');
    });

    it('keeps the warehouse and words the wyo server’s refusal when the split is refused', async () => {
        del.mockResolvedValue({ ok: false, status: 404, refusal: { code: 'not_found' } });
        const shown = props();
        render(RealWarehouseItem, { props: shown });

        await fireEvent.click(screen.getByTestId('stock-real-item-split'));
        await fireEvent.click(screen.getByTestId('stock-real-item-split-window-confirm'));

        await waitFor(() =>
            expect(
                within(screen.getByTestId('stock-real-item')).getByTestId('stock-real-item-answer-error')
            ).toBeInTheDocument()
        );
        expect(shown.onChanged).not.toHaveBeenCalled();
    });
});
