import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import PurchaseStateBadge from './PurchaseStateBadge.svelte';
import type { TPurchaseRow } from './types';

type TBadgeRow = Pick<TPurchaseRow, 'state' | 'urgent' | 'notBoughtBy'>;

function draw(row: TBadgeRow): void {
    render(PurchaseStateBadge, { props: { lang: 'ru', row, testId: 'state' } });
}

const helpOf = () => screen.getByTestId('state-help-button').getAttribute('aria-label');

/** The state of a product on «Закупка»: a badge in the tone of the state, with a «?» that says what the state means. */
describe('PurchaseStateBadge', () => {
    it.each([
        [{ state: 'due', urgent: true }, 'Пора заказать', 'bg-stop-50'],
        [{ state: 'due', urgent: false }, 'Пора заказать', 'bg-warn-50'],
        [{ state: 'soon', urgent: false }, 'Скоро', 'bg-wait-50'],
        [{ state: 'enough', urgent: false }, 'Хватает', 'bg-ok-50'],
        [{ state: 'noSales', urgent: false }, 'Нет продаж', 'bg-ink-100'],
        [{ state: 'notBought', urgent: false }, 'Не закупаю', 'bg-ink-100']
    ] satisfies [TBadgeRow, string, string][])('draws %j as «%s» in the tone %s, with a «?»', (row, label, tone) => {
        draw(row);

        expect(screen.getByTestId('state')).toHaveTextContent(label);
        expect(screen.getByTestId('state')).toHaveClass(tone);
        expect(screen.getByTestId('state-help-button')).toBeInTheDocument();
    });

    it('says in the «?» of the red «Пора заказать» that an order made today arrives after the stock is gone', () => {
        draw({ state: 'due', urgent: true });
        expect(helpOf()).toContain('товар закончится раньше, чем придёт заказ, сделанный сегодня');
    });

    it('says in the «?» of the orange «Пора заказать» that only the reserve is used', () => {
        draw({ state: 'due', urgent: false });
        expect(helpOf()).toContain('придётся тратить страховой запас');
    });

    it('says in the «?» of «Не закупаю» whether the owner said it or the marketplaces archived the product', () => {
        draw({ state: 'notBought', urgent: false, notBoughtBy: 'archived' });
        expect(helpOf()).toContain('маркетплейсы убрали товар в архив');
    });
});
