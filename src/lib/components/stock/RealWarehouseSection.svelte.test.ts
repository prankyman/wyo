import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { MARKETPLACE, SECOND_MARKETPLACE } from '$test/support/marketplaces';
import { placeOf, realWarehouseOf, secondPlaceOf } from '$test/support/stock';
import RealWarehouseSection from './RealWarehouseSection.svelte';

const props = (overrides: Record<string, unknown> = {}) => ({
    lang: 'ru' as const,
    places: [placeOf(), secondPlaceOf()],
    marketplaces: [MARKETPLACE, SECOND_MARKETPLACE],
    warehouses: [],
    onChanged: vi.fn(),
    ...overrides
});

/** «Один склад у нескольких маркетплейсов»: the lesson, the real warehouses already joined and the way to join more. */
describe('RealWarehouseSection', () => {
    it('arrives closed with its name, its «?» and the count of what is joined beside the name', () => {
        render(RealWarehouseSection, { props: props({ warehouses: [realWarehouseOf()] }) });

        expect(screen.getByTestId('stock-real')).not.toHaveAttribute('open');
        expect(screen.getByTestId('stock-real-heading')).toHaveTextContent('Один склад у нескольких маркетплейсов');
        expect(screen.getByTestId('stock-real-help-button')).toBeInTheDocument();
        expect(screen.getByTestId('stock-real')).toHaveTextContent('Объединено складов: 1');
    });

    it('teaches the problem with the numbers 10 + 10 + 10 = 30 and says nothing is joined yet', () => {
        render(RealWarehouseSection, { props: props() });

        expect(screen.getByTestId('stock-real-note')).toHaveTextContent('10 + 10 + 10 = 30');
        expect(screen.getByTestId('stock-real-none')).toHaveTextContent('не объединили ни одного склада');
        expect(screen.queryByTestId('stock-real-item')).toBeNull();
    });

    it('draws one item for each real warehouse, with the form to join more closed behind «Объединить склады»', async () => {
        render(RealWarehouseSection, {
            props: props({ warehouses: [realWarehouseOf(), realWarehouseOf({ id: 4, name: 'Склад на Мира' })] })
        });

        const items = screen.getAllByTestId('stock-real-item');
        expect(items).toHaveLength(2);
        expect(items[1]).toHaveTextContent('Склад на Мира');
        expect(screen.queryByTestId('stock-real-none')).toBeNull();
        expect(screen.queryByTestId('stock-real-join-form')).toBeNull();
        await fireEvent.click(screen.getByTestId('stock-real-join-open'));
        expect(screen.getByTestId('stock-real-join-form-name')).toHaveValue('');
        expect(screen.getAllByTestId('stock-real-join-form-place')).toHaveLength(2);
    });
});
