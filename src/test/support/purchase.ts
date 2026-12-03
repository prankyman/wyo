import type {
    TMyStock,
    TPurchaseDelivery,
    TPurchaseDetails,
    TPurchaseList,
    TPurchasePlace,
    TPurchaseRow,
    TPurchaseSales,
    TPurchaseSettingsView,
    TSupplierOrder
} from '$lib/components/purchase/types';
import { MARKETPLACE_CODE } from './marketplaces';

/**
 * The purchase data the tests of the page «Закупка» share, in the shapes of `api/wyo.yaml`: the speed of sales, a counted product,
 * its places and settings, the owner's numbers and the page's list. A product is the red dress that sells 3,3 units a day with 30
 * units at the marketplaces, 10 in the owner's own warehouse and 20 ordered: 60 in all, enough for 12 days, to be ordered at once.
 * `overrides` change what a test needs. Times are at midday.
 */

/** Over 30 days: 96 units ordered, 6 cancelled, 3 days without stock: (96 − 6) ÷ 27 = 3,3 a day. */
export function salesOf(overrides: Partial<TPurchaseSales> = {}): TPurchaseSales {
    return { days: 30, noStock: 3, ordered: 96, cancelled: 6, units: 90, counted: 27, ...overrides };
}

/** A product that is due: red, because 60 units last 18 days and the delivery takes 21. */
export function purchaseRowOf(overrides: Partial<TPurchaseRow> = {}): TPurchaseRow {
    return {
        id: 'b:2040000000017',
        article: 'DRESS-RED-42',
        name: 'Платье красное',
        barcodes: ['2040000000017'],
        state: 'due',
        urgent: true,
        sales: salesOf(),
        marketplaces: 30,
        mine: 10,
        have: 40,
        onTheWay: 0,
        planned: 0,
        long: 0,
        hidden: [],
        ordered: 20,
        total: 60,
        lasts: 12,
        orderBy: '2026-12-03',
        buy: 144,
        price: 30000,
        sum: 4_320_000,
        earliest: { name: 'Коледино', lasts: 3 },
        supplier: 'Фабрика Север',
        leadDays: 21,
        late: 0,
        ...overrides
    };
}

/** A place that holds the dress: the marketplace's own warehouse, 15 units, 2,0 a day. */
export function purchasePlaceOf(overrides: Partial<TPurchasePlace> = {}): TPurchasePlace {
    return {
        id: 'own:7:Коледино',
        name: 'Коледино',
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        own: false,
        available: 15,
        sales: salesOf({ ordered: 60, cancelled: 6, units: 54, counted: 27 }),
        lasts: 7,
        ...overrides
    };
}

/** The settings of the dress: the delivery is its own 21 days, the rest are the defaults of «Настройки». */
export function settingsViewOf(overrides: Partial<TPurchaseSettingsView> = {}): TPurchaseSettingsView {
    return {
        leadDays: { value: 21, own: true },
        coverDays: { value: 30, own: false },
        safetyDays: { value: 7, own: false },
        pack: { value: 12, own: true },
        supplier: 'Фабрика Север',
        notBought: false,
        notBoughtOwn: false,
        ...overrides
    };
}

/** «На моём складе»: 10 units typed on 5 November. */
export function myStockOf(overrides: Partial<TMyStock> = {}): TMyStock {
    return { units: 10, setOn: '2026-11-05', source: 'typed', ...overrides };
}

/** An open entry of «Заказано у поставщика»: 20 units expected on 10 December. */
export function supplierOrderOf(overrides: Partial<TSupplierOrder> = {}): TSupplierOrder {
    return {
        id: 5,
        units: 20,
        expectedOn: '2026-12-10',
        note: 'Счёт 14',
        state: 'open',
        createdAt: '2026-12-01T12:00:00',
        ...overrides
    };
}

/** A delivery of the dress on its way to the marketplace's warehouse Коледино: 30 of 50 units not accepted yet, planned for 1 December. */
export function deliveryOf(overrides: Partial<TPurchaseDelivery> = {}): TPurchaseDelivery {
    return {
        accountName: 'Магазин одежды',
        marketplace: MARKETPLACE_CODE,
        number: '4560123',
        state: 'Идёт приёмка',
        warehouse: 'Коледино',
        day: '2026-12-01',
        units: 30,
        planned: 50,
        counts: 'on_the_way',
        inStock: false,
        ...overrides
    };
}

/** The product with its panel: one own place, its settings, «На моём складе» and one open entry. */
export function purchaseDetailsOf(overrides: Partial<TPurchaseDetails> = {}): TPurchaseDetails {
    return {
        product: purchaseRowOf(),
        period: { from: '2026-11-03', to: '2026-12-02', days: 30 },
        since: '2026-11-20',
        places: [purchasePlaceOf()],
        unplaced: salesOf({ ordered: 6, cancelled: 0, units: 6, counted: 27 }),
        realPlaces: [],
        settings: settingsViewOf(),
        mine: myStockOf(),
        orders: [supplierOrderOf()],
        hasKeys: true,
        deliveries: [],
        ...overrides
    };
}

/** The page's list: the dress and the counts of the states. */
export function purchaseListOf(overrides: Partial<TPurchaseList> = {}): TPurchaseList {
    return {
        products: [purchaseRowOf()],
        counts: { due: 1, soon: 0, enough: 0, noSales: 0, notBought: 0 },
        suppliers: ['Фабрика Север'],
        total: 1,
        page: 1,
        pageSize: 50,
        period: { from: '2026-11-03', to: '2026-12-02', days: 30 },
        accounts: 1,
        since: '2026-11-20',
        readAt: '2026-12-03T12:00:00',
        ...overrides
    };
}
