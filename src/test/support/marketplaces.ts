import type { TJournalEntry } from '$lib/components/journal/types';
import type {
    TAccount,
    TMarketplace,
    TMoneyReading,
    TSalesReading,
    TSecondKey
} from '$lib/components/marketplaces/types';
import type { TOrder, TOrderDetails, TOrderLine } from '$lib/components/orders/types';

/**
 * The marketplace data the tests of the wyo interface share: one adapter as the wyo server describes it, and builders of an
 * account, an order and a journal row in the shapes of `api/wyo.yaml`. It is the one test file that holds a marketplace's code and
 * name (`marketplace-name-policy.test.ts` names it with its reason): every other test takes them from here. Times are at midday.
 */

/** The adapter's code, as the wyo server sends it. */
export const MARKETPLACE_CODE = 'wildberries';
/** The adapter's name, as `marketplace.<code>.name` words it. */
export const MARKETPLACE_NAME = 'Wildberries';

/** A second adapter, whose key has a field that is not secret and which gives each order its own deadline. */
export const SECOND_MARKETPLACE_CODE = 'ozon';
/** The second adapter's name, as `marketplace.<code>.name` words it. */
export const SECOND_MARKETPLACE_NAME = 'Ozon';

export const MARKETPLACE: TMarketplace = {
    code: MARKETPLACE_CODE,
    mark: 'plum',
    keyFields: [{ name: 'token', secret: true }],
    capabilities: [
        'key.check',
        'warehouses.read',
        'orders.new',
        'orders.states',
        'orders.feed',
        'orders.confirm',
        'labels.fetch',
        'codes.report',
        'codes.verdict',
        'handover.group',
        'handover.close',
        'handover.documents'
    ],
    handoverSettings: [
        { name: 'shipping_type', choices: ['selfShipping', 'transportCompany'] },
        { name: 'city', choices: [] },
        { name: 'office_type', choices: ['sc', 'sw', 'pp', 'pfc', 'gpp'] }
    ],
    givesDeadline: false,
    exchangeFlow: 'confirm',
    handoverSteps: ['batch', 'move', 'boxes', 'shipping', 'close', 'documents'],
    receivesNotifications: false,
    secondKeyFields: [],
    advertisingInMoneyDocument: false
};

/**
 * The second adapter: a key of two fields, the first not secret (an account number the card shows in full) and the second
 * secret; the orders come with their own deadline; none of the parts that write to the exchange with a fulfilment centre.
 */
export const SECOND_MARKETPLACE: TMarketplace = {
    code: SECOND_MARKETPLACE_CODE,
    mark: 'azure',
    keyFields: [
        { name: 'client_id', secret: false },
        { name: 'api_key', secret: true }
    ],
    capabilities: ['key.check', 'warehouses.read', 'orders.new', 'orders.states', 'orders.feed'],
    handoverSettings: [],
    givesDeadline: true,
    exchangeFlow: 'confirm',
    handoverSteps: ['batch', 'move', 'boxes', 'shipping', 'close', 'documents'],
    receivesNotifications: false,
    secondKeyFields: [],
    advertisingInMoneyDocument: false
};

/**
 * The second adapter with an optional second key of two fields, the first not secret and the second secret, whose money
 * documents already hold its advertising: its card draws the section of the second key (`SecondKeySection`).
 */
export const SECOND_KEY_MARKETPLACE: TMarketplace = {
    ...SECOND_MARKETPLACE,
    secondKeyFields: [
        { name: 'client_id', secret: false },
        { name: 'client_secret', secret: true }
    ],
    advertisingInMoneyDocument: true
};

/** A third adapter: its key is one secret value, it gives each order its own deadline and it sends notifications. */
export const THIRD_MARKETPLACE_CODE = 'yandex';
/** The third adapter's name, as `marketplace.<code>.name` words it. */
export const THIRD_MARKETPLACE_NAME = 'Яндекс Маркет';

export const THIRD_MARKETPLACE: TMarketplace = {
    code: THIRD_MARKETPLACE_CODE,
    mark: 'yellow',
    keyFields: [{ name: 'api_key', secret: true }],
    capabilities: ['key.check', 'warehouses.read', 'orders.changes', 'orders.named', 'notifications.receive'],
    handoverSettings: [],
    givesDeadline: true,
    exchangeFlow: 'confirm',
    handoverSteps: ['batch', 'move', 'boxes', 'shipping', 'close', 'documents'],
    receivesNotifications: true,
    secondKeyFields: [],
    advertisingInMoneyDocument: true
};

/**
 * A fourth adapter: its key is one secret value, it gives each order its own deadline, it gives no list of the seller's
 * warehouses (a warehouse appears with the first order that names it) and it keeps shops of the seller's own.
 */
export const FOURTH_MARKETPLACE_CODE = 'megamarket';
/** The fourth adapter's name, as `marketplace.<code>.name` words it. */
export const FOURTH_MARKETPLACE_NAME = 'Мегамаркет';

