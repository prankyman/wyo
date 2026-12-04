import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { FOURTH_MARKETPLACE_CODE, MARKETPLACE_CODE } from '$test/support/marketplaces';
import ShopList from './ShopList.svelte';
import type { TLearnedWarehouse, TShop } from './types';

const shop = (change: Partial<TShop> = {}): TShop => ({
    number: '21001',
    name: 'Одежда на Ленина',
    scheme: 'FBS',
    apiOff: false,
    inactive: false,
    ...change
});

const learned = (change: Partial<TLearnedWarehouse> = {}): TLearnedWarehouse => ({
    number: '7001',
    name: 'Север',
    fromOrder: '2026-12-01T12:00:00',
    ...change
});

/**
 * The shops of one account: each with its name, its number and its scheme, its address, the warning of a shop whose API the
 * marketplace switched off, the mark of a shop the seller switched off in the marketplace's cabinet, and — for a marketplace that
 * learns the seller's warehouses from orders — the note of a shop no order has named yet.
 */
describe('ShopList', () => {
    it('lists every shop with its name, its number and its scheme in the schemes’ own words, under a heading with a «?»', () => {
        render(ShopList, {
            props: {
                lang: 'ru',
                shops: [shop(), shop({ number: '21002', name: 'Склад курьеров', scheme: 'FBY' })],
                testId: 'shops'
            }
        });

        expect(screen.getByTestId('shops-heading')).toHaveTextContent('Магазины аккаунта');
        expect(screen.getByTestId('shops-help-button')).toBeInTheDocument();
        const rows = within(screen.getByTestId('shops-list')).getAllByRole('listitem');
        expect(rows).toHaveLength(2);
        expect(rows[0]).toHaveTextContent('Одежда на Ленина');
        expect(rows[0]).toHaveTextContent('номер 21001');
        expect(within(rows[0]).getByTestId('shops-scheme-21001')).toHaveTextContent('FBS');
        expect(within(rows[1]).getByTestId('shops-scheme-21002')).toHaveTextContent('FBY');
        expect(screen.queryByTestId('shops-api-off-21001')).toBeNull();
    });

    it('says «API магазина выключен» with a «?» beside the shop whose API the marketplace switched off, and only beside it', () => {
        render(ShopList, {
            props: {
                lang: 'ru',
                shops: [shop(), shop({ number: '21002', name: 'Склад курьеров', apiOff: true })],
                testId: 'shops'
            }
        });

        expect(screen.getByTestId('shops-api-off-21002')).toHaveTextContent('API магазина выключен');
        expect(screen.getByTestId('shops-api-off-21002')).toHaveClass('bg-warn-50');
        expect(screen.getByTestId('shops-api-off-21002-help-button').getAttribute('aria-label')).toContain(
            'wyo не читает его заказы'
        );
        expect(screen.queryByTestId('shops-api-off-21001')).toBeNull();
    });

    it('writes a scheme the interface has no words for as the marketplace wrote it', () => {
        render(ShopList, { props: { lang: 'ru', shops: [shop({ scheme: 'NEWSCHEME' })], testId: 'shops' } });

        expect(screen.getByTestId('shops-scheme-21001')).toHaveTextContent('NEWSCHEME');
        expect(screen.queryByTestId('shops-scheme-21001-help-button')).toBeNull();
    });

    it('says «Выключен в кабинете» with a «?» beside the shop the seller switched off in the cabinet, and only beside it', () => {
        render(ShopList, {
            props: {
                lang: 'ru',
                shops: [shop(), shop({ number: '21002', name: 'Склад курьеров', inactive: true })],
                testId: 'shops'
            }
        });

        expect(screen.getByTestId('shops-inactive-21002')).toHaveTextContent('Выключен в кабинете');
        expect(screen.getByTestId('shops-inactive-21002')).toHaveClass('bg-warn-50');
        expect(screen.getByTestId('shops-inactive-21002-help-button').getAttribute('aria-label')).toContain(
            'покупатели не могут забирать в нём заказы'
        );
        expect(screen.queryByTestId('shops-inactive-21001')).toBeNull();
    });

    it('writes the address under the name of a shop that has one, and nothing for a shop that has none', () => {
        render(ShopList, {
            props: {
                lang: 'ru',
                shops: [shop({ address: 'Москва, ул. Ленина, 5' }), shop({ number: '21002', name: 'Склад курьеров' })],
                testId: 'shops'
            }
        });

        expect(screen.getByTestId('shops-address-21001')).toHaveTextContent('Москва, ул. Ленина, 5');
        expect(screen.queryByTestId('shops-address-21002')).toBeNull();
    });

    describe('for a marketplace that learns the seller’s warehouses from orders', () => {
        it('says that the stock waits for the first order of a shop no learned warehouse names, and of no other shop', () => {
            render(ShopList, {
                props: {
                    lang: 'ru',
                    marketplace: FOURTH_MARKETPLACE_CODE,
                    learnedWarehouses: [learned({ shop: '21001' }), learned({ number: '7002', name: 'Юг' })],
                    shops: [shop(), shop({ number: '21002', name: 'Склад курьеров' })],
                    testId: 'shops'
                }
            });

            expect(screen.queryByTestId('shops-stock-pending-21001')).toBeNull();
            expect(screen.getByTestId('shops-stock-pending-21002')).toHaveTextContent(
                'Остатки появятся после первого заказа из этого магазина'
            );
        });

        it('says it of every shop while no warehouse has been learned yet', () => {
            render(ShopList, {
                props: {
                    lang: 'ru',
                    marketplace: FOURTH_MARKETPLACE_CODE,
                    learnedWarehouses: [],
                    shops: [shop(), shop({ number: '21002', name: 'Склад курьеров' })],
                    testId: 'shops'
                }
            });

            expect(screen.getByTestId('shops-stock-pending-21001')).toBeInTheDocument();
            expect(screen.getByTestId('shops-stock-pending-21002')).toBeInTheDocument();
        });

        it('says nothing when the marketplace has no text of its own for it', () => {
            render(ShopList, {
                props: {
                    lang: 'ru',
                    marketplace: MARKETPLACE_CODE,
                    learnedWarehouses: [],
                    shops: [shop()],
                    testId: 'shops'
                }
            });

            expect(screen.queryByTestId('shops-stock-pending-21001')).toBeNull();
        });
    });

    it('says nothing of a waiting stock when the marketplace lists its warehouses itself', () => {
        render(ShopList, {
            props: { lang: 'ru', marketplace: FOURTH_MARKETPLACE_CODE, shops: [shop()], testId: 'shops' }
        });

        expect(screen.queryByTestId('shops-stock-pending-21001')).toBeNull();
    });
});
