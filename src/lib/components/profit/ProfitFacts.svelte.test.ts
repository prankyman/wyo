import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import ProfitFacts from './ProfitFacts.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');

/** A list of figures: each with its name and «?», and a count, an amount of money or a sentence as its value. */
describe('ProfitFacts', () => {
    it('draws a count with the language’s digit grouping, an amount through the one amount component, and a sentence as it is', () => {
        render(ProfitFacts, {
            props: {
                dataTest: 'facts',
                items: [
                    { key: 'sold', label: 'Продано', count: 1234 },
                    { key: 'revenue', label: 'Выручка', amount: 123450 },
                    { key: 'note', label: 'Заметка', text: 'Только чтение' }
                ]
            }
        });

        expect(spaced(screen.getByTestId('facts-sold').textContent)).toBe('1 234');
        expect(spaced(screen.getByTestId('facts-revenue').textContent)).toBe('1 234,50 ₽');
        expect(screen.getByTestId('facts-note')).toHaveTextContent('Только чтение');
    });

    it('marks an amount that is preliminary or worked out by wyo, and draws a dash for an amount the marketplace did not give', () => {
        render(ProfitFacts, {
            props: {
                dataTest: 'facts',
                items: [
                    { key: 'payout', label: 'Выплата', amount: 88000, preliminary: true, workedOut: true },
                    { key: 'cost', label: 'Себестоимость', amount: undefined }
                ]
            }
        });

        expect(screen.getByTestId('facts-payout-amount-preliminary')).toHaveTextContent('предварительно');
        expect(screen.getByTestId('facts-payout-amount-worked-out')).toHaveTextContent('посчитано wyo');
        expect(screen.getByTestId('facts-cost')).toHaveTextContent('—');
    });

    it('gives a figure with a help text its «?», and a figure without one none', async () => {
        render(ProfitFacts, {
            props: {
                dataTest: 'facts',
                items: [
                    { key: 'sold', label: 'Продано', count: 3, help: 'Сколько единиц товара дошло до покупателей.' },
                    { key: 'returned', label: 'Возвращено', count: 0 }
                ]
            }
        });

        await fireEvent.click(screen.getByTestId('facts-sold-help-button'));
        expect(screen.getByTestId('facts-sold-help-tooltip')).toHaveTextContent('Сколько единиц товара дошло');
        expect(screen.queryByTestId('facts-returned-help-button')).toBeNull();
    });

    it('draws a figure that is a list of charges as the groups of one breakdown, in the figure’s own place in the list', () => {
        render(ProfitFacts, {
            props: {
                dataTest: 'facts',
                lang: 'ru',
                items: [
                    { key: 'revenue', label: 'Выручка', amount: 100000 },
                    {
                        key: 'charges',
                        label: 'Удержано',
                        breakdown: {
                            side: 'inside',
                            charges: [{ kind: 'FEE', amount: 12000, group: 'commission' }],
                            marketplaces: [THIRD_MARKETPLACE_CODE],
                            chargeNames: []
                        }
                    }
                ]
            }
        });

        expect(spaced(screen.getByTestId('facts-charges-breakdown-commission-amount').textContent)).toBe('120,00 ₽');
        expect(screen.getByTestId('facts-charges-breakdown-side')).toHaveTextContent('уже вычел из вашей выплаты');
    });
});
