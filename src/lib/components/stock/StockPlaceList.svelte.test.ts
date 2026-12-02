import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE, SECOND_MARKETPLACE, SECOND_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { placeOf } from '$test/support/stock';
import StockPlaceList from './StockPlaceList.svelte';

const PLACES = [
    placeOf({ id: 'a', warehouseName: 'Склад на Ленина' }),
    placeOf({ id: 'b', own: true, warehouseName: 'Коледино' }),
    placeOf({ id: 'c', marketplace: SECOND_MARKETPLACE_CODE, warehouseName: 'Тверь', sellerDelivers: true }),
    placeOf({ id: 'd', own: true, warehouseName: 'Хоругвино', marketplace: SECOND_MARKETPLACE_CODE })
];
const PROPS = {
    lang: 'ru' as const,
    places: PLACES,
    marketplaces: [MARKETPLACE, SECOND_MARKETPLACE],
    hrefOf: (place: { id: string }) => `/stock?place=${place.id}`,
    dataTest: 'places'
};

/** The places of «По складам» in two groups: the marketplaces' own warehouses and the seller's warehouses at the marketplaces. */
describe('StockPlaceList', () => {
    it('draws the marketplaces’ own warehouses and the seller’s warehouses in two groups, in the order the places came, each group folded with its «?» and its count', () => {
        render(StockPlaceList, { props: PROPS });

        const own = screen.getByTestId('places-own');
        const seller = screen.getByTestId('places-seller');
        expect((own as HTMLDetailsElement).open).toBe(false);
        expect((seller as HTMLDetailsElement).open).toBe(false);
        expect(within(own).getByTestId('places-own-heading')).toHaveTextContent('Склады маркетплейсов');
        expect(within(seller).getByTestId('places-seller-heading')).toHaveTextContent('Ваши склады у маркетплейсов');
        expect(screen.getByTestId('places-own-help-button')).toBeInTheDocument();
        expect(screen.getByTestId('places-seller-help-button')).toBeInTheDocument();
        expect(screen.getByTestId('places-own-summary')).toHaveTextContent('Складов: 2');
        expect(screen.getByTestId('places-seller-summary')).toHaveTextContent('Складов: 2');
        expect(
            within(own)
                .getAllByTestId('places-card')
                .map((card) => card.getAttribute('data-place-id'))
        ).toEqual(['b', 'd']);
        expect(
            within(seller)
                .getAllByTestId('places-card')
                .map((card) => card.getAttribute('data-place-id'))
        ).toEqual(['a', 'c']);
    });

    it('makes each card a link to its place’s products and gives each its marketplace’s mark', () => {
        render(StockPlaceList, { props: PROPS });

        const cards = screen.getAllByTestId('places-card');
        const linkOf = (id: string) => {
            const card = cards.find((entry) => entry.getAttribute('data-place-id') === id);
            return card && within(card).getByTestId('places-card-link');
        };
        expect(linkOf('a')).toHaveAttribute('href', '/stock?place=a');
        expect(linkOf('d')).toHaveAttribute('href', '/stock?place=d');
        // The cards stand in the order b, d (own) and a, c (the seller's): the first marketplace's mark is plum, the second's azure.
        expect(
            screen.getAllByTestId('places-card-mark-dot').map((dot) => dot.classList.contains('bg-mark-azure'))
        ).toEqual([false, true, false, true]);
    });

    it('draws only the group that holds a place', () => {
        render(StockPlaceList, { props: { ...PROPS, places: [PLACES[0]] } });

        expect(screen.getByTestId('places-seller')).toBeInTheDocument();
        expect(screen.queryByTestId('places-own')).toBeNull();
    });
});
