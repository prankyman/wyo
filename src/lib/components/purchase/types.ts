import type { components } from '$lib/api/wyo-api';

/** One state of a product on «Закупка»: «Пора заказать», «Скоро», «Хватает», «Нет продаж» or «Не закупаю» (`GET /api/v1/purchase`). */
export type TPurchaseState = components['schemas']['PurchaseState'];
/** One matched product counted by wyo: its speed of sales, what the seller has and has ordered, how many days it lasts and how many units to buy. */
export type TPurchaseRow = components['schemas']['PurchaseRow'];
export type TPurchaseList = components['schemas']['PurchaseList'];
/** How many products each state holds among those that answer the supplier and the search. */
export type TPurchaseCounts = components['schemas']['PurchaseCounts'];
/** The speed of sales over the period: units ÷ counted days, with the reason when it is empty. */
export type TPurchaseSales = components['schemas']['PurchaseSales'];
export type TPurchasePeriod = components['schemas']['PurchasePeriod'];
/** One product with every number and how it was counted, its places, its settings and the owner's numbers. */
export type TPurchaseDetails = components['schemas']['PurchaseDetails'];
export type TPurchasePlace = components['schemas']['PurchasePlace'];
export type TPurchaseRealPlace = components['schemas']['PurchaseRealPlace'];
export type TPurchaseSettingsView = components['schemas']['PurchaseSettingsView'];
export type TPurchaseSettingValue = components['schemas']['PurchaseSettingValue'];
/** «На моём складе»: the units the owner typed for a warehouse no marketplace knows. */
export type TMyStock = components['schemas']['MyStock'];
/** One entry of «Заказано у поставщика». */
export type TSupplierOrder = components['schemas']['SupplierOrder'];
/** The warehouse that runs out first and in how many days. */
export type TPurchaseEarliest = components['schemas']['PurchaseEarliest'];
/** What one delivery to a marketplace's own warehouse carries of a product, and what it counts in «В пути» (Plan 14). */
export type TPurchaseDelivery = components['schemas']['PurchaseDelivery'];
/** An account of a product whose key lacks the category that opens the goods on their way. */
export type TPurchaseHidden = components['schemas']['PurchaseHidden'];
