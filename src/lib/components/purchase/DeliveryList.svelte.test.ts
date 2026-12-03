import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_NAME } from '$test/support/marketplaces';
import { deliveryOf } from '$test/support/purchase';
import DeliveryList from './DeliveryList.svelte';
import type { TPurchaseDelivery } from './types';

function draw(deliveries: TPurchaseDelivery[]): void {
    render(DeliveryList, { props: { lang: 'ru', deliveries } });
}

const item = (n: number) => screen.getByTestId(`delivery-list-item-${n}`);

/** The deliveries of a product to the marketplaces' own warehouses: what each carries and what it counts in «В пути». */
describe('DeliveryList', () => {
    it('names a delivery on its way by its marketplace, account, number, state, warehouse and day, with the units not accepted yet', () => {
        draw([deliveryOf()]);

        expect(item(0)).toHaveTextContent(`${MARKETPLACE_NAME}, Магазин одежды`);
        expect(item(0)).toHaveTextContent('Поставка № 4560123');
        expect(item(0)).toHaveTextContent('Идёт приёмка');
        expect(within(item(0)).getByTestId('delivery-list-item-0-facts-warehouse')).toHaveTextContent('Коледино');
        expect(within(item(0)).getByTestId('delivery-list-item-0-facts-day')).toHaveTextContent('01 дек. 2026 г.');
        expect(within(item(0)).getByTestId('delivery-list-item-0-facts-units')).toHaveTextContent(
            '30 из 50 ещё не приняты'
        );
        expect(screen.getByTestId('delivery-list-item-0-counts')).toHaveTextContent('Едет — считается в «В пути»');
    });

    it('shows a delivery not sent yet as planned, never counted', () => {
        draw([deliveryOf({ counts: 'planned', state: 'Запланировано', units: 40, planned: 40 })]);

        expect(screen.getByTestId('delivery-list-item-0-counts')).toHaveTextContent('Запланировано — не считается');
        expect(within(item(0)).getByTestId('delivery-list-item-0-facts-units')).toHaveTextContent('40 запланировано');
    });

    it('marks a delivery long on its way and tells to check it in the marketplace’s cabinet', () => {
        draw([deliveryOf({ counts: 'long', state: 'Отгрузка разрешена', units: 5, planned: 5 })]);

        expect(screen.getByTestId('delivery-list-item-0-counts')).toHaveTextContent(
            'Давно в пути — проверьте в кабинете маркетплейса'
        );
    });

    it('writes the units a marketplace gives in its stock without a number, a state or a day', () => {
        draw([
            deliveryOf({
                inStock: true,
                number: '',
                state: '',
                day: undefined,
                warehouse: 'Хоругвино',
                units: 7,
                planned: 9
            })
        ]);

        expect(item(0)).toHaveTextContent('По данным остатков маркетплейса');
        expect(item(0)).not.toHaveTextContent('Поставка №');
        expect(within(item(0)).queryByTestId('delivery-list-item-0-facts-day')).toBeNull();
        expect(within(item(0)).getByTestId('delivery-list-item-0-facts-units')).toHaveTextContent(
            '7 в пути, 9 в заявках на поставку'
        );
    });

    it('lists the deliveries in the order given', () => {
        draw([deliveryOf({ number: '1' }), deliveryOf({ number: '2' })]);

        expect(item(0)).toHaveTextContent('Поставка № 1');
        expect(item(1)).toHaveTextContent('Поставка № 2');
    });

    it('says there is none when the product has no delivery', () => {
        draw([]);

        expect(screen.getByTestId('delivery-list-none')).toHaveTextContent(
            'Этот товар сейчас не едет на склады маркетплейсов.'
        );
    });
});