export const FOURTH_MARKETPLACE: TMarketplace = {
    code: FOURTH_MARKETPLACE_CODE,
    mark: 'rose',
    keyFields: [{ name: 'token', secret: true }],
    capabilities: ['key.check', 'warehouses.read', 'orders.new', 'orders.states', 'products.read', 'stock.read'],
    handoverSettings: [],
    givesDeadline: true,
    exchangeFlow: 'confirm',
    handoverSteps: [],
    receivesNotifications: false,
    secondKeyFields: [],
    advertisingInMoneyDocument: false,
    warehousesFromOrders: true
};

/**
 * The second adapter once it takes part in the exchange: it reports the packing instead of confirming an order, fetches the
 * labels after it, and its hand-over has four steps (no transport boxes, no shipping settings, so it declares no setting).
 */
export const PACKING_MARKETPLACE: TMarketplace = {
    ...SECOND_MARKETPLACE,
    capabilities: [
        'key.check',
        'warehouses.read',
        'orders.new',
        'orders.states',
        'orders.feed',
        'orders.pack',
        'labels.fetch',
        'codes.report',
        'codes.verdict',
        'handover.group',
        'handover.close',
        'handover.documents'
    ],
    exchangeFlow: 'pack',
    handoverSteps: ['batch', 'move', 'close', 'documents']
};

/** A working account with a Personal key that ends in 180 days; `overrides` change what a test needs. */
export function accountOf(overrides: Partial<TAccount> = {}): TAccount {
    return {
        id: 7,
        marketplace: MARKETPLACE_CODE,
        name: 'Магазин одежды',
        state: 'working',
        test: false,
        sellerName: 'ИП Иванов',
        keyLast4: 'a1b2',
        keyType: 'personal',
        keyExpiresAt: '2027-05-16T12:00:00',
        missingCategories: [],
        readOnly: false,
        deadlineHours: 48,
        lastCheckAt: '2026-11-18T12:00:00',
        lastSuccessAt: '2026-11-18T12:30:00',
        failuresInRow: 0,
        hasOrders: true,
        createdAt: '2026-11-17T12:00:00',
        ...overrides
    };
}

/** The field of the second key that is not secret, as the second adapter's account shows it in full. */
export const SECOND_KEY_SHOWN = '123456@advertising.performance.ozon.ru';

/** An account's second key as the wyo server shows it: the field that is not secret in full, the last four characters of the secret, accepted at midday on the 18th of November. */
export function secondKeyOf(overrides: Partial<TSecondKey> = {}): TSecondKey {
    return {
        shown: SECOND_KEY_SHOWN,
        last4: 'k9z2',
        state: 'checked',
        lastCheckAt: '2026-11-18T12:00:00',
        savedAt: '2026-11-17T12:00:00',
        ...overrides
    };
}

/** How far the account's sales have been read (`Account.sales`): read, with the history done; a test changes what it needs. */
export function salesReadingOf(overrides: Partial<TSalesReading> = {}): TSalesReading {
    return {
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        reads: true,
        read: true,
        historyDone: true,
        ...overrides
    };
}

/** An account whose money documents are read, with the recent ones read at midday on the 18th of November and the history done. */
export function moneyReadingOf(overrides: Partial<TMoneyReading> = {}): TMoneyReading {
    return {
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        reads: true,
        readAt: '2026-11-18T12:00:00',
        historyBegun: true,
        historyLeft: 0,
        historyDone: true,
        ...overrides
    };
}

/** The one product of a Wildberries-like order: a dress, one unit. */
export function lineOf(overrides: Partial<TOrderLine> = {}): TOrderLine {
    return {
        productId: '987654',
        article: 'DRESS-RED-42',
        barcodes: ['2040000000017'],
        kind: 'Платья',
        brand: 'Северный ветер',
        size: '42',
        quantity: 1,
        ...overrides
    };
}

/** A new FBS order of the account above, created at midday, due 48 hours later, of one line. */
export function orderOf(overrides: Partial<TOrder> = {}): TOrder {
    return {
        id: 101,
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        scheme: 'fbs',
        test: false,
        number: '4455667788',
        basket: '1234567',
        warehouse: 'Склад на Ленина',
        lines: [lineOf()],
        createdAt: '2026-11-17T12:00:00',
        deadlineAt: '2026-11-19T12:00:00',
        state: 'new',
        marketplaceStatus: { seller: 'new', marketplace: 'waiting' },
        updatedAt: '2026-11-17T12:30:00',
        ...overrides
    };
}

/** An order's details: the order, its history and the orders it was split into (none by default). */
export function orderDetailsOf(overrides: Partial<TOrderDetails> = {}): TOrderDetails {
    return { order: orderOf(), events: [], parts: [], ...overrides };
}

/** A journal row of a request that was answered with success. */
export function journalEntryOf(overrides: Partial<TJournalEntry> = {}): TJournalEntry {
    return {
        id: 501,
        at: '2026-11-18T12:00:00',
        accountId: 7,
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        method: 'GET',
        path: '/api/v3/orders/new',
        status: 200,
        outcome: 'done',
        durationMs: 312,
        job: 'orders.new',
        ...overrides
    };
}
