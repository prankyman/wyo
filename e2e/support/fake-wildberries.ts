import { randomUUID } from 'node:crypto';
import { request } from '@playwright/test';
import { FAKE_MARKETPLACES_ADDRESS } from './fakes.js';

/**
 * The browser tests' side of the fake Wildberries (`internal/fakes/wildberries`, `docs/development.md`, «The fakes»): made-up
 * tokens in Wildberries' own shape and the fake's control calls. Fake-only: nothing here ever reaches a real marketplace (rule R3).
 *
 * The fake keeps a state of its own for every token (the `Authorization` header), so every test makes a token of its own with
 * `makeToken` — each one carries a new random id — and the tests running side by side never share a state.
 */

/** The seller the fake answers for every token until a test sets another (`newState` of `internal/fakes/wildberries/state.go`). */
export const FAKE_SELLER = { id: '00000000-0000-0000-0000-000000000001', name: 'Test seller' } as const;

/** The field `acc` of a token: its type (`TokenType` of `internal/fakes/wildberries/token.go`). */
export const TOKEN_TYPE = { base: 1, test: 2, personal: 3, service: 4 } as const;

/**
 * The bits of the field `s` the connector reads: the categories «Контент», «Аналитика», «Маркетплейс», «Статистика», «Продвижение»
 * (the advertising, Plan 12), «Поставки» (the deliveries to Wildberries' own warehouses, Plan 14) and «Финансы» (the weekly
 * realization reports, Plan 11), and «только на чтение»
 * (`internal/fakes/wildberries/token.go`).
 */
export const CATEGORY = {
    content: 1 << 1,
    analytics: 1 << 2,
    marketplace: 1 << 4,
    statistics: 1 << 5,
    promotion: 1 << 6,
    supplies: 1 << 10,
    finance: 1 << 13
} as const;
const READ_ONLY_BIT = 1 << 30;
const ALL_CATEGORIES =
    CATEGORY.content |
    CATEGORY.analytics |
    CATEGORY.marketplace |
    CATEGORY.statistics |
    CATEGORY.promotion |
    CATEGORY.supplies |
    CATEGORY.finance;

const DAY_MS = 24 * 60 * 60 * 1000;

export interface ITokenClaims {
    /** The token's type; a Personal token when left out. */
    type?: (typeof TOKEN_TYPE)[keyof typeof TOKEN_TYPE];
    /** The categories it opens; all seven of `CATEGORY` when left out. */
    categories?: number;
    /** When it stops working; 180 days from now when left out. */
    expiresAt?: Date;
    readOnly?: boolean;
    /** The seller profile it belongs to; the fake's own seller when left out. */
    seller?: string;
}

const base64url = (text: string): string => Buffer.from(text, 'utf8').toString('base64url');

/**
 * A made-up token in the shape of Wildberries' own, as `MakeToken` of `internal/fakes/wildberries/token.go` writes it: a JWT whose
 * middle part holds id, sid, acc, s, t, exp and, for a Personal or a Service token, for. The signature is made up too: neither the
 * fake nor the wyo server checks it.
 */
export function makeToken(claims: ITokenClaims = {}): string {
    const type = claims.type ?? TOKEN_TYPE.personal;
    const categories = (claims.categories ?? ALL_CATEGORIES) | (claims.readOnly ? READ_ONLY_BIT : 0);
    const expiresAt = claims.expiresAt ?? new Date(Date.now() + 180 * DAY_MS);
    const payload: Record<string, string | number | boolean> = {
        id: randomUUID(),
        sid: claims.seller ?? FAKE_SELLER.id,
        acc: type,
        s: categories,
        t: type === TOKEN_TYPE.test,
        exp: Math.floor(expiresAt.getTime() / 1000)
    };
    if (type === TOKEN_TYPE.personal) payload.for = 'self';
    if (type === TOKEN_TYPE.service) payload.for = 'asid:fake-service';
    return [
        base64url(JSON.stringify({ alg: 'ES256', typ: 'JWT' })),
        base64url(JSON.stringify(payload)),
        base64url('fake-signature')
    ].join('.');
}

