import { randomUUID } from 'node:crypto';
import { fakeCalls, fakeControl, type IFakeCall } from './fake-control.js';

/**
 * The browser tests' side of the fake Мегамаркет (`internal/fakes/megamarket`, `docs/development.md`, «The fakes»): made-up tokens
 * and the fake's control calls. Fake-only: nothing here ever reaches the real Мегамаркет (rule R3).
 *
 * The fake shares an address with the other fake marketplaces and is told apart by the first part of the path, the host of
 * Мегамаркет's API. It keeps a state of its own for every token and refuses a token no setup made known, so every test makes a token
 * of its own with `makeMegamarketToken`. The field names below are the control calls' own (`internal/fakes/megamarket/control.go`).
 */

/** The host of Мегамаркет's API: the first part of every path the fake answers. */
export const FAKE_MEGAMARKET_HOST = 'api.megamarket.tech';

const LABEL = 'the fake Мегамаркет';

/** A made-up token of no real cabinet, new on every call. */
export function makeMegamarketToken(): string {
    return `mm-${randomUUID().replaceAll('-', '')}`;
}

/** A card of the catalogue: the seller's article (`offerId`), Мегамаркет's number (`goodsId`), and its status (ACTIVE when left out). */
export interface IFakeMegamarketCard {
    offerId: string;
    goodsId: number;
    name: string;
    brand?: string;
    barcodes: string[];
    status?: string;
}

/** A shop of the seller, by the seller's own id. */
export interface IFakeMegamarketShop {
    id: string;
    caption: string;
    address: string;
    timezone: string;
    isActive: boolean;
}

export interface IFakeMegamarketSetup {
    cards?: IFakeMegamarketCard[];
    shops?: IFakeMegamarketShop[];
    shopsClosed?: boolean;
    /** The locations whose stock/get answers 403. */
    stockRefused?: (string | number)[];
}

/** Where a shipment is collected: Мегамаркет's number of the location, and the seller's own id of it. */
export interface IFakeMegamarketLocation {
    locationId: number;
    name: string;
    address?: string;
    externalId: string;
}

export interface IFakeMegamarketShipment {
    serviceScheme: 'DELIVERY_BY_MERCHANT' | 'COLLECT_BY_CUSTOMER' | 'DELIVERY_BY_GOODS';
    deliveryOperator?: '' | 'CDEK';
    status?: string;
    location: IFakeMegamarketLocation;
    confirmedTimeLimit?: string;
    packingTimeLimit?: string;
    deliveryDateTo?: string;
    reserveExpirationDate?: string;
    items: { offerId: string; goodsId: number; name: string; price: number; status?: string }[];
}

/** A made-up cabinet: two cards, one of them blocked; a shop that works and one switched off; a DBS warehouse and a shop's place. */
export const FAKE_MEGAMARKET_WAREHOUSE: IFakeMegamarketLocation = {
    locationId: 77,
    name: 'Север',
    address: 'Москва, ул. Северная, 3',
    externalId: 'WH-NORTH'
};
export const FAKE_MEGAMARKET_SHOP_PLACE: IFakeMegamarketLocation = {
    locationId: 91,
    name: 'Магазин на Ленина',
    address: 'Москва, ул. Ленина, 1',
    externalId: 'STORE-1'
};
export const FAKE_MEGAMARKET_CABINET: IFakeMegamarketSetup = {
    cards: [
        { offerId: 'MUG', goodsId: 1001, name: 'Кружка', barcodes: ['4600000015001'] },
        { offerId: 'PLATE', goodsId: 1002, name: 'Тарелка', barcodes: ['4600000015002'], status: 'BLOCKED' }
    ],
    shops: [
        {
            id: 'STORE-1',
            caption: 'Магазин на Ленина',
            address: 'Москва, ул. Ленина, 1',
            timezone: 'Europe/Moscow',
            isActive: true
        },
        {
            id: 'STORE-2',
            caption: 'Магазин на Мира',
            address: 'Москва, ул. Мира, 2',
            timezone: 'Europe/Moscow',
            isActive: false
        }
    ]
};

/** Makes the token known and sets the parts named. */
export async function setUpFakeMegamarket(token: string, setup: IFakeMegamarketSetup): Promise<void> {
    await fakeControl(LABEL, FAKE_MEGAMARKET_HOST, token, 'setup', setup);
}

/** Makes a shipment at the fake and returns its number. */
export async function makeFakeMegamarketShipment(token: string, shipment: IFakeMegamarketShipment): Promise<string> {
    const answer = (await fakeControl(LABEL, FAKE_MEGAMARKET_HOST, token, 'shipments', shipment)) as {
        shipmentId: string;
    };
    return answer.shipmentId;
}

/** Sets a shipment's status. */
export async function setFakeMegamarketStatus(token: string, shipmentId: string, status: string): Promise<void> {
    await fakeControl(LABEL, FAKE_MEGAMARKET_HOST, token, 'shipments/status', { shipmentId, status });
}

/** Sets one product's numbers at one location. */
export async function setFakeMegamarketStock(
    token: string,
    stock: { locationId: number; offerId: string; remainQuantity: number; sourceQuantity: number }
): Promise<void> {
    await fakeControl(LABEL, FAKE_MEGAMARKET_HOST, token, 'stock', stock);
}

/** The ends of the paths of the six methods the wyo server may call: each only reads. */
export const FAKE_MEGAMARKET_READS = [
    '/order/search',
    '/order/get',
    '/store/find',
    '/card/get',
    '/card/getAttributes',
    '/stock/get'
];

/** Every call the fake received for the state of `token`, oldest first. */
export async function fakeMegamarketCalls(token: string): Promise<IFakeCall[]> {
    return fakeCalls(LABEL, FAKE_MEGAMARKET_HOST, token);
}
