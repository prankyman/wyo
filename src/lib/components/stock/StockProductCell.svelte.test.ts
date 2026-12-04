import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { FOURTH_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { stockProductOf } from '$test/support/stock';
import StockProductCell from './StockProductCell.svelte';

/** The product of the stock lists: its name as the product cell draws it, and the mark of a card the marketplace itself marked. */
describe('StockProductCell', () => {
    it('draws the product as the product cell of the orders does, with no mark for a card on sale', () => {
        render(StockProductCell, { props: { lang: 'ru', products: [stockProductOf()], testId: 'cell' } });

        expect(screen.getByTestId('cell-first')).toHaveTextContent('Платье красное');
        expect(screen.getByTestId('cell-first')).toHaveTextContent('DRESS-RED-42');
        expect(screen.queryByTestId('cell-state-11')).toBeNull();
    });

    it('leaves the article out of the product line when it is told so, as the table that has a column for it does', () => {
        render(StockProductCell, {
            props: { lang: 'ru', products: [stockProductOf()], withArticle: false, testId: 'cell' }
        });

        expect(screen.getByTestId('cell-first')).not.toHaveTextContent('DRESS-RED-42');
    });

    it('marks a card the marketplace blocked, with the marketplace’s own words and a «?» that says what it means', () => {
        render(StockProductCell, {
            props: {
                lang: 'ru',
                products: [stockProductOf({ marketplace: FOURTH_MARKETPLACE_CODE, state: 'BLOCKED' })],
                testId: 'cell'
            }
        });

        expect(screen.getByTestId('cell-state-11')).toHaveTextContent('Карточка заблокирована');
        expect(screen.getByTestId('cell-state-11')).toHaveClass('bg-warn-50');
        expect(screen.getByTestId('cell-state-11-help-button').getAttribute('aria-label')).toContain(
            'покупатели не видят её на витрине'
        );
    });

    it('draws no mark for a state the marketplace has no text for', () => {
        render(StockProductCell, {
            props: {
                lang: 'ru',
                products: [stockProductOf({ marketplace: FOURTH_MARKETPLACE_CODE, state: 'SOMETHING_NEW' })],
                testId: 'cell'
            }
        });

        expect(screen.queryByTestId('cell-state-11')).toBeNull();
    });

    it('marks only the blocked one of several products the matching rule joined, and counts the others in words', () => {
        render(StockProductCell, {
            props: {
                lang: 'ru',
                products: [
                    stockProductOf(),
                    stockProductOf({ marketplace: FOURTH_MARKETPLACE_CODE, number: '12', state: 'BLOCKED' })
                ],
                testId: 'cell'
            }
        });

        expect(screen.queryByTestId('cell-state-11')).toBeNull();
        expect(screen.getByTestId('cell-state-12')).toHaveTextContent('Карточка заблокирована');
        expect(screen.getByTestId('cell-more')).toHaveTextContent('ещё товаров: 1');
    });
});
