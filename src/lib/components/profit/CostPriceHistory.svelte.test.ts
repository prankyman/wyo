import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { costProductOf } from '$test/support/profit';
import CostPriceHistory from './CostPriceHistory.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');

/** The cost prices a product has had, by the day each started on, newest first. */
describe('CostPriceHistory', () => {
    it('lists the prices newest first, each with its day, its price in roubles and where it came from', () => {
        render(CostPriceHistory, {
            props: {
                lang: 'ru',
                dataTest: 'history',
                product: costProductOf({
                    history: [
                        { from: '2026-09-01', price: 28000, source: 'file' },
                        { from: '2026-11-01', price: 30050, source: 'typed' }
                    ]
                })
            }
        });

        const entries = screen.getAllByTestId('history-entry');
        expect(entries).toHaveLength(2);
        expect(spaced(entries[0].textContent)).toContain('01 нояб. 2026');
        expect(spaced(within(entries[0]).getByTestId('history-price').textContent)).toBe('300,50 ₽');
        expect(within(entries[0]).getByTestId('history-source')).toHaveTextContent('Указана здесь');
        expect(spaced(entries[1].textContent)).toContain('01 сент. 2026');
        expect(within(entries[1]).getByTestId('history-source')).toHaveTextContent('Загружена из файла');
        expect(screen.queryByTestId('history-empty')).toBeNull();
    });

    it('says there is no price yet, and what that means for the profit, when the product has none', () => {
        render(CostPriceHistory, {
            props: { lang: 'ru', dataTest: 'history', product: costProductOf({ history: [] }) }
        });

        expect(screen.getByTestId('history-empty')).toHaveTextContent('Себестоимость ещё не указана');
        expect(screen.queryByTestId('history-entry')).toBeNull();
    });

    it('names the different prices of a product whose parts had different ones, and why it counts as a product without one', () => {
        render(CostPriceHistory, {
            props: {
                lang: 'ru',
                dataTest: 'history',
                product: costProductOf({ history: [], different: [30000, 32000] })
            }
        });

        expect(spaced(screen.getByTestId('history-different').textContent)).toContain('300 ₽ и 320 ₽');
        expect(screen.getByTestId('history-different')).toHaveTextContent('Пока вы не укажете одну');
        expect(screen.queryByTestId('history-empty')).toBeNull();
    });
});
