import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import MoneyAmount from './MoneyAmount.svelte';

/** One amount of money as the interface shows it: formatted for Russian, «—» when empty, marked when preliminary or worked out. */
const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');

describe('MoneyAmount', () => {
    it.each([
        [123450, '1 234,50 ₽'],
        [5, '0,05 ₽'],
        [0, '0,00 ₽'],
        [-123456, '-1 234,56 ₽']
    ])('draws %i kopecks as %s, in roubles', (amount, expected) => {
        render(MoneyAmount, { props: { amount, testid: 'amount' } });

        expect(spaced(screen.getByTestId('amount').textContent)).toBe(expected);
        expect(screen.queryByTestId('amount-preliminary')).toBeNull();
        expect(screen.queryByTestId('amount-worked-out')).toBeNull();
    });

    it.each([[null], [undefined]])(
        'draws «—» for an amount that is %s, and no mark even when asked for one',
        (amount) => {
            render(MoneyAmount, { props: { amount, preliminary: true, workedOut: true, testid: 'amount' } });

            expect(screen.getByTestId('amount')).toHaveTextContent('—');
            expect(screen.queryByTestId('amount-preliminary')).toBeNull();
            expect(screen.queryByTestId('amount-worked-out')).toBeNull();
        }
    );

    it('writes the code of a currency other than the rouble after the amount', () => {
        render(MoneyAmount, { props: { amount: 250000, currency: 'KZT', testid: 'amount' } });

        expect(spaced(screen.getByTestId('amount').textContent)).toBe('2 500,00 KZT');
    });

    it('adds «предварительно» and the mark that wyo worked the amount out, each only when asked for', () => {
        render(MoneyAmount, {
            props: { amount: 88000, preliminary: true, workedOut: true, testid: 'amount' }
        });

        expect(spaced(screen.getByTestId('amount').textContent)).toContain('880,00 ₽');
        expect(screen.getByTestId('amount-preliminary')).toHaveTextContent('предварительно');
        expect(screen.getByTestId('amount-worked-out')).toHaveTextContent('посчитано wyo');
    });
});