/** A moment `days` days from now, less an hour, so the count of days left, rounded up, is exactly `days`. */
export function daysFromNow(days: number): Date {
    return new Date(Date.now() + days * DAY_MS - 60 * 60 * 1000);
}

/**
 * One control call of the fake for the state of `token`, sent from the test's own process (never from the page, so the page's
 * requests stay the wyo server's only); throws with the fake's answer when it refuses.
 */
async function control(token: string, path: string, body: unknown): Promise<unknown> {
    const fake = await request.newContext({ baseURL: `http://${FAKE_MARKETPLACES_ADDRESS}` });
    try {
        const response = await fake.post(`/__control/${path}`, { headers: { Authorization: token }, data: body });
        const answer: unknown = await response.json();
        if (!response.ok()) {
            throw new Error(
                `the fake Wildberries refused /__control/${path} with ${response.status()}: ${JSON.stringify(answer)}`
            );
        }
        return answer;
    } finally {
        await fake.dispose();
    }
}

/**
 * What `/__control/setup` may change; `token_refused` makes every call of the token answer 401 (`''` lifts it); `seller` is the
 * seller profile the token's calls answer, whose `sid` a token of that seller names (`makeToken({ seller })`).
 */
export interface IFakeSetup {
    token_refused?: 'expired' | 'invalid' | '';
    seller?: { sid: string; name: string };
}

export async function setUpFake(token: string, setup: IFakeSetup): Promise<void> {
    await control(token, 'setup', setup);
}

/**
 * A new assembly order (FBS) of the token's seller; returns the fake's number of it. `required_meta` names the kinds of marking
 * code Wildberries wants for the order (`sgtin`, `imei`, ...).
 */
export async function makeFakeOrder(
    token: string,
    order: {
        article: string;
        skus: string[];
        required_meta?: string[];
        chrt_id?: number;
        nm_id?: number;
        /** «Цена продавца» and «Сумма к оплате покупателем» of the order, in kopecks; the fake's own when left out. */
        sale_price?: number;
        final_price?: number;
    }
): Promise<number> {
    const answer = (await control(token, 'orders', order)) as { id: number };
    return answer.id;
}

/** The verdict Wildberries gives the codes of one kind of an order (`sgtinNotFound` refuses an `sgtin` code). */
export async function setFakeVerdict(token: string, orderId: number, key: string, decision: string): Promise<void> {
    await control(token, 'verdicts', { order: orderId, key, decision });
}

/** What Wildberries has done with an order: `declined_by_client` is the buyer's cancellation. */
export async function setFakeWbStatus(token: string, orderId: number, wbStatus: string): Promise<void> {
    await control(token, `orders/${orderId}/wb-status`, { wb_status: wbStatus });
}

/** A row of the orders feed of an order Wildberries assembles from its own warehouse (FBO). */
export interface IFakeFeedRow {
    srid: string;
    supplier_article: string;
    barcode: string;
    warehouse_name: string;
    /** The buyer's price and the seller's price of the unit, in kopecks; the fake's own when left out. */
    finished_price?: number;
    price_with_disc?: number;
    /** The moment the unit was ordered (ISO 8601); now when left out. The row still counts as changed now, so the wyo server reads it. */
    date?: string;
}

export async function addFakeFboOrder(token: string, row: IFakeFeedRow): Promise<void> {
    await control(token, 'feed', { rows: [{ ...row, warehouse_type: 'Склад WB', nm_id: 55555555 }] });
}

/**
 * One unit sold in the sales list (`/__control/sales`): the sale of the order whose `srid` is named, with the amounts of the fake
 * (the buyer paid 855 ₽, the seller's price is 900 ₽, Wildberries will pay 700 ₽) unless a test names them, in kopecks.
 * Returns the fake's number of the sale.
 */
