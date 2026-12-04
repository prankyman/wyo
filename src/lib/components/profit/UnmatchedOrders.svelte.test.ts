import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import UnmatchedOrders from './UnmatchedOrders.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');

/** The orders of a loaded financial report that no sale of wyo holds: each says which of the two reasons it is, in full. */
describe('UnmatchedOrders', () => {
    it('lists each order with the words of its reason — a shop whose token is not in wyo, or a sale not read yet — and a «?» that says what that does to the profit', () => {
        render(UnmatchedOrders, {
            props: {
                lang: 'ru',
                orders: [
                    { order: '804211150', how: 'no_account' },
                    { order: '804211151', how: 'no_sale' }
                ],
                dataTest: 'un'
            }
        });

        const lines = within(screen.getByTestId('un')).getAllByRole('listitem');
        expect(lines).toHaveLength(2);
        expect(spaced(lines[0].textContent)).toBe(
            'заказ 804211150 не найден в wyo — возможно, он из магазина, токен которого не добавлен'
        );
        expect(spaced(lines[1].textContent)).toBe(
            'заказ 804211151: wyo ещё не прочитала продажу по этому заказу, поэтому деньги за него посчитаны отдельно, без товара'
        );
        expect(screen.getByTestId('un-title')).toHaveTextContent('Заказы отчёта без продажи в wyo');
        expect(screen.getByTestId('un-help-button')).toBeInTheDocument();
        expect(screen.queryByTestId('un-more')).toBeNull();
    });

    it('lists the first 20 orders and counts the rest, so a report of thousands of orders is not drawn line by line', () => {
        const orders = Array.from({ length: 25 }, (_, index) => ({
            order: String(900000 + index),
            how: 'no_account' as const
        }));
        render(UnmatchedOrders, { props: { lang: 'ru', orders, dataTest: 'un' } });

        expect(within(screen.getByTestId('un')).getAllByTestId('un-line')).toHaveLength(20);
        expect(screen.getByTestId('un-more')).toHaveTextContent('…и ещё 5 заказов');
        expect(screen.queryByText(/900020/)).toBeNull();
    });

    it('draws nothing when no order is left unmatched', () => {
        const { container } = render(UnmatchedOrders, { props: { lang: 'ru', orders: [], dataTest: 'un' } });

        expect(container.querySelector('[data-test="un"]')).toBeNull();
    });
});
