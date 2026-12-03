import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_NAME, SECOND_MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { campaignListOf, campaignOf } from '$test/support/profit';
import AdvertisingCampaignList from './AdvertisingCampaignList.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const PROPS = { lang: 'ru' as const, dataTest: 'ads' };

/** «Рекламные кампании»: every campaign of the period with what it was billed, the part paid by bonuses and the part tied to products. */
describe('AdvertisingCampaignList', () => {
    it('is a section closed on arrival that says what it holds, and lists a campaign with its name, account, bill, bonuses and products’ part', async () => {
        render(AdvertisingCampaignList, { props: { ...PROPS, list: campaignListOf() } });

        expect(screen.getByTestId('ads')).not.toHaveAttribute('open');
        expect(screen.getByTestId('ads-heading')).toHaveTextContent('Рекламные кампании');
        await fireEvent.click(screen.getByTestId('ads-help-button'));
        expect(screen.getByTestId('ads-help-tooltip')).toHaveTextContent('wyo только читает');

        const table = within(screen.getByTestId('ads-table'));
        expect(table.getByTestId('ads-campaign')).toHaveTextContent('Осень');
        expect(table.getByTestId('ads-campaign')).toHaveTextContent(`${MARKETPLACE_NAME} · Магазин одежды`);
        expect(spaced(table.getByTestId('ads-billed').textContent)).toContain('150,00 ₽');
        expect(spaced(table.getByTestId('ads-bonus').textContent)).toContain('20,00 ₽');
        expect(spaced(table.getByTestId('ads-attributed').textContent)).toContain('90,00 ₽');
        expect(table.queryByTestId('ads-beside')).toBeNull();
    });

    it('names a campaign without a name by its number, and a money document’s advertising without a campaign by its kind in the marketplace’s words', () => {
        render(AdvertisingCampaignList, {
            props: {
                ...PROPS,
                list: campaignListOf({
                    campaigns: [
                        campaignOf({ name: '', number: '777' }),
                        campaignOf({ marketplace: THIRD_MARKETPLACE_CODE, name: '', number: '', kind: 'boost' })
                    ]
                })
            }
        });

        const names = screen.getAllByTestId('ads-campaign').map((cell) => cell.textContent);
        expect(names[0]).toContain('Кампания № 777');
        expect(names[1]).toContain('Буст продаж, оплата за продажи');
    });

    it('marks the spend of an advertising cabinet whose money is already in the money documents, with why it is not subtracted again', async () => {
        render(AdvertisingCampaignList, {
            props: {
                ...PROPS,
                list: campaignListOf({
                    campaigns: [campaignOf({ marketplace: SECOND_MARKETPLACE_CODE, beside: true })]
                })
            }
        });

        const table = within(screen.getByTestId('ads-table'));
        expect(table.getByTestId('ads-beside')).toHaveTextContent('по рекламному кабинету');
        await fireEvent.click(table.getByTestId('ads-beside-help-button'));
        expect(screen.getByTestId('ads-beside-help-tooltip')).toHaveTextContent('второй раз они не вычитаются');
    });

    it('lists a product’s campaigns under its own name, with the part tied to that product', () => {
        render(AdvertisingCampaignList, { props: { ...PROPS, list: campaignListOf(), variant: 'product' } });

        expect(screen.getByTestId('ads-heading')).toHaveTextContent('Реклама этого товара');
        expect(screen.getByTestId('ads-table')).toHaveTextContent('На этот товар');
    });

    it('lists each campaign’s shows, clicks, CTR, orders from advertising, their sum and ДРР, with the same «?» as the facts', async () => {
        render(AdvertisingCampaignList, { props: { ...PROPS, list: campaignListOf() } });

        const table = within(screen.getByTestId('ads-table'));
        expect(spaced(table.getByTestId('ads-shows').textContent)).toBe('1 000');
        expect(table.getByTestId('ads-clicks')).toHaveTextContent('40');
        expect(spaced(table.getByTestId('ads-ctr').textContent)).toBe('4,0 %');
        expect(table.getByTestId('ads-orders')).toHaveTextContent('2');
        expect(spaced(table.getByTestId('ads-orderSum').textContent)).toBe('2 500,00 ₽');
        // The bill of 150,00 ₽ over the orders of 2 500,00 ₽.
        expect(spaced(table.getByTestId('ads-drr').textContent)).toBe('6,0 %');

        await fireEvent.click(table.getByTestId('ads-ctr-help-button'));
        expect(screen.getByTestId('ads-ctr-help-tooltip')).toHaveTextContent('40 ÷ 1 000 = 4,0');
    });

    it('divides the part tied to the product by the orders on a product’s list, and adds the campaigns’ statistics above it', () => {
        render(AdvertisingCampaignList, {
            props: { ...PROPS, list: campaignListOf(), variant: 'product', share: { spend: 9000, revenue: 100000 } }
        });

        expect(spaced(within(screen.getByTestId('ads-table')).getByTestId('ads-drr').textContent)).toBe('3,6 %');
        expect(spaced(screen.getByTestId('ads-stats-shows').textContent)).toBe('1 000');
        expect(spaced(screen.getByTestId('ads-stats-drr').textContent)).toBe('3,6 % · посчитано wyo');
        expect(spaced(screen.getByTestId('ads-stats-share').textContent)).toBe('9,0 % · посчитано wyo');
    });

    it('says the marketplace does not give a number it gave none of, in a cell, never 0, and leaves the statistics above the period’s list', () => {
        render(AdvertisingCampaignList, {
            props: { ...PROPS, list: campaignListOf({ campaigns: [campaignOf({ stats: { wholeCard: false } })] }) }
        });

        const table = within(screen.getByTestId('ads-table'));
        expect(table.getByTestId('ads-shows-missing')).toHaveTextContent('маркетплейс не даёт этих данных');
        expect(table.getByTestId('ads-orderSum-missing')).toHaveTextContent('маркетплейс не даёт этих данных');
        expect(table.getByTestId('ads-ctr-missing')).toHaveTextContent('не посчитан');
        expect(screen.queryByTestId('ads-stats')).toBeNull();
    });

    it('notes the whole card on a product’s list and counts no ДРР for it', () => {
        render(AdvertisingCampaignList, {
            props: {
                ...PROPS,
                variant: 'product',
                list: campaignListOf({
                    campaigns: [campaignOf({ stats: { shows: 100, clicks: 5, orderSum: 10000, wholeCard: true } })]
                })
            }
        });

        expect(screen.getByTestId('ads-stats-whole-card')).toHaveTextContent('Числа всей карточки товара');
        expect(screen.getByTestId('ads-stats-drr')).toHaveTextContent('не посчитан');
        expect(within(screen.getByTestId('ads-table')).getByTestId('ads-drr-missing')).toHaveTextContent('не посчитан');
    });

    it('says so when the period has no advertising, and while the list has not come', () => {
        const { unmount } = render(AdvertisingCampaignList, {
            props: { ...PROPS, list: campaignListOf({ campaigns: [] }) }
        });
        expect(screen.getByTestId('ads-empty')).toHaveTextContent('В этом периоде рекламы нет');
        unmount();

        render(AdvertisingCampaignList, { props: { ...PROPS, list: null } });
        expect(screen.getByTestId('ads-loading')).toHaveTextContent('Список кампаний не загружен');
    });
});
