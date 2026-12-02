import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { lineOf, MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import OrderPrices from './OrderPrices.svelte';

/** The two prices of one order line, each per unit, each as the marketplace gave it, with a «?» in the marketplace's own words. */
const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');

describe('OrderPrices', () => {
    it('draws «Цена для покупателя» and «Ваша цена» through the money amount, in roubles, each with a «?» in the marketplace’s words', () => {
        render(OrderPrices, {
            props: {
                lang: 'ru',
                line: lineOf({ buyerPrice: 120000, sellerPrice: 150050, currency: 'RUB' }),
                marketplace: MARKETPLACE_CODE,
                testId: 'prices'
            }
        });

        expect(screen.getByText('Цена для покупателя')).toBeInTheDocument();
        expect(screen.getByText('Ваша цена')).toBeInTheDocument();
        expect(spaced(screen.getByTestId('prices-buyer').textContent)).toBe('1 200,00 ₽');
        expect(spaced(screen.getByTestId('prices-seller').textContent)).toBe('1 500,50 ₽');
        expect(screen.getByTestId('prices-buyer-help-button').getAttribute('aria-label')).toContain(
            '«Сумма к оплате покупателем»'
        );
        expect(screen.getByTestId('prices-seller-help-button').getAttribute('aria-label')).toContain('«Цена продавца»');
    });

    it('draws «—» for a price the marketplace did not give, never 0', () => {
        render(OrderPrices, {
            props: { lang: 'ru', line: lineOf({ buyerPrice: 99900 }), marketplace: MARKETPLACE_CODE, testId: 'prices' }
        });

        expect(spaced(screen.getByTestId('prices-buyer').textContent)).toBe('999,00 ₽');
        expect(screen.getByTestId('prices-seller')).toHaveTextContent('—');
    });

    it('writes the code of a currency other than the rouble', () => {
        render(OrderPrices, {
            props: { lang: 'ru', line: lineOf({ buyerPrice: 250000, currency: 'KZT' }), testId: 'prices' }
        });

        expect(spaced(screen.getByTestId('prices-buyer').textContent)).toBe('2 500,00 KZT');
    });

    it.each([
        [SECOND_MARKETPLACE_CODE, 'buyer', 'wyo считает, что число относится к одной единице товара'],
        [SECOND_MARKETPLACE_CODE, 'seller', 'Цена товара с учётом акций, кроме акций за счёт'],
        [THIRD_MARKETPLACE_CODE, 'buyer', 'wyo делит эту сумму на число единиц товара'],
        [THIRD_MARKETPLACE_CODE, 'seller', 'не присылает эту цену']
    ])('explains the %s price «%s» in that marketplace’s own words', (marketplace, which, words) => {
        render(OrderPrices, { props: { lang: 'ru', line: lineOf(), marketplace, testId: 'prices' } });

        expect(screen.getByTestId(`prices-${which}-help-button`).getAttribute('aria-label')).toContain(words);
    });

    it('explains a price in general words when it has no marketplace, or the marketplace has no words of its own', () => {
        render(OrderPrices, { props: { lang: 'ru', line: lineOf(), marketplace: 'unknown', testId: 'prices' } });

        expect(screen.getByTestId('prices-buyer-help-button').getAttribute('aria-label')).toContain(
            'Сколько покупатель заплатил за одну единицу товара после всех скидок'
        );
        expect(screen.getByTestId('prices-seller-help-button').getAttribute('aria-label')).toContain(
            'Цена одной единицы товара, которую маркетплейс записал за вами'
        );
    });
});
