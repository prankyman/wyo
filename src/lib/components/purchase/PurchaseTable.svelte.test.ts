import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { purchaseRowOf, salesOf } from '$test/support/purchase';
import PurchaseTable from './PurchaseTable.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const hrefOf = (row: { id: string }) => `/purchase?row=${encodeURIComponent(row.id)}`;
const PROPS = { lang: 'ru' as const, today: '2026-12-03', hrefOf, dataTest: 'products' };

const rowOf = () => within(screen.getByTestId('products-table')).getByTestId('products-row');
const cellOf = (name: string) => within(rowOf()).getByTestId(`products-${name}`);

/** The list of «Закупка»: one row for a matched product with the numbers wyo counted, and a dash where it cannot count. */
describe('PurchaseTable', () => {
    it('draws a row for each product with its state, its numbers and a link that opens its details', () => {
        render(PurchaseTable, { props: { ...PROPS, products: [purchaseRowOf()] } });

        expect(within(rowOf()).getByTestId('products-product-cell-first')).toHaveTextContent(
            'Платье красное · артикул DRESS-RED-42 · штрихкод 2040000000017'
        );
        expect(within(rowOf()).getByTestId('products-state-badge')).toHaveTextContent('Пора заказать');
        expect(cellOf('speed')).toHaveTextContent('3,3');
        expect(cellOf('have')).toHaveTextContent('40');
        expect(cellOf('onTheWay')).toHaveTextContent(/^\s*0\s*$/);
        expect(cellOf('ordered')).toHaveTextContent('20');
        expect(cellOf('lasts')).toHaveTextContent('12 дней');
        expect(cellOf('orderBy')).toHaveTextContent('сегодня');
        expect(cellOf('buy')).toHaveTextContent('144');
        expect(spaced(cellOf('sum').textContent)).toContain('43 200,00 ₽');
        expect(within(cellOf('sum')).getByTestId('products-sum-amount-worked-out')).toBeInTheDocument();
        expect(cellOf('earliest')).toHaveTextContent('Коледино — 3 дня');
        expect(within(rowOf()).getByTestId('products-link')).toHaveAttribute('href', '/purchase?row=b%3A2040000000017');
    });

    it('writes a dash, never a 0, where wyo cannot count: a product with no sales has no speed, no days, no day to order by and nothing to buy', () => {
        const noSales = purchaseRowOf({
            state: 'noSales',
            urgent: false,
            sales: salesOf({ ordered: 0, cancelled: 0, units: 0, why: 'noSales' }),
            lasts: undefined,
            orderBy: undefined,
            buy: 0,
            sum: undefined,
            price: undefined,
            earliest: undefined
        });
        render(PurchaseTable, { props: { ...PROPS, products: [noSales] } });

        for (const name of ['speed', 'lasts', 'orderBy', 'buy', 'sum', 'earliest']) {
            expect(cellOf(name), name).toHaveTextContent(/^\s*—\s*$/);
        }
        // «В пути» is a number wyo reads (Plan 14), not one it counts from the speed: 0 is written as 0.
        expect(cellOf('onTheWay')).toHaveTextContent(/^\s*0\s*$/);
        expect(within(rowOf()).getByTestId('products-state-badge')).toHaveTextContent('Нет продаж');
    });

    it('says «нет себестоимости» in the sum of a product to buy that has no cost price, and «больше 365 дней» for a stock that lasts over a year', () => {
        const noPrice = purchaseRowOf({ state: 'soon', urgent: false, lasts: 400, sum: undefined, price: undefined });
        render(PurchaseTable, { props: { ...PROPS, products: [noPrice] } });

        expect(within(cellOf('sum')).getByTestId('products-no-price')).toHaveTextContent('нет себестоимости');
        expect(cellOf('lasts')).toHaveTextContent('больше 365 дней');
    });

    it('names the day to order by when it is not today, and marks the entries whose expected day has passed', () => {
        render(PurchaseTable, {
            props: {
                ...PROPS,
                products: [purchaseRowOf({ state: 'soon', urgent: false, orderBy: '2026-12-09', late: 2 })]
            }
        });

        expect(cellOf('orderBy')).toHaveTextContent('09 дек. 2026 г.');
        expect(within(cellOf('ordered')).getByTestId('products-late')).toHaveTextContent(
            'Срок поставки прошёл у 2 заказов'
        );
    });

    it('greys the row of a product the owner does not buy and shows its dash in «Купить»', () => {
        render(PurchaseTable, {
            props: { ...PROPS, products: [purchaseRowOf({ state: 'notBought', urgent: false, buy: 0 })] }
        });

        expect(rowOf()).toHaveClass('text-ink-400');
        expect(cellOf('buy')).toHaveTextContent('—');
    });

    it('explains every column in its «?», the speed and «Купить» with the plan’s numbers', async () => {
        render(PurchaseTable, { props: { ...PROPS, products: [purchaseRowOf()] } });

        for (const key of [
            'product',
            'state',
            'speed',
            'have',
            'onTheWay',
            'ordered',
            'lasts',
            'orderBy',
            'buy',
            'sum',
            'earliest'
        ]) {
            expect(screen.getByTestId(`products-${key}-help-button`), key).toBeInTheDocument();
        }
        await fireEvent.click(screen.getByTestId('products-buy-help-button'));
        expect(screen.getByTestId('products-buy-help-tooltip')).toHaveTextContent('продаётся 4 единицы товара в день');
        await fireEvent.click(screen.getByTestId('products-onTheWay-help-button'));
        expect(screen.getByTestId('products-onTheWay-help-tooltip')).toHaveTextContent(
            'на складе 20 единиц, ещё 50 в пути: wyo считает 70'
        );
    });

    it('says what to do when there is no product', () => {
        render(PurchaseTable, { props: { ...PROPS, products: [] } });

        expect(screen.getByTestId('products-empty')).toHaveTextContent('Товаров для закупки пока нет');
    });
});
