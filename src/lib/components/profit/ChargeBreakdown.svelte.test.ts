import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { SECOND_MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import ChargeBreakdown from './ChargeBreakdown.svelte';
import type { TWordedAmount } from './types';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');
const PROPS = {
    lang: 'ru' as const,
    side: 'inside' as const,
    marketplaces: [THIRD_MARKETPLACE_CODE],
    dataTest: 'breakdown'
};

const CHARGES: TWordedAmount[] = [
    { kind: 'FEE', amount: 12000, group: 'commission' },
    { kind: 'AGENCY', amount: 2000, group: 'commission' },
    { kind: 'penalty', amount: 50000, group: 'fines' }
];

/** One set of charges by kind: the groups in the owner's order, each with its sum, each opening the marketplace's own words. */
describe('ChargeBreakdown', () => {
    it('lists the groups in the fixed order with each group’s sum, and the total of every charge', () => {
        render(ChargeBreakdown, { props: { ...PROPS, charges: [CHARGES[2], CHARGES[0], CHARGES[1]] } });

        const headings = screen
            .getAllByTestId(/^breakdown-(commission|fines)-heading$/)
            .map((node) => node.dataset.test);
        expect(headings).toEqual(['breakdown-commission-heading', 'breakdown-fines-heading']);
        expect(screen.getByTestId('breakdown-commission-heading')).toHaveTextContent('Комиссия');
        expect(spaced(screen.getByTestId('breakdown-commission-amount').textContent)).toBe('140,00 ₽');
        expect(spaced(screen.getByTestId('breakdown-fines-amount').textContent)).toBe('500,00 ₽');
        expect(spaced(screen.getByTestId('breakdown-total-amount').textContent)).toBe('640,00 ₽');
        expect(screen.queryByTestId('breakdown-delivery')).toBeNull();
    });

    it('opens a group onto the kinds in the marketplace’s own words, each with its amount and its «?», and explains the group in its «?»', async () => {
        render(ChargeBreakdown, { props: { ...PROPS, charges: CHARGES } });

        const group = screen.getByTestId('breakdown-commission');
        expect(group).not.toHaveAttribute('open');
        const kinds = within(group);
        expect(kinds.getByTestId('breakdown-commission-kinds-FEE')).toHaveTextContent('Размещение товара на Маркете');
        expect(spaced(kinds.getByTestId('breakdown-commission-kinds-FEE-amount').textContent)).toBe('120,00 ₽');
        expect(kinds.getByTestId('breakdown-commission-kinds-AGENCY')).toBeInTheDocument();
        await fireEvent.click(screen.getByTestId('breakdown-commission-help-button'));
        expect(screen.getByTestId('breakdown-commission-help-tooltip')).toHaveTextContent(
            'Комиссия — плата маркетплейса за то, что он продаёт ваш товар.'
        );
    });

    it('puts an amount without a group into «Прочее», keeps a negative amount as it is and says what a minus means', () => {
        render(ChargeBreakdown, {
            props: {
                ...PROPS,
                charges: [
                    { kind: 'strange', amount: 3000 },
                    { kind: 'back', amount: -1000, group: 'other' }
                ]
            }
        });

        expect(screen.getByTestId('breakdown-other-heading')).toHaveTextContent('Прочее');
        expect(spaced(screen.getByTestId('breakdown-other-amount').textContent)).toBe('20,00 ₽');
        expect(spaced(screen.getByTestId('breakdown-other-kinds-back-amount').textContent)).toBe('-10,00 ₽');
        expect(screen.getByTestId('breakdown-negative')).toHaveTextContent(
            'Сумма со знаком минус — это деньги, которые маркетплейс вернул или добавил'
        );
    });

    it('says which side of the payout the charges stand on: already deducted from it, or subtracted from the profit', () => {
        const { unmount } = render(ChargeBreakdown, { props: { ...PROPS, side: 'inside', charges: CHARGES } });
        expect(screen.getByTestId('breakdown-side')).toHaveTextContent('уже вычел из вашей выплаты');
        unmount();

        render(ChargeBreakdown, { props: { ...PROPS, side: 'beyond', charges: CHARGES } });
        expect(screen.getByTestId('breakdown-side')).toHaveTextContent('берёт сверх выплаты');
    });

    it('words a numbered kind with the marketplace’s own name and description, and keeps an unknown kind as it was written', async () => {
        render(ChargeBreakdown, {
            props: {
                ...PROPS,
                marketplaces: [SECOND_MARKETPLACE_CODE],
                chargeNames: [
                    {
                        marketplace: SECOND_MARKETPLACE_CODE,
                        number: '42',
                        name: 'Логистика',
                        description: 'Плата за доставку.'
                    }
                ],
                charges: [
                    { kind: '42', amount: 8000, group: 'delivery' },
                    { kind: '77', amount: 1000, group: 'delivery' }
                ]
            }
        });

        expect(screen.getByTestId('breakdown-delivery-kinds-42')).toHaveTextContent('Логистика');
        await fireEvent.click(screen.getByTestId('breakdown-delivery-kinds-42-help-button'));
        expect(screen.getByTestId('breakdown-delivery-kinds-42-help-tooltip')).toHaveTextContent('Плата за доставку.');
        expect(screen.getByTestId('breakdown-delivery-kinds-77')).toHaveTextContent('77');
    });

    it('draws «Не относится к товару» with its «?» when part of the charges belongs to no product, and not when nothing does', async () => {
        const { unmount } = render(ChargeBreakdown, {
            props: {
                ...PROPS,
                side: 'beyond',
                marketplaces: [SECOND_MARKETPLACE_CODE],
                charges: CHARGES,
                withoutProduct: 30000
            }
        });

        expect(screen.getByTestId('breakdown-without-product')).toHaveTextContent('Не относится к товару');
        expect(spaced(screen.getByTestId('breakdown-without-product-amount').textContent)).toBe('300,00 ₽');
        await fireEvent.click(screen.getByTestId('breakdown-without-product-help-button'));
        expect(screen.getByTestId('breakdown-without-product-help-tooltip')).toHaveTextContent(
            'сумма прибыли всех товаров больше прибыли маркетплейса'
        );
        expect(screen.getByTestId('breakdown-without-product-help-tooltip')).not.toHaveTextContent(
            'нельзя отнести ни к одному товару'
        );
        unmount();

        render(ChargeBreakdown, { props: { ...PROPS, side: 'beyond', charges: CHARGES, withoutProduct: 0 } });
        expect(screen.queryByTestId('breakdown-without-product')).toBeNull();
    });

    it('adds the marketplace’s own example to the «?» of «Не относится к товару» when the marketplace has one', async () => {
        render(ChargeBreakdown, {
            props: {
                ...PROPS,
                side: 'beyond',
                marketplaces: [THIRD_MARKETPLACE_CODE],
                charges: CHARGES,
                withoutProduct: 30000
            }
        });

        await fireEvent.click(screen.getByTestId('breakdown-without-product-help-button'));
        expect(screen.getByTestId('breakdown-without-product-help-tooltip')).toHaveTextContent(
            'нельзя отнести ни к одному товару'
        );
    });

    it('writes the code of a currency other than the rouble after each amount', () => {
        render(ChargeBreakdown, {
            props: { ...PROPS, charges: [{ kind: 'FEE', amount: 250000, group: 'commission' }], currency: 'KZT' }
        });

        expect(spaced(screen.getByTestId('breakdown-commission-amount').textContent)).toBe('2 500,00 KZT');
    });
});
