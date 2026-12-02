import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import type { TOrderPayout } from './types';
import OrderPayoutValue from './OrderPayoutValue.svelte';

/** What stands where «Вам перечислят» has its value: the amount, or the words that say why there is none yet. */
const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const payoutOf = (change: Partial<TOrderPayout> = {}): TOrderPayout => ({
    amount: 88000,
    currency: 'RUB',
    preliminary: true,
    workedOut: false,
    waiting: false,
    ...change
});

describe('OrderPayoutValue', () => {
    it('says the payout appears when the order is sold, in the same words whether short or not, while the order has none', () => {
        const { container } = render(OrderPayoutValue, { props: { lang: 'ru' } });

        expect(container).toHaveTextContent('Появится, когда заказ будет продан');
    });

    it.each([
        [false, 'Заказ уже продан, но маркетплейс ещё не прислал сумму выплаты.'],
        [true, 'Ждём сумму от маркетплейса']
    ])('says the amount is awaited while the payout waits (short: %s)', (short, words) => {
        const { container } = render(OrderPayoutValue, {
            props: { lang: 'ru', payout: payoutOf({ amount: undefined, waiting: true }), short }
        });

        expect(container).toHaveTextContent(words);
    });

    it('draws the amount through the money amount, marked «предварительно» and «посчитано wyo» as the wyo server says', () => {
        render(OrderPayoutValue, {
            props: { lang: 'ru', payout: payoutOf({ workedOut: true }), testId: 'value' }
        });

        expect(spaced(screen.getByTestId('value-money').textContent)).toContain('880,00 ₽');
        expect(screen.getByTestId('value-money-preliminary')).toHaveTextContent('предварительно');
        expect(screen.getByTestId('value-money-worked-out')).toHaveTextContent('посчитано wyo');
    });

    it('draws a final amount in another currency with no mark', () => {
        render(OrderPayoutValue, {
            props: {
                lang: 'ru',
                payout: payoutOf({ amount: 250000, currency: 'KZT', preliminary: false }),
                testId: 'value'
            }
        });

        expect(spaced(screen.getByTestId('value-money').textContent)).toBe('2 500,00 KZT');
        expect(screen.queryByTestId('value-money-preliminary')).toBeNull();
    });
});
