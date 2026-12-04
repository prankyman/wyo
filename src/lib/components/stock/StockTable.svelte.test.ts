import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { FOURTH_MARKETPLACE_CODE, MARKETPLACE_NAME, THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { numbersOf, placeOf, stockProductOf, stockRowOf } from '$test/support/stock';
import StockTable from './StockTable.svelte';

const ROWS = [
    stockRowOf({ numbers: numbersOf({ available: 1234, reserved: 5 }) }),
    stockRowOf({
        product: stockProductOf({ number: '12', article: '', name: '', size: '', barcodes: [] }),
        numbers: numbersOf({ available: undefined, reserved: 0 })
    })
];
const PROPS = {
    lang: 'ru',
    rows: ROWS,
    hrefOf: (row: { product: { number: string } }) => `/stock?row=${row.product.number}`,
    dataTest: 'table'
} as const;

/** A place's products with the numbers the place gives: one table for every kind of place, its columns from what the place has. */
describe('StockTable', () => {
    it('draws a column for the article, the product and each kind of number the place gives, and no other', () => {
        render(StockTable, { props: { ...PROPS, place: placeOf({ columns: ['available', 'reserved', 'total'] }) } });

        const headings = within(screen.getByTestId('table-table')).getAllByRole('columnheader');
        expect(headings.map((heading) => heading.textContent?.trim())).toEqual([
            'Артикул',
            'Товар',
            'Доступно',
            'В резерве',
            'Всего'
        ]);
    });

    it('draws only «Доступно» for a place that gives only that, so a number the marketplace does not give is no column of dashes', () => {
        render(StockTable, { props: { ...PROPS, place: placeOf({ columns: ['available'] }) } });

        expect(within(screen.getByTestId('table-table')).getAllByRole('columnheader')).toHaveLength(3);
        expect(screen.queryByTestId('table-reserved-help-button')).toBeNull();
    });

    it('gives each number column its «?» in the marketplace’s own words when it has them, and the shared words otherwise', async () => {
        render(StockTable, { props: { ...PROPS, place: placeOf({ columns: ['available', 'reserved'] }) } });

        await fireEvent.click(screen.getByTestId('table-available-help-button'));
        expect(screen.getByTestId('table-available-help-tooltip')).toHaveTextContent(MARKETPLACE_NAME);
        await fireEvent.click(screen.getByTestId('table-reserved-help-button'));
        expect(screen.getByTestId('table-reserved-help-tooltip')).toHaveTextContent(
            'Сколько единиц товара на этом складе уже заказали'
        );
        expect(screen.getByTestId('table-article-help-button')).toBeInTheDocument();
        expect(screen.getByTestId('table-product-help-button')).toBeInTheDocument();
    });

    it('draws each row with its article as the link to the row’s details, the product cell, and the numbers grouped, a dash for the one not given and the zero as 0', () => {
        render(StockTable, { props: { ...PROPS, place: placeOf({ columns: ['available', 'reserved'] }) } });

        const rows = within(screen.getByTestId('table-table')).getAllByTestId('table-row');
        expect(rows.map((row) => row.getAttribute('data-product-number'))).toEqual(['11', '12']);
        expect(within(rows[0]).getByTestId('table-link')).toHaveAttribute('href', '/stock?row=11');
        expect(within(rows[0]).getByTestId('table-link')).toHaveTextContent('DRESS-RED-42');
        expect(within(rows[0]).getByTestId('table-product-cell-first')).toHaveTextContent(
            'Платье красное · размер 42 · штрихкод 2040000000017'
        );
        expect(within(rows[0]).getByTestId('table-product-cell-first')).not.toHaveTextContent('артикул');
        expect(within(rows[0]).getByTestId('table-available').textContent?.replace(/\s/g, ' ').trim()).toBe('1 234');
        expect(within(rows[0]).getByTestId('table-reserved')).toHaveTextContent('5');
        expect(within(rows[1]).getByTestId('table-available')).toHaveTextContent('—');
        expect(within(rows[1]).getByTestId('table-reserved')).toHaveTextContent(/^0$/);
        expect(within(rows[1]).getByTestId('table-link')).toHaveTextContent('—');
        expect(within(rows[1]).getByTestId('table-product-cell-first')).toHaveTextContent('—');
    });

    it('marks the product cell of a card the marketplace blocked, and of no other', () => {
        render(StockTable, {
            props: {
                ...PROPS,
                rows: [
                    stockRowOf(),
                    stockRowOf({
                        product: stockProductOf({
                            marketplace: FOURTH_MARKETPLACE_CODE,
                            number: '12',
                            state: 'BLOCKED'
                        })
                    })
                ],
                place: placeOf({ marketplace: FOURTH_MARKETPLACE_CODE })
            }
        });

        const rows = within(screen.getByTestId('table-table')).getAllByTestId('table-row');
        expect(within(rows[0]).queryByTestId('table-product-cell-state-11')).toBeNull();
        expect(within(rows[1]).getByTestId('table-product-cell-state-12')).toHaveTextContent('Карточка заблокирована');
    });

    it('says that the marketplace named no product for the place when there is no row, and with the words it is given when it is given some', () => {
        render(StockTable, {
            props: {
                ...PROPS,
                rows: [],
                emptyKey: 'stock.empty.noProducts',
                place: placeOf({ marketplace: THIRD_MARKETPLACE_CODE })
            }
        });

        expect(screen.getByTestId('table-empty')).toHaveTextContent(
            'На этом складе маркетплейс не назвал ни одного товара'
        );
    });
});
