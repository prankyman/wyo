import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { lineOf, orderOf } from '$test/support/marketplaces';
import type { TOrderPayout } from './types';
import OrderMoneyCell from './OrderMoneyCell.svelte';

/** The money of an order in the list: what the buyer paid for one unit of its first product and what the seller will get. */
const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const payout = (change: Partial<TOrderPayout> = {}): TOrderPayout => ({
    amount: 70000,
    currency: 'RUB',
    preliminary: true,
    workedOut: false,
    waiting: false,
    ...change
});

describe('OrderMoneyCell', () => {
    it('draws the first product’s buyer price exactly as given, and the payout marked «предварительно», each under its name', () => {
        render(OrderMoneyCell, {
            props: {
                lang: 'ru',
                order: orderOf({
                    lines: [lineOf({ buyerPrice: 85500, quantity: 3 }), lineOf({ buyerPrice: 99900 })],
                    payout: payout()
                }),
                testId: 'money'
            }
        });

        expect(screen.getByTestId('money')).toHaveTextContent('Цена для покупателя');
        expect(screen.getByTestId('money')).toHaveTextContent('Вам перечислят');
        expect(spaced(screen.getByTestId('money-buyer').textContent)).toBe('855,00 ₽');
        expect(spaced(screen.getByTestId('money-payout-money').textContent)).toContain('700,00 ₽');
        expect(screen.getByTestId('money-payout-money-preliminary')).toHaveTextContent('предварительно');
    });

    it('draws «—» for a buyer price the marketplace did not give and says the payout appears when the order is sold', () => {
        render(OrderMoneyCell, {
            props: { lang: 'ru', order: orderOf({ lines: [lineOf()] }), testId: 'money' }
        });

        expect(screen.getByTestId('money-buyer')).toHaveTextContent('—');
        expect(screen.getByTestId('money-payout')).toHaveTextContent('Появится, когда заказ будет продан');
    });

    it('says in short that the amount is awaited while the sale is read and the payout is not given', () => {
        render(OrderMoneyCell, {
            props: {
                lang: 'ru',
                order: orderOf({ payout: payout({ amount: undefined, waiting: true }) }),
                testId: 'money'
            }
        });

        expect(screen.getByTestId('money-payout')).toHaveTextContent('Ждём сумму от маркетплейса');
    });

    it('draws no payout for a test order, which is never sold, and keeps the price in the line’s currency', () => {
        render(OrderMoneyCell, {
            props: {
                lang: 'ru',
                order: orderOf({ test: true, lines: [lineOf({ buyerPrice: 250000, currency: 'KZT' })] }),
                testId: 'money'
            }
        });

        expect(spaced(screen.getByTestId('money-buyer').textContent)).toBe('2 500,00 KZT');
        expect(screen.getByTestId('money-payout')).toHaveTextContent('—');
    });
});
