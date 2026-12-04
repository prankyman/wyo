import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import {
    FOURTH_MARKETPLACE_CODE,
    FOURTH_MARKETPLACE_NAME,
    MARKETPLACE,
    MARKETPLACE_NAME,
    THIRD_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { placeOf } from '$test/support/stock';
import StockPlaceCard from './StockPlaceCard.svelte';

const BASE = { lang: 'ru', mark: MARKETPLACE.mark, dataTest: 'card' } as const;

/** One place of the list «По складам»: whose it is, what it holds in all and when it was read; a link to its products when given one. */
describe('StockPlaceCard', () => {
    it('names the account, the marketplace and the place, and gives how many products have a number, the units available in all and when it was read', () => {
        render(StockPlaceCard, { props: { ...BASE, place: placeOf({ available: 12345, products: 1234 }) } });

        expect(screen.getByTestId('card-name')).toHaveTextContent('Склад на Ленина');
        expect(screen.getByTestId('card-mark')).toHaveTextContent(MARKETPLACE_NAME);
        expect(screen.getByTestId('card')).toHaveTextContent('Магазин одежды');
        expect(screen.getByTestId('card-facts-products').textContent?.replace(/\s/g, ' ')).toBe('1 234');
        expect(screen.getByTestId('card-facts-available').textContent?.replace(/\s/g, ' ')).toBe('12 345');
        expect(screen.getByTestId('card-facts-readAt')).toHaveTextContent('18');
        expect(screen.getByTestId('card-facts-readAt')).not.toHaveTextContent('Ещё не прочитано');
        expect(within(screen.getByTestId('card')).getAllByTestId(/^card-facts-.*-help-button$/)).toHaveLength(3);
        expect(screen.queryByTestId('card-seller-delivers')).toBeNull();
        expect(screen.queryByTestId('card-group')).toBeNull();
        expect(screen.queryByTestId('card-real')).toBeNull();
        expect(screen.queryByTestId('card-link')).toBeNull();
    });

    it('is a link to the place’s products wherever it is pressed when it is given an address', () => {
        render(StockPlaceCard, { props: { ...BASE, place: placeOf(), href: '/stock?place=wh-7-501' } });

        expect(screen.getByTestId('card-link')).toHaveAttribute('href', '/stock?place=wh-7-501');
        expect(screen.getByTestId('card-link')).toHaveTextContent('Склад на Ленина');
    });

    it('says the units available are not given, with a dash, and never works them out, when the marketplace gives no such number for the place', () => {
        render(StockPlaceCard, { props: { ...BASE, place: placeOf({ available: undefined, own: true }) } });

        expect(screen.getByTestId('card-facts-available')).toHaveTextContent('—');
    });

    it('says the place was not read yet, with what to do, when it has no read time', () => {
        render(StockPlaceCard, {
            props: { ...BASE, place: placeOf({ readAt: undefined, available: undefined, products: 0 }) }
        });

        expect(screen.getByTestId('card-facts-readAt')).toHaveTextContent(
            'Ещё не прочитано: wyo читает остатки раз в 30 минут, или нажмите «Обновить»'
        );
    });

    describe('a place whose stock the marketplace refused at the last reading', () => {
        it('says so in the marketplace’s own words, with its «?», shows no number and no count, and dates the refusal', () => {
            render(StockPlaceCard, {
                props: {
                    ...BASE,
                    place: placeOf({
                        marketplace: FOURTH_MARKETPLACE_CODE,
                        notGiven: true,
                        products: 0,
                        available: undefined
                    })
                }
            });

            expect(screen.getByTestId('card-facts-available')).toHaveTextContent(
                `${FOURTH_MARKETPLACE_NAME} не отдаёт остатки этого магазина`
            );
            expect(screen.getByTestId('card-facts-available-help-button').getAttribute('aria-label')).toContain(
                'wyo не показывает здесь число, а не ноль'
            );
            expect(screen.getByTestId('card-facts-refusedAt')).toHaveTextContent('18');
            expect(screen.queryByTestId('card-facts-products')).toBeNull();
            expect(screen.queryByTestId('card-facts-readAt')).toBeNull();
            expect(screen.getByTestId('card')).not.toHaveTextContent(/(^|\s)0(\s|$)/);
        });

        it('says the same without the marketplace’s name when the marketplace has no words of its own for it', () => {
            render(StockPlaceCard, {
                props: { ...BASE, place: placeOf({ notGiven: true, products: 0, available: undefined }) }
            });

            expect(screen.getByTestId('card-facts-available')).toHaveTextContent(
                'Маркетплейс не отдаёт остатки этого места'
            );
            expect(screen.getByTestId('card-facts-refusedAt')).toBeInTheDocument();
        });
    });

    it('marks a place whose orders the seller delivers, with its «?»', () => {
        render(StockPlaceCard, { props: { ...BASE, place: placeOf({ sellerDelivers: true }) } });

        expect(screen.getByTestId('card-seller-delivers')).toHaveTextContent('доставляет продавец');
        expect(screen.getByTestId('card-seller-delivers-help-button')).toBeInTheDocument();
    });

    it('marks a place in a group of warehouses that share one stock, with the marketplace’s own «?»', () => {
        render(StockPlaceCard, {
            props: {
                ...BASE,
                mark: 'yellow',
                place: placeOf({ marketplace: THIRD_MARKETPLACE_CODE, groupName: 'Москва' })
            }
        });

        expect(screen.getByTestId('card-mark')).toHaveTextContent(THIRD_MARKETPLACE_NAME);
        expect(screen.getByTestId('card-group')).toHaveTextContent('в группе «Москва»');
        expect(screen.getByTestId('card-group-help-button')).toBeInTheDocument();
    });

    it('marks a place the owner joined with others into one real warehouse, with its «?» and the warehouse’s name', () => {
        render(StockPlaceCard, { props: { ...BASE, place: placeOf({ realId: 3, realName: 'Склад на Ленина' }) } });

        expect(screen.getByTestId('card-real')).toHaveTextContent('один склад «Склад на Ленина»');
        expect(screen.getByTestId('card-real-help-button')).toBeInTheDocument();
        expect(screen.queryByTestId('card-group')).toBeNull();
    });

    it('is named after the warehouse’s number when the marketplace gave it no name', () => {
        render(StockPlaceCard, { props: { ...BASE, place: placeOf({ warehouseName: '', warehouse: '501' }) } });

        expect(screen.getByTestId('card-name')).toHaveTextContent('Склад 501');
    });
});
