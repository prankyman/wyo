import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { realNumbersOf } from '$test/support/stock';
import StockRealNumbers from './StockRealNumbers.svelte';

/** A product's units in one real warehouse, in the row of «По товарам». */
describe('StockRealNumbers', () => {
    it('names the real warehouse with the units «Доступно» it counts, and gives the number a «?»', () => {
        render(StockRealNumbers, { props: { lang: 'ru', real: realNumbersOf() } });

        expect(screen.getByTestId('stock-real-numbers-line')).toHaveTextContent(
            'Один склад «Склад на Ленина»: доступно 10'
        );
        expect(screen.getByTestId('stock-real-numbers-help-button')).toBeInTheDocument();
        expect(screen.queryByTestId('stock-real-numbers-different')).toBeNull();
    });

    it('says wyo takes the largest number when the places of the real warehouse name different ones', () => {
        render(StockRealNumbers, { props: { lang: 'ru', real: realNumbersOf({ different: true }) } });

        expect(screen.getByTestId('stock-real-numbers-different')).toHaveTextContent(
            'Маркетплейсы называют разные числа: wyo берёт наибольшее, 10. Обычно разница значит, что одному маркетплейсу число ещё не сообщили.'
        );
    });

    it('shows no number and no note when none of its places names «Доступно»: wyo makes none up', () => {
        render(StockRealNumbers, {
            props: { lang: 'ru', real: realNumbersOf({ available: undefined, different: true }) }
        });

        expect(screen.getByTestId('stock-real-numbers-line')).toHaveTextContent(
            'ни один из его складов не назвал число «Доступно»'
        );
        expect(screen.queryByTestId('stock-real-numbers-different')).toBeNull();
    });
});
