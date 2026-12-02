import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import OrderPayout from './OrderPayout.svelte';

/** «Вам перечислят»: what the marketplace says it will pay the seller for an order, or why there is no number yet. */
const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');

describe('OrderPayout', () => {
    it('says the payout appears when the order is sold while the order has none', () => {
        render(OrderPayout, { props: { lang: 'ru', testId: 'payout' } });

        expect(screen.getByText('Вам перечислят')).toBeInTheDocument();
        expect(screen.getByTestId('payout-amount')).toHaveTextContent('Появится, когда заказ будет продан');
        expect(screen.getByTestId('payout-amount-help-button').getAttribute('aria-label')).toContain(
            'Число появляется, когда wyo прочитала продажу этого заказа'
        );
    });

    it('draws the amount marked «предварительно» and «посчитано wyo», and explains what preliminary means', () => {
        render(OrderPayout, {
            props: {
                lang: 'ru',
                payout: { amount: 88000, currency: 'RUB', preliminary: true, workedOut: true, waiting: false },
                testId: 'payout'
            }
        });

        expect(spaced(screen.getByTestId('payout-amount').textContent)).toContain('880,00 ₽');
        expect(screen.getByTestId('payout-money-preliminary')).toHaveTextContent('предварительно');
        expect(screen.getByTestId('payout-money-worked-out')).toHaveTextContent('посчитано wyo');
        expect(screen.getByTestId('payout-amount-help-button').getAttribute('aria-label')).toContain(
            'потом удержал 120 ₽ за доставку, настоящая выплата — 880 ₽'
        );
    });
});
