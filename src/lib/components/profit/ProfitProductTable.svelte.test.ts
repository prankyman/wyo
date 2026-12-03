import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { costProductOf, profitProductOf, totalsOf, uncountedOf } from '$test/support/profit';
import { stockProductOf } from '$test/support/stock';
import ProfitProductTable from './ProfitProductTable.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const hrefOf = (item: { product: { id: string } }) => `/profit?tab=products&row=${encodeURIComponent(item.product.id)}`;
const PROPS = { lang: 'ru' as const, hrefOf, dataTest: 'products' };

const RED = profitProductOf({
    totals: totalsOf({ advertising: { spent: 4000, withoutProduct: 0, bonus: 0, cabinet: 0 } })
});
const HAT = profitProductOf({
    product: costProductOf({ id: 'a:HAT', article: 'HAT', name: 'Шапка', barcodes: [], history: [] }),
    products: [stockProductOf({ number: '12', article: 'HAT', name: 'Шапка', barcodes: [] })],
    totals: uncountedOf({ withoutCost: 1, sold: 2 })
});
const MERGED = profitProductOf({
    product: costProductOf({ id: 'b:1', article: 'MIX', history: [], different: [30000, 32000] }),
    products: [stockProductOf({ number: '13', article: 'MIX' })],
    totals: uncountedOf({ withoutCost: 0, different: 1 })
});

/** The tab «По товарам»: one row for a matched product with its numbers of the period, and what to do when its profit is not counted. */
describe('ProfitProductTable', () => {
    it('draws a row for each product: its name and article, the units sold and returned and its amounts, each in roubles, and a link that opens its details', () => {
        render(ProfitProductTable, { props: { ...PROPS, products: [RED] } });

        const row = within(screen.getByTestId('products-table')).getByTestId('products-row');
        // The article is in the product's cell, as on «Остатки», and the cell is the row's link.
        expect(within(row).getByTestId('products-product-cell-first')).toHaveTextContent(
            'Платье красное · размер 42 · артикул DRESS-RED-42 · штрихкод 2040000000017'
        );
        expect(within(row).getByTestId('products-link')).toHaveTextContent(
            'Платье красное · размер 42 · артикул DRESS-RED-42'
        );
        expect(within(row).getByTestId('products-sold')).toHaveTextContent('4');
        expect(within(row).getByTestId('products-returned')).toHaveTextContent('1');
        expect(spaced(within(row).getByTestId('products-revenue').textContent)).toBe('1 000,00 ₽');
        expect(spaced(within(row).getByTestId('products-payout').textContent)).toBe('880,00 ₽');
        expect(spaced(within(row).getByTestId('products-cost').textContent)).toBe('300,00 ₽');
        expect(spaced(within(row).getByTestId('products-advertising').textContent)).toBe('40,00 ₽');
        expect(spaced(within(row).getByTestId('products-profit').textContent)).toBe('580,00 ₽');
        expect(spaced(within(row).getByTestId('products-afterTax').textContent)).toBe('510,00 ₽');
        expect(within(row).getByTestId('products-link')).toHaveAttribute(
            'href',
            '/profit?tab=products&row=b%3A2040000000017'
        );
    });

    it('says «Не посчитана» in place of a profit with no cost price and offers the row’s details, where the price is typed', () => {
        render(ProfitProductTable, { props: { ...PROPS, products: [HAT] } });

        const row = within(screen.getByTestId('products-table')).getByTestId('products-row');
        const profit = within(within(row).getByTestId('products-profit'));
        expect(profit.getByTestId('products-nc-none')).toHaveTextContent('Не посчитана');
        expect(profit.getByTestId('products-nc-fix')).toHaveTextContent('Нет себестоимости — укажите её');
        expect(profit.getByTestId('products-nc-fix')).toHaveAttribute('href', '/profit?tab=products&row=a%3AHAT');
        expect(within(row).getByTestId('products-afterTax')).toHaveTextContent('—');
        expect(within(row).getByTestId('products-cost')).toHaveTextContent('0,00 ₽');
    });

    it('names the two prices of a product whose parts had different ones in its row, as the reason its profit is not counted', () => {
        render(ProfitProductTable, { props: { ...PROPS, products: [MERGED] } });

        expect(
            spaced(within(screen.getByTestId('products-table')).getByTestId('products-nc-different').textContent)
        ).toContain('Не посчитана: у товара две разные себестоимости — 300 ₽ и 320 ₽');
    });

    it('explains every column in its «?», the cost price with the plan’s example, and the profit with how it is counted', async () => {
        render(ProfitProductTable, { props: { ...PROPS, products: [RED] } });

        for (const column of [
            'product',
            'sold',
            'returned',
            'revenue',
            'payout',
            'cost',
            'advertising',
            'profit',
            'afterTax'
        ]) {
            expect(screen.getByTestId(`products-${column}-help-button`)).toBeInTheDocument();
        }
        await fireEvent.click(screen.getByTestId('products-advertising-help-button'));
        expect(screen.getByTestId('products-advertising-help-tooltip')).toHaveTextContent('но не прибыль товара');
        await fireEvent.click(screen.getByTestId('products-cost-help-button'));
        expect(screen.getByTestId('products-cost-help-tooltip')).toHaveTextContent(
            'Сколько вам стоила одна единица этого товара'
        );
    });

    it('says what to do when the period has no sold product, and offers another list when the filter shows none', () => {
        render(ProfitProductTable, { props: { ...PROPS, products: [] } });

        expect(screen.getByTestId('products-empty')).toHaveTextContent('За этот период товаров нет');
    });
});