export async function sellFakeUnit(
    token: string,
    sale: { srid: string; for_pay?: number; price_with_disc?: number; finished_price?: number }
): Promise<string> {
    const answer = (await control(token, 'sales', sale)) as { sale_id: string };
    return answer.sale_id;
}

/**
 * One unit of a product sold in the sales list (`/__control/sales`) with no order behind it: the article, barcode and size named,
 * and the amounts in kopecks the test names (the fake's own for what it leaves out: the seller's price 900 ₽, the buyer's price
 * 855 ₽, the payout 700 ₽). Returns the fake's number of the sale (`S…`), which `returnFakeSale` takes.
 */
export async function sellFakeProduct(
    token: string,
    sale: {
        article: string;
        barcode: string;
        tech_size?: string;
        /** The card's number (`nmId`), which ties the sale to the card's advertising; none when left out. */
        nm_id?: number;
        price_with_disc?: number;
        finished_price?: number;
        for_pay?: number;
    }
): Promise<string> {
    const answer = (await control(token, 'sales', sale)) as { sale_id: string };
    return answer.sale_id;
}

/**
 * A campaign of the token's seller that advertised the card `nm_id` on `day` (`/__control/advertising/run`, Plan 12): Wildberries
 * charged 300 ₽ from the balance and 100 ₽ from the bonuses for it, and its statistics tie 200,10 ₽ of it to the card (150,10 ₽ in
 * the search, 50,00 ₽ in the recommendations); the rest is the campaign's, no product's.
 */
export async function runFakeAdvertising(
    token: string,
    run: { day: string; name: string; nm_id: number }
): Promise<void> {
    await control(token, 'advertising/run', run);
}

/** The buyer returns the unit of the sale `saleId`: a row `R…` of the same product is added, carrying the sale's amounts. Returns its number. */
export async function returnFakeSale(token: string, saleId: string): Promise<string> {
    const answer = (await control(token, `sales/${saleId}/return`, {})) as { sale_id: string };
    return answer.sale_id;
}

/** A product of the token's seller: a card with one size; the fake gives it its size's number (`chrt_id`) and the card's (`nm_id`). */
export interface IFakeWbProduct {
    article: string;
    title: string;
    tech_size?: string;
    skus: string[];
}

export async function addFakeWbProduct(
    token: string,
    product: IFakeWbProduct
): Promise<{ chrt_id: number; nm_id: number }> {
    return (await control(token, 'products', product)) as { chrt_id: number; nm_id: number };
}

/** A delivery to one of Wildberries' own warehouses (`/__control/deliveries`, Plan 14): its goods, its status (1 to 6), its day. */
export interface IFakeWbDelivery {
    goods: { chrt_id?: number; barcode?: string; units: number }[];
    status: number;
    supply_date: string;
    warehouse_id: number;
    warehouse_name: string;
}

/** Makes a delivery at the fake Wildberries; it answers the delivery's number (none while it is an order, status 1). */
export async function addFakeWbDelivery(
    token: string,
    delivery: IFakeWbDelivery
): Promise<{ supply_id: number | null; preorder_id: number }> {
    return (await control(token, 'deliveries', delivery)) as { supply_id: number | null; preorder_id: number };
}

/** The number the seller set for a size in one of the seller's warehouses (`/__control/stocks`). */
export async function setFakeWbSellerStock(
    token: string,
    stock: { warehouse_id: number; chrt_id: number; amount: number }
): Promise<void> {
    await control(token, 'stocks', stock);
}

/** A row of the report of Wildberries' own warehouses: a size in a warehouse with its numbers (`/__control/wb-stock`). */
export interface IFakeWbOwnStock {
    chrt_id: number;
    warehouse_id: number;
    warehouse_name: string;
    region_name?: string;
    quantity: number;
    in_way_to_client?: number;
    in_way_from_client?: number;
}

export async function setFakeWbOwnStock(token: string, row: IFakeWbOwnStock): Promise<void> {
    await control(token, 'wb-stock', row);
}
