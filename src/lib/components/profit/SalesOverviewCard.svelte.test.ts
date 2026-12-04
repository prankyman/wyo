import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { coverageOf, salesOverviewOf } from '$test/support/profit';
import SalesOverviewCard from './SalesOverviewCard.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const PROPS = { lang: 'ru' as const, dataTest: 'card' };

/** The card «Продажи за 30 дней» of «Обзор»: units sold, revenue and profit of the last 30 days, marked preliminary, and the way to «Прибыль». */
describe('SalesOverviewCard', () => {
    it('shows the units sold, the revenue and the profit in roubles, marked «предварительно», with the way to «Прибыль»', () => {
        render(SalesOverviewCard, { props: { ...PROPS, overview: salesOverviewOf() } });

        expect(screen.getByTestId('card')).toHaveTextContent('Продажи за 30 дней');
        expect(screen.getByTestId('card-facts-sold')).toHaveTextContent('9');
        expect(spaced(screen.getByTestId('card-facts-revenue').textContent)).toBe('3 000,00 ₽');
        expect(spaced(screen.getByTestId('card-facts-profit').textContent)).toBe('1 200,00 ₽');
        expect(screen.getByTestId('card-preliminary')).toHaveTextContent('Предварительно');
        expect(screen.getByTestId('card-open')).toHaveAttribute('href', '/profit');
        expect(screen.getByTestId('card-open')).toHaveTextContent('Прибыль');
    });

    it('leaves out «предварительно» when every amount is final', () => {
        render(SalesOverviewCard, { props: { ...PROPS, overview: salesOverviewOf({ preliminary: false }) } });

        expect(screen.queryByTestId('card-preliminary')).toBeNull();
    });

    it('says why the profit is not counted, with a link to the products that fix it, in the profit’s place', () => {
        render(SalesOverviewCard, {
            props: { ...PROPS, overview: salesOverviewOf({ profit: undefined, withoutCost: 3 }) }
        });

        expect(screen.queryByTestId('card-facts-profit')).toBeNull();
        expect(screen.getByTestId('card-nc-withoutCost')).toHaveTextContent('Прибыль не посчитана');
        expect(screen.getByTestId('card-nc-fix')).toHaveAttribute('href', '/profit?tab=products&filter=withoutCost');
        expect(screen.getByTestId('card-facts-revenue')).toBeInTheDocument();
    });

    it('says the profit waits for a financial report when no sale of the 30 days is covered by one', () => {
        render(SalesOverviewCard, {
            props: {
                ...PROPS,
                overview: salesOverviewOf({ profit: undefined, coverage: coverageOf({ counted: 0, uncovered: 2 }) })
            }
        });

        expect(screen.queryByTestId('card-facts-profit')).toBeNull();
        expect(screen.getByTestId('card-nc-noReport')).toHaveTextContent('нет финансового отчёта маркетплейса');
    });

    it('says there is no account that reads sales, and where to add one, when none does', () => {
        render(SalesOverviewCard, {
            props: {
                ...PROPS,
                overview: salesOverviewOf({ reads: false, read: false, sold: 0, revenue: 0, profit: 0 })
            }
        });

        expect(screen.getByTestId('card-none')).toHaveTextContent('Ни один аккаунт пока не читает продажи');
        expect(screen.getByTestId('card-none-link')).toHaveAttribute('href', '/marketplaces');
        expect(screen.queryByTestId('card-facts-sold')).toBeNull();
    });

    it('says the sales are not read yet, and how to start it, when an account reads them but nothing has come', () => {
        render(SalesOverviewCard, {
            props: { ...PROPS, overview: salesOverviewOf({ read: false, sold: 0, revenue: 0, profit: 0 }) }
        });

        expect(screen.getByTestId('card-waiting')).toHaveTextContent('Продажи ещё не прочитаны');
        expect(screen.queryByTestId('card-facts-sold')).toBeNull();
        expect(screen.getByTestId('card-open')).toHaveAttribute('href', '/profit');
    });

    it('explains each number in its «?»', async () => {
        render(SalesOverviewCard, { props: { ...PROPS, overview: salesOverviewOf() } });

        await fireEvent.click(screen.getByTestId('card-facts-profit-help-button'));
        expect(screen.getByTestId('card-facts-profit-help-tooltip')).toHaveTextContent(
            'Что остаётся вам: выплата маркетплейса'
        );
        expect(screen.getByTestId('card-help-button')).toBeInTheDocument();
    });
});
