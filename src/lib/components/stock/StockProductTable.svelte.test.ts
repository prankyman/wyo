import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import {
    MARKETPLACE,
    FOURTH_MARKETPLACE_CODE,
    MARKETPLACE_CODE,
    SECOND_MARKETPLACE,
    SECOND_MARKETPLACE_CODE,
    SECOND_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { matchedOf, numbersOf, placeOf, realNumbersOf, stockProductOf } from '$test/support/stock';
import StockProductTable from './StockProductTable.svelte';

const TWO_PLACES = matchedOf({
    products: [
        stockProductOf({ barcodes: ['4601234567890'] }),
        stockProductOf({
            marketplace: SECOND_MARKETPLACE_CODE,
            accountId: 8,
            number: '777',
            article: 'DRESS-RED',
            barcodes: ['4601234567890']
        })
    ],
    places: [
        { place: placeOf({ warehouseName: 'Склад на Ленина' }), numbers: numbersOf({ available: 5 }) },
        {
            place: placeOf({
                id: 'oz-8-1',
                accountId: 8,
                accountName: 'Магазин платьев',
                marketplace: SECOND_MARKETPLACE_CODE,
                own: true,
                warehouseName: 'Хоругвино'
            }),
            numbers: numbersOf({ available: 7, reserved: 2 })
        }
    ],
    available: 12
});
const ALONE = matchedOf({
    products: [stockProductOf({ number: '12', article: 'HAT', name: 'Шапка', barcodes: [] })],
    places: [{ place: placeOf(), numbers: numbersOf({ available: 3 }) }],
    available: undefined
});
const PROPS = { lang: 'ru' as const, marketplaces: [MARKETPLACE, SECOND_MARKETPLACE], dataTest: 'products' };

/** The view «По товарам»: one row for a product however many marketplaces and places hold it, with every place and its numbers. */
describe('StockProductTable', () => {
    it('draws one row for a product found in two marketplaces, with each place, its marketplace, its account and its numbers, and the units available in all', () => {
        render(StockProductTable, { props: { ...PROPS, products: [TWO_PLACES] } });

        const rows = within(screen.getByTestId('products-table')).getAllByTestId('products-row');
        expect(rows).toHaveLength(1);
        const places = within(rows[0]).getAllByTestId('products-place');
        expect(places.map((place) => place.getAttribute('data-place-id'))).toEqual(['wh-7-501', 'oz-8-1']);
        expect(places[0]).toHaveTextContent('Склад на Ленина');
        expect(places[0]).toHaveTextContent('Магазин одежды');
        expect(places[1]).toHaveTextContent(SECOND_MARKETPLACE_NAME);
        expect(places[1]).toHaveTextContent('Магазин платьев');
        expect(places[1]).toHaveTextContent('Хоругвино');
        expect(within(places[0]).getByTestId('products-numbers-available')).toHaveTextContent('5');
        expect(within(places[1]).getByTestId('products-numbers-available')).toHaveTextContent('7');
        expect(within(places[1]).getByTestId('products-numbers-reserved')).toHaveTextContent('2');
        expect(within(rows[0]).getByTestId('products-available')).toHaveTextContent('12');
    });

    it('marks a card the marketplace blocked in the product cell', () => {
        render(StockProductTable, {
            props: {
                ...PROPS,
                products: [
                    matchedOf({
                        products: [stockProductOf({ marketplace: FOURTH_MARKETPLACE_CODE, state: 'BLOCKED' })],
                        places: [{ place: placeOf(), numbers: numbersOf({ available: 3 }) }]
                    })
                ]
            }
        });

        const row = screen.getAllByTestId('products-row')[0];
        expect(within(row).getByTestId('products-product-cell-state-11')).toHaveTextContent('Карточка заблокирована');
    });

    it('shows the product by its first marketplace product and counts the others in words, and gives the row no link', () => {
        render(StockProductTable, { props: { ...PROPS, products: [TWO_PLACES] } });

        const row = screen.getAllByTestId('products-row')[0];
        expect(within(row).getByTestId('products-product-cell-first')).toHaveTextContent(
            'Платье красное · размер 42 · артикул DRESS-RED-42 · штрихкод 4601234567890'
        );
        expect(within(row).getByTestId('products-product-cell-more')).toHaveTextContent('ещё товаров: 1');
        expect(within(row).queryByTestId('products-link')).toBeNull();
    });

    it('draws a dash for the units available in all when no place gives that number, and the rest of the row as it is', () => {
        render(StockProductTable, { props: { ...PROPS, products: [ALONE] } });

        const table = within(screen.getByTestId('products-table'));
        expect(table.getByTestId('products-available')).toHaveTextContent('—');
        expect(table.getByTestId('products-product-cell-first')).toHaveTextContent('Шапка · размер 42 · артикул HAT');
        expect(table.queryByTestId('products-product-cell-more')).toBeNull();
        expect(table.getAllByTestId('products-place')).toHaveLength(1);
    });

    it('explains in the product column’s «?» how products of different marketplaces become one, and the other two columns carry theirs', async () => {
        render(StockProductTable, { props: { ...PROPS, products: [TWO_PLACES] } });

        await fireEvent.click(screen.getByTestId('products-product-help-button'));
        expect(screen.getByTestId('products-product-help-tooltip')).toHaveTextContent(
            'wyo считает товары разных маркетплейсов одним товаром, когда у них общий штрихкод'
        );
        expect(screen.getByTestId('products-places-help-button')).toBeInTheDocument();
        expect(screen.getByTestId('products-available-help-button')).toBeInTheDocument();
        expect(MARKETPLACE_CODE).not.toBe(SECOND_MARKETPLACE_CODE);
    });

    it('says there is no product when the list is empty', () => {
        render(StockProductTable, { props: { ...PROPS, products: [], emptyKey: 'stock.empty.noProductsAnywhere' } });

        expect(screen.getByTestId('products-empty')).toHaveTextContent('Товаров пока нет');
    });

    it('shows each real warehouse the product is in under its places, with the number wyo counts once for it, and the note when its places name different numbers', () => {
        render(StockProductTable, {
            props: {
                ...PROPS,
                products: [{ ...TWO_PLACES, available: 7, reals: [realNumbersOf({ available: 7, different: true })] }]
            }
        });

        const real = within(screen.getAllByTestId('products-row')[0]).getByTestId('products-real');
        expect(real).toHaveTextContent('Один склад «Склад на Ленина»: доступно 7');
        expect(within(real).getByTestId('products-real-different')).toHaveTextContent('wyo берёт наибольшее, 7');
    });

    it('shows no real warehouse for a product that is in none', () => {
        render(StockProductTable, { props: { ...PROPS, products: [TWO_PLACES] } });

        expect(screen.queryByTestId('products-real')).toBeNull();
    });
});
