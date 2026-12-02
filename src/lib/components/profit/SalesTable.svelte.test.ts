import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_NAME } from '$test/support/marketplaces';
import { saleOf } from '$test/support/profit';
import SalesTable from './SalesTable.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const SALE = saleOf();
const RETURN = saleOf({
    id: 42,
    number: 'R1',
    kind: 'return',
    units: 1,
    revenue: -100000,
    payout: -88000,
    at: '2026-11-18T12:00:00'
});
const REFUSAL = saleOf({ id: 43, number: 'X1', kind: 'refusal', revenue: undefined, payout: undefined, units: 1 });
const PROPS = {
    lang: 'ru' as const,
    hrefOf: (sale: { id: number }) => `/profit?tab=sales&row=${sale.id}`,
    dataTest: 'sales'
};

/** The tab «Продажи и возвраты»: each record of a marketplace as it came, newest first, and a row opens every amount of it. */
describe('SalesTable', () => {
    it('draws a row for each record in the order it is given: the moment, the kind, the product and account, the units and the amounts', () => {
        render(SalesTable, { props: { ...PROPS, sales: [RETURN, SALE] } });

        const rows = within(screen.getByTestId('sales-table')).getAllByTestId('sales-row');
        expect(rows.map((row) => row.getAttribute('data-row-id'))).toEqual(['42', '41']);
        expect(within(rows[1]).getByTestId('sales-link')).toHaveTextContent('17 нояб. 2026');
        expect(within(rows[1]).getByTestId('sales-link')).toHaveAttribute('href', '/profit?tab=sales&row=41');
        expect(within(rows[1]).getByTestId('sales-kind')).toHaveTextContent('Продажа');
        expect(within(rows[1]).getByTestId('sales-product-cell-first')).toHaveTextContent('Платье красное · размер 42');
        expect(within(rows[1]).getByTestId('sales-account')).toHaveTextContent(`${MARKETPLACE_NAME} · Магазин одежды`);
        expect(within(rows[1]).getByTestId('sales-units')).toHaveTextContent('2');
        expect(within(rows[1]).getByTestId('sales-status')).toHaveTextContent('sale');
        expect(spaced(within(rows[1]).getByTestId('sales-revenue').textContent)).toBe('2 000,00 ₽');
        expect(spaced(within(rows[1]).getByTestId('sales-payout').textContent)).toBe('1 760,00 ₽');
        expect(within(rows[0]).getByTestId('sales-kind')).toHaveTextContent('Возврат');
        expect(spaced(within(rows[0]).getByTestId('sales-revenue').textContent)).toBe('-1 000,00 ₽');
    });

    it('gives the marketplace’s own status words as they came, and a dash when it gave none', () => {
        render(SalesTable, {
            props: { ...PROPS, sales: [saleOf({ status: 'Выкуплен' }), saleOf({ id: 44, status: '' })] }
        });

        const rows = within(screen.getByTestId('sales-table')).getAllByTestId('sales-row');
        expect(within(rows[0]).getByTestId('sales-status')).toHaveTextContent('Выкуплен');
        expect(within(rows[1]).getByTestId('sales-status')).toHaveTextContent('—');
    });

    it('says in each row whether its amounts are final or preliminary, and lists a row of a money document in the marketplace’s words as counted nowhere', () => {
        render(SalesTable, {
            props: {
                ...PROPS,
                sales: [
                    saleOf({ final: true }),
                    saleOf({ id: 45 }),
                    saleOf({ id: 46, rowKind: 'Прочие операции', waiting: true })
                ]
            }
        });

        const rows = within(screen.getByTestId('sales-table')).getAllByTestId('sales-row');
        expect(within(rows[0]).getByTestId('sales-stage-badge')).toHaveTextContent('Окончательно');
        expect(within(rows[1]).getByTestId('sales-stage-badge')).toHaveTextContent('Предварительно');
        expect(within(rows[2]).getByTestId('sales-kind-badge')).toHaveTextContent('Прочие операции');
        expect(within(rows[2]).getByTestId('sales-stage-badge')).toHaveTextContent('Нигде не считается');
    });

    it('shows a dash for an amount the marketplace did not give, never a zero', () => {
        render(SalesTable, { props: { ...PROPS, sales: [REFUSAL] } });

        expect(within(screen.getByTestId('sales-table')).getByTestId('sales-kind')).toHaveTextContent(
            'Отказ до получения'
        );
        expect(screen.getByTestId('sales-revenue')).toHaveTextContent('—');
        expect(screen.getByTestId('sales-payout')).toHaveTextContent('—');
    });

    it('explains every column in its «?»', () => {
        render(SalesTable, { props: { ...PROPS, sales: [SALE] } });

        for (const column of ['at', 'kind', 'product', 'account', 'units', 'status', 'stage', 'revenue', 'payout']) {
            expect(screen.getByTestId(`sales-${column}-help-button`)).toBeInTheDocument();
        }
    });

    it('says what to do when there is no record', () => {
        render(SalesTable, { props: { ...PROPS, sales: [], emptyKey: 'sales.empty' } });

        expect(screen.getByTestId('sales-empty')).toHaveTextContent('Записей о продажах за этот период нет');
    });
});
