import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import {
    MARKETPLACE,
    MARKETPLACE_CODE,
    MARKETPLACE_NAME,
    SECOND_MARKETPLACE,
    SECOND_MARKETPLACE_CODE,
    SECOND_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { campaignListOf, costProductOf, profitProductOf, totalsOf, uncountedOf } from '$test/support/profit';
import ProfitProductDetails from './ProfitProductDetails.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const PROPS = {
    lang: 'ru' as const,
    today: '2026-11-18',
    taxRate: 0,
    marketplaces: [MARKETPLACE, SECOND_MARKETPLACE],
    onSaved: vi.fn(),
    dataTest: 'details'
};

/** What a row of «По товарам» opens: the product's numbers at each marketplace, the form of its cost price and the prices it has had. */
describe('ProfitProductDetails', () => {
    it('shows the product, its numbers at each marketplace that sold it, the cost-price form and the prices it has had', () => {
        render(ProfitProductDetails, {
            props: {
                ...PROPS,
                item: profitProductOf({
                    marketplaces: [
                        { marketplace: MARKETPLACE_CODE, totals: totalsOf({ sold: 3, revenue: 75000 }) },
                        { marketplace: SECOND_MARKETPLACE_CODE, totals: totalsOf({ sold: 1, revenue: 25000 }) }
                    ]
                })
            }
        });

        expect(screen.getByTestId('details-product-first')).toHaveTextContent('Платье красное');
        const blocks = screen.getAllByTestId('details-marketplace');
        expect(blocks).toHaveLength(2);
        expect(blocks[0]).toHaveTextContent(MARKETPLACE_NAME);
        expect(within(blocks[0]).getByTestId(`details-${MARKETPLACE_CODE}-sold`)).toHaveTextContent('3');
        expect(spaced(within(blocks[0]).getByTestId(`details-${MARKETPLACE_CODE}-revenue`).textContent)).toBe(
            '750,00 ₽'
        );
        expect(blocks[1]).toHaveTextContent(SECOND_MARKETPLACE_NAME);
        expect(within(blocks[1]).getByTestId(`details-${SECOND_MARKETPLACE_CODE}-sold`)).toHaveTextContent('1');
        expect(screen.getByTestId('details-cost')).toBeInTheDocument();
        expect(screen.getByTestId('details-history-entry')).toHaveTextContent('С 01 нояб. 2026');
        expect(screen.queryByTestId('details-nc')).toBeNull();
    });

    it('says why the profit is not counted, in the product’s own words, above the form that fixes it', () => {
        render(ProfitProductDetails, {
            props: {
                ...PROPS,
                item: profitProductOf({
                    product: costProductOf({ history: [] }),
                    totals: uncountedOf({ withoutCost: 1 })
                })
            }
        });

        expect(screen.getByTestId('details-nc-withoutCost')).toHaveTextContent('Нет себестоимости — укажите её');
        expect(screen.getByTestId('details-history-empty')).toBeInTheDocument();
    });

    it('draws no marketplace block for a product that no marketplace sold in the period', () => {
        render(ProfitProductDetails, { props: { ...PROPS, item: profitProductOf({ marketplaces: [] }) } });

        expect(screen.queryByTestId('details-marketplace')).toBeNull();
        expect(screen.getByTestId('details-none')).toHaveTextContent('В этом периоде товар не продавался');
    });

    it('adds a product’s charges beyond the payout (delivery, storage, fines tied to it) to its numbers at the marketplace, worded with the marketplace’s names of numbered kinds', () => {
        render(ProfitProductDetails, {
            props: {
                ...PROPS,
                chargeNames: [
                    { marketplace: SECOND_MARKETPLACE_CODE, number: '42', name: 'Логистика', description: 'Плата.' }
                ],
                item: profitProductOf({
                    marketplaces: [
                        {
                            marketplace: SECOND_MARKETPLACE_CODE,
                            totals: totalsOf({
                                final: true,
                                beyond: [{ kind: '42', amount: 8000, group: 'delivery' }],
                                beyondTotal: 8000
                            })
                        }
                    ]
                })
            }
        });

        const beyond = within(screen.getByTestId(`details-${SECOND_MARKETPLACE_CODE}-beyond`));
        expect(
            beyond.getByTestId(`details-${SECOND_MARKETPLACE_CODE}-beyond-breakdown-delivery-kinds-42`)
        ).toHaveTextContent('Логистика');
        expect(
            spaced(beyond.getByTestId(`details-${SECOND_MARKETPLACE_CODE}-beyond-breakdown-total-amount`).textContent)
        ).toBe('80,00 ₽');
    });

    it('lists the campaigns that spent on the product when they are given, and draws no such section without them', () => {
        const { unmount } = render(ProfitProductDetails, {
            props: { ...PROPS, item: profitProductOf(), campaigns: campaignListOf() }
        });
        expect(screen.getByTestId('details-campaigns-heading')).toHaveTextContent('Реклама этого товара');
        unmount();

        render(ProfitProductDetails, { props: { ...PROPS, item: profitProductOf() } });
        expect(screen.queryByTestId('details-campaigns')).toBeNull();
    });

    it('gives the campaigns the product’s advertising spend and revenue, so its advertising share of the revenue is listed', () => {
        render(ProfitProductDetails, {
            props: {
                ...PROPS,
                item: profitProductOf({
                    totals: totalsOf({
                        revenue: 100000,
                        advertising: { spent: 20000, withoutProduct: 0, bonus: 0, cabinet: 0 }
                    })
                }),
                campaigns: campaignListOf()
            }
        });

        expect(spaced(screen.getByTestId('details-campaigns-stats-share').textContent)).toBe('20,0 % · посчитано wyo');
    });
});
