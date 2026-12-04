import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { formatDate } from '$lib/i18n/format-date';
import LearnedWarehouseList from './LearnedWarehouseList.svelte';
import type { TLearnedWarehouse, TShop } from './types';

const warehouse = (change: Partial<TLearnedWarehouse> = {}): TLearnedWarehouse => ({
    number: '7001',
    name: 'Север',
    fromOrder: '2026-12-03T12:00:00',
    ...change
});

const shop = (change: Partial<TShop> = {}): TShop => ({
    number: '21001',
    name: 'Одежда на Ленина',
    scheme: 'pickup',
    apiOff: false,
    inactive: false,
    ...change
});

/**
 * The warehouses an account learned from its orders, for a marketplace that gives no list of them: each with its name, its number
 * and the day of the first order that named it, and the mark of the one that is the place of a shop.
 */
describe('LearnedWarehouseList', () => {
    it('lists every warehouse with its name, its number and the day of its first order, under a heading with a «?»', () => {
        render(LearnedWarehouseList, {
            props: {
                lang: 'ru',
                warehouses: [warehouse(), warehouse({ number: '7002', name: 'Юг', fromOrder: '2026-12-04T09:30:00' })],
                shops: [],
                testId: 'learned'
            }
        });

        expect(screen.getByTestId('learned-heading')).toHaveTextContent('Склады, которые wyo узнал из заказов');
        expect(screen.getByTestId('learned-help-button')).toBeInTheDocument();
        const rows = within(screen.getByTestId('learned-list')).getAllByRole('listitem');
        expect(rows).toHaveLength(2);
        expect(rows[0]).toHaveTextContent('Север');
        expect(rows[0]).toHaveTextContent('номер 7001');
        expect(rows[0]).toHaveTextContent(`с ${formatDate('2026-12-03T12:00:00', 'ru')}`);
        expect(rows[1]).toHaveTextContent('Юг');
        expect(rows[1]).toHaveTextContent('номер 7002');
        expect(rows[1]).toHaveTextContent(`с ${formatDate('2026-12-04T09:30:00', 'ru')}`);
        expect(screen.queryByTestId('learned-shop-7001')).toBeNull();
    });

    it('says that a warehouse is the place of a shop, by the shop’s name, with a «?» that says what that means', () => {
        render(LearnedWarehouseList, {
            props: {
                lang: 'ru',
                warehouses: [warehouse({ shop: '21001' }), warehouse({ number: '7002', name: 'Юг' })],
                shops: [shop(), shop({ number: '21002', name: 'Склад курьеров' })],
                testId: 'learned'
            }
        });

        expect(screen.getByTestId('learned-shop-7001')).toHaveTextContent('Место магазина «Одежда на Ленина»');
        expect(screen.getByTestId('learned-shop-7001-help-button').getAttribute('aria-label')).toContain(
            'забирают в магазине «Одежда на Ленина»'
        );
        expect(screen.queryByTestId('learned-shop-7002')).toBeNull();
    });

    it('names a shop by its number when the account’s shops do not list it', () => {
        render(LearnedWarehouseList, {
            props: { lang: 'ru', warehouses: [warehouse({ shop: '21009' })], shops: [shop()], testId: 'learned' }
        });

        expect(screen.getByTestId('learned-shop-7001')).toHaveTextContent('Место магазина «21009»');
    });
});
