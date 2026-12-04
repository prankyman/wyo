import type { components } from '$lib/api/wyo-api';

/** One marketplace adapter as the wyo server describes it (`GET /api/v1/marketplaces`): its code, mark, key form and capabilities. */
export type TMarketplace = components['schemas']['Marketplace'];
export type TMarketplaceList = components['schemas']['MarketplaceList'];
/** One field of an adapter's key form; a `secret` one is drawn as a secret box. */
export type TKeyField = components['schemas']['KeyField'];

/** One seller account on one marketplace, with its key's health (`GET /api/v1/accounts`). The key itself never comes. */
export type TAccount = components['schemas']['Account'];
/** How far an account's sales have been read (`Account.sales`). */
export type TSalesReading = components['schemas']['SalesReading'];
/** How far an account's money documents (the marketplace's financial reports) have been read (`Account.money`). */
export type TMoneyReading = components['schemas']['MoneyReading'];
/** An account's optional second key (`Account.secondKey`): its field that is not secret, the last four characters of its secret, its state. */
export type TSecondKey = components['schemas']['SecondKey'];
/** How far an account's advertising has been read (`Account.advertising`). */
export type TAccountAdvertising = components['schemas']['AdvertisingReading'];
export type TAccountList = components['schemas']['AccountList'];
export type TAccountState = components['schemas']['AccountState'];

/** One shop of an account whose marketplace keeps several shops in one account (`Account.shops`). */
export type TShop = components['schemas']['Shop'];
/** A warehouse the marketplace gives no list of, learned from the first order that named it (`Account.learnedWarehouses`). */
export type TLearnedWarehouse = components['schemas']['LearnedWarehouse'];
/** An account's notification address and whether the marketplace's notifications arrive (`Account.notifications`). */
export type TAccountNotifications = components['schemas']['AccountNotifications'];
