import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { purchaseOverviewOf } from '$test/support/purchase-overview';
import PurchaseOverviewCard from './PurchaseOverviewCard.svelte';

const props = (overrides = {}, accounts = 1) => ({
    lang: 'ru' as const,
    overview: purchaseOverviewOf(overrides),
    accounts
});

/** The card «Закупка» of «Обзор»: what is due, what is soon, the nearest day and the sum to buy. */
describe('PurchaseOverviewCard', () => {
    it('gives its name with its «?» and each number with its own «?»: due, running out before the delivery, soon, the nearest day, the sum and the late orders', () => {
        render(PurchaseOverviewCard, { props: props() });

        expect(screen.getByTestId('overview-purchase')).toHaveTextContent('Закупка');
        expect(screen.getByTestId('overview-purchase-help-button')).toBeInTheDocument();
        const facts = screen.getByTestId('overview-purchase-facts');
        expect(within(facts).getByTestId('overview-purchase-facts-due')).toHaveTextContent('5');
        expect(within(facts).getByTestId('overview-purchase-facts-urgent')).toHaveTextContent('1');
        expect(within(facts).getByTestId('overview-purchase-facts-soon')).toHaveTextContent('3');
        expect(within(facts).getByTestId('overview-purchase-facts-nearest')).toHaveTextContent('03 дек. 2026');
        expect(within(facts).getByTestId('overview-purchase-facts-sum')).toHaveTextContent('43 200,00');
        expect(within(facts).getByTestId('overview-purchase-facts-late')).toHaveTextContent('1');
        for (const key of ['due', 'urgent', 'soon', 'nearest', 'sum', 'late']) {
            expect(within(facts).getByTestId(`overview-purchase-facts-${key}-help-button`)).toBeInTheDocument();
        }
    });

    it('marks the sum as counted by wyo', () => {
        render(PurchaseOverviewCard, { props: props() });

        expect(screen.getByTestId('overview-purchase-facts-sum-amount-worked-out')).toBeInTheDocument();
    });

    it.each([
        [1, 'Сумма посчитана без 1 товара без себестоимости'],
        [3, 'Сумма посчитана без 3 товаров без себестоимости'],
        [21, 'Сумма посчитана без 21 товара без себестоимости']
    ])('says the sum is counted without the %i products that have no cost price', (count, words) => {
        render(PurchaseOverviewCard, { props: props({ withoutPrice: count }) });

        expect(screen.getByTestId('overview-purchase-without-price')).toHaveTextContent(words);
    });

    it('leaves out the note about prices, the running-out count and the late orders when there are none', () => {
        render(PurchaseOverviewCard, { props: props({ withoutPrice: 0, urgent: 0, late: 0 }) });

        expect(screen.queryByTestId('overview-purchase-without-price')).toBeNull();
        expect(screen.queryByTestId('overview-purchase-facts-urgent')).toBeNull();
        expect(screen.queryByTestId('overview-purchase-facts-late')).toBeNull();
    });

    it('leaves out the nearest day when no product has one', () => {
        render(PurchaseOverviewCard, { props: props({ nearest: undefined }) });

        expect(screen.queryByTestId('overview-purchase-facts-nearest')).toBeNull();
    });

    it('opens «Закупка» with the state «Пора заказать» chosen when something is due', () => {
        render(PurchaseOverviewCard, { props: props() });

        expect(screen.getByTestId('overview-purchase-open')).toHaveAttribute('href', '/purchase?state=due');
    });

    it('opens «Закупка» with the state «Скоро» chosen when only that is there', () => {
        render(PurchaseOverviewCard, { props: props({ due: 0, urgent: 0, late: 0 }) });

        expect(screen.getByTestId('overview-purchase-open')).toHaveAttribute('href', '/purchase?state=soon');
    });

    it('says there is nothing to buy and teaches what the count rests on, still offering «Закупка», when nothing is due, soon or late', () => {
        render(PurchaseOverviewCard, {
            props: props({ due: 0, urgent: 0, soon: 0, nearest: undefined, sum: 0, withoutPrice: 0, late: 0 })
        });

        expect(screen.getByTestId('overview-purchase-nothing')).toHaveTextContent('Сейчас покупать ничего не нужно');
        expect(screen.queryByTestId('overview-purchase-facts')).toBeNull();
        expect(screen.getByTestId('overview-purchase-open')).toHaveAttribute('href', '/purchase');
    });

    it('shows the late orders even when nothing is due or soon: they still need «Пришло»', () => {
        render(PurchaseOverviewCard, { props: props({ due: 0, urgent: 0, soon: 0, nearest: undefined, late: 2 }) });

        expect(screen.queryByTestId('overview-purchase-nothing')).toBeNull();
        expect(screen.getByTestId('overview-purchase-facts-late')).toHaveTextContent('2');
    });

    it('says where to add an account when there is none, and offers no link to «Закупка»', () => {
        render(PurchaseOverviewCard, { props: props({}, 0) });

        expect(screen.getByTestId('overview-purchase-none')).toHaveTextContent('Пока не добавлен ни один аккаунт');
        expect(screen.getByTestId('overview-purchase-none-link')).toHaveAttribute('href', '/marketplaces');
        expect(screen.queryByTestId('overview-purchase-open')).toBeNull();
        expect(screen.queryByTestId('overview-purchase-facts')).toBeNull();
    });
});
