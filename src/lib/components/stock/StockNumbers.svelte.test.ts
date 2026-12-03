import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { numbersOf } from '$test/support/stock';
import StockNumbers from './StockNumbers.svelte';

/** One product's numbers in one place, each with its name and its «?», and the numbers named in the marketplace's own words. */
describe('StockNumbers', () => {
    it('lists every number the marketplace gave, in the table’s order, with its «?» and the digits grouped', () => {
        render(StockNumbers, {
            props: {
                lang: 'ru',
                marketplace: THIRD_MARKETPLACE_CODE,
                numbers: numbersOf({ available: 1234, reserved: 5, total: 1239, toBuyers: 2, fromBuyers: 0 }),
                dataTest: 'numbers'
            }
        });

        const facts = screen.getByTestId('numbers');
        expect(
            within(facts)
                .getAllByRole('term')
                .map((term) => term.textContent?.trim())
        ).toEqual(['Доступно', 'В резерве', 'Всего', 'Едет к покупателям', 'Едет обратно']);
        expect(screen.getByTestId('numbers-available').textContent?.replace(/\s/g, ' ')).toBe('1 234');
        expect(screen.getByTestId('numbers-reserved')).toHaveTextContent('5');
        expect(screen.getByTestId('numbers-fromBuyers')).toHaveTextContent('0');
        expect(within(facts).getAllByTestId(/-help-button$/)).toHaveLength(5);
    });

    it('says how many units are on their way to this warehouse and how many are in supply requests, after the stock (Plan 14)', () => {
        render(StockNumbers, {
            props: {
                lang: 'ru',
                marketplace: MARKETPLACE_CODE,
                numbers: numbersOf({ available: 20, onTheWay: 50, planned: 9 }),
                dataTest: 'numbers'
            }
        });

        expect(
            within(screen.getByTestId('numbers'))
                .getAllByRole('term')
                .map((term) => term.textContent?.trim())
        ).toEqual(['Доступно', 'Едет на этот склад', 'В заявках на поставку']);
        expect(screen.getByTestId('numbers-onTheWay')).toHaveTextContent('50');
        expect(screen.getByTestId('numbers-planned')).toHaveTextContent('9');
        expect(screen.getByTestId('numbers-onTheWay-help-button')).toBeInTheDocument();
    });

    it('leaves out a number the marketplace did not give, and never draws it as zero', () => {
        render(StockNumbers, {
            props: {
                lang: 'ru',
                marketplace: MARKETPLACE_CODE,
                numbers: numbersOf({ available: 0 }),
                dataTest: 'numbers'
            }
        });

        expect(screen.getByTestId('numbers-available')).toHaveTextContent('0');
        expect(screen.queryByTestId('numbers-reserved')).toBeNull();
        expect(screen.queryByTestId('numbers-total')).toBeNull();
        expect(screen.queryByTestId('numbers-none')).toBeNull();
    });

    it('shows the numbers named in the marketplace’s own words as it named them, each with the one «?» that says why', () => {
        render(StockNumbers, {
            props: {
                lang: 'ru',
                marketplace: THIRD_MARKETPLACE_CODE,
                numbers: numbersOf({
                    available: 4,
                    other: [
                        { word: 'Брак', count: 3 },
                        { word: 'Карантин', count: 1 }
                    ]
                }),
                dataTest: 'numbers'
            }
        });

        expect(screen.getByTestId('numbers-other-0')).toHaveTextContent('3');
        expect(screen.getByTestId('numbers-other-1')).toHaveTextContent('1');
        expect(screen.getAllByRole('term').map((term) => term.textContent?.trim())).toContain('Брак');
        expect(screen.getAllByRole('term').map((term) => term.textContent?.trim())).toContain('Карантин');
        expect(screen.getByTestId('numbers-other-0-help-button')).toBeInTheDocument();
    });

    it('shows a further kind of stock under the marketplace’s own Russian name with its word beside it, and an unknown word as it came', () => {
        render(StockNumbers, {
            props: {
                lang: 'ru',
                marketplace: THIRD_MARKETPLACE_CODE,
                numbers: numbersOf({
                    other: [
                        { word: 'QUARANTINE', count: 3 },
                        { word: 'SOMETHING_NEW', count: 1 }
                    ]
                }),
                dataTest: 'numbers'
            }
        });

        const terms = screen.getAllByRole('term').map((term) => term.textContent?.trim());
        expect(terms).toContain('Карантин (QUARANTINE)');
        expect(terms).toContain('SOMETHING_NEW');
        expect(screen.getByTestId('numbers-other-0')).toHaveTextContent('3');
    });

    it('says so when the marketplace gave not a single number for the product in this place', () => {
        render(StockNumbers, {
            props: {
                lang: 'ru',
                marketplace: MARKETPLACE_CODE,
                numbers: { other: [] },
                dataTest: 'numbers'
            }
        });

        expect(screen.getByTestId('numbers-none')).toHaveTextContent('не назвал для этого товара ни одного числа');
        expect(screen.queryByTestId('numbers')).toBeNull();
    });
});
