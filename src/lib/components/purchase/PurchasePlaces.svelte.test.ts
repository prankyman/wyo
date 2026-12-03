import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_CODE, MARKETPLACE_NAME } from '$test/support/marketplaces';
import { purchasePlaceOf, salesOf } from '$test/support/purchase';
import PurchasePlaces from './PurchasePlaces.svelte';
import type { TPurchaseRealPlace } from './types';

const NOTHING = salesOf({ ordered: 0, cancelled: 0, units: 0, counted: 27, why: 'noSales' });
const PROPS = {
    lang: 'ru' as const,
    places: [purchasePlaceOf()],
    realPlaces: [] as TPurchaseRealPlace[],
    unplaced: NOTHING,
    period: { from: '2026-11-03', to: '2026-12-02', days: 30 },
    earliest: undefined,
    dataTest: 'places'
};

const rowOf = (index = 0) => within(screen.getByTestId('places-table')).getAllByTestId('places-row')[index]!;
const cellOf = (name: string, index = 0) => within(rowOf(index)).getByTestId(`places-${name}`);

/** The warehouses a product lies in, with the speed of sales and the days of stock of each, and the notes about numbers wyo could not place. */
describe('PurchasePlaces', () => {
    it('draws a row for each warehouse with what is available, the speed of its sales and the days it lasts', () => {
        render(PurchasePlaces, { props: PROPS });

        expect(cellOf('name')).toHaveTextContent('Коледино');
        expect(cellOf('name')).toHaveTextContent('склад маркетплейса');
        expect(cellOf('name')).toHaveTextContent('Магазин одежды');
        expect(cellOf('available')).toHaveTextContent('15');
        expect(cellOf('speed')).toHaveTextContent('2,0');
        expect(cellOf('lasts')).toHaveTextContent('7 дней');
    });

    it('names the marketplace beside the account', () => {
        render(PurchasePlaces, { props: PROPS });

        expect(cellOf('name')).toHaveTextContent(MARKETPLACE_NAME);
    });

    it('calls the seller’s own warehouse at a marketplace «ваш склад у маркетплейса»', () => {
        render(PurchasePlaces, { props: { ...PROPS, places: [purchasePlaceOf({ own: true })] } });

        expect(cellOf('name')).toHaveTextContent('ваш склад у маркетплейса');
    });

    it('writes a dash, never a 0, where the marketplace gave no number or there are no sales to count a speed from', () => {
        render(PurchasePlaces, {
            props: {
                ...PROPS,
                places: [purchasePlaceOf({ available: undefined, lasts: undefined, sales: NOTHING })]
            }
        });

        expect(cellOf('available')).toHaveTextContent('—');
        expect(cellOf('speed')).toHaveTextContent('—');
        expect(cellOf('lasts')).toHaveTextContent('—');
    });

    it('marks the warehouse that runs out first', () => {
        render(PurchasePlaces, {
            props: {
                ...PROPS,
                places: [purchasePlaceOf({ id: 'a', name: 'Казань', lasts: 20 }), purchasePlaceOf({ lasts: 3 })],
                earliest: { name: 'Коледино', lasts: 3 }
            }
        });

        expect(within(rowOf(0)).queryByTestId('places-earliest')).toBeNull();
        expect(within(rowOf(1)).getByTestId('places-earliest')).toHaveTextContent('кончится раньше всех');
    });

    it('says a warehouse shared by several marketplaces is one, lists what each marketplace says, and names the largest number it counts', () => {
        render(PurchasePlaces, {
            props: {
                ...PROPS,
                places: [purchasePlaceOf({ realId: 4, available: 20 })],
                realPlaces: [
                    {
                        realId: 4,
                        accountName: 'Магазин одежды',
                        marketplace: MARKETPLACE_CODE,
                        warehouseName: 'Коледино',
                        available: 15
                    },
                    {
                        realId: 4,
                        accountName: 'Магазин платьев',
                        marketplace: MARKETPLACE_CODE,
                        warehouseName: 'Коледино Север',
                        available: 20
                    },
                    {
                        realId: 4,
                        accountName: 'Магазин платьев',
                        marketplace: MARKETPLACE_CODE,
                        warehouseName: 'Без числа'
                    }
                ]
            }
        });

        expect(cellOf('name')).toHaveTextContent('один склад у нескольких маркетплейсов');
        expect(screen.getAllByTestId('places-real-line')).toHaveLength(3);
        expect(screen.getAllByTestId('places-real-line')[0]).toHaveTextContent('Магазин одежды, склад «Коледино»: 15');
        expect(screen.getAllByTestId('places-real-line')[2]).toHaveTextContent('не назвал число');
        expect(screen.getByTestId('places-real-note')).toHaveTextContent(
            'Маркетплейсы называют разные числа: wyo берёт наибольшее, 20.'
        );
    });

    it('says nothing about different numbers when every marketplace gives the same one', () => {
        render(PurchasePlaces, {
            props: {
                ...PROPS,
                places: [purchasePlaceOf({ realId: 4, available: 15 })],
                realPlaces: [
                    {
                        realId: 4,
                        accountName: 'Магазин одежды',
                        marketplace: MARKETPLACE_CODE,
                        warehouseName: 'Коледино',
                        available: 15
                    },
                    {
                        realId: 4,
                        accountName: 'Магазин платьев',
                        marketplace: MARKETPLACE_CODE,
                        warehouseName: 'Коледино Север',
                        available: 15
                    }
                ]
            }
        });

        expect(screen.getAllByTestId('places-real-line')).toHaveLength(2);
        expect(screen.queryByTestId('places-real-note')).toBeNull();
    });

    it('says how many units were ordered that no warehouse could be named for, in the period', () => {
        render(PurchasePlaces, {
            props: { ...PROPS, unplaced: salesOf({ ordered: 6, cancelled: 0, units: 6 }) }
        });

        expect(screen.getByTestId('places-unplaced')).toHaveTextContent(
            'Заказов, которые не удалось отнести ни к одному складу: единиц товара 6 за 30 дней.'
        );
    });

    it('does not mention unplaced orders when there are none', () => {
        render(PurchasePlaces, { props: { ...PROPS, unplaced: salesOf({ ordered: 0, cancelled: 0, units: 0 }) } });

        expect(screen.queryByTestId('places-unplaced')).toBeNull();
    });

    it('says there is no warehouse yet', () => {
        render(PurchasePlaces, { props: { ...PROPS, places: [] } });

        expect(screen.getByTestId('places-empty')).toHaveTextContent('wyo пока не нашла ни одного склада');
    });

    it('explains the speed and the days in the «?» of their headings', async () => {
        render(PurchasePlaces, { props: PROPS });

        await fireEvent.click(screen.getByTestId('places-speed-help-button'));
        expect(screen.getByTestId('places-speed-help-tooltip')).toHaveTextContent('54 ÷ 27 = 2,0 в день');
        await fireEvent.click(screen.getByTestId('places-lasts-help-button'));
        expect(screen.getByTestId('places-lasts-help-tooltip')).toHaveTextContent('15 ÷ 2 = 7 дней');
    });
});
