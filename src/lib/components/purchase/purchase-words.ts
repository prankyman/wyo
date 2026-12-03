import type { TOrderLine } from '$lib/components/orders/types';
import type { TTone } from '$lib/components/ui/status-tones';
import { decimalText, formatCount } from '$lib/i18n/format-number';
import { formatIsoDay } from '$lib/i18n/format-date';
import { t } from '$lib/i18n/i18n';
import { PURCHASE_STATE_FILTERS } from '$lib/validation/purchase';
import { formatMoneyMajor } from '$lib/money/format';
import { kopecksToText } from '$lib/money/kopecks';
import { tPlural } from '$lib/i18n/plural';
import type { TLocale } from '$lib/i18n/types';
import type { TPurchaseRow, TPurchaseSales, TPurchaseState } from './types';

/**
 * The words of the page «Закупка» that depend on the data: the speed of sales as a number of units a day, the days a stock lasts,
 * the day to order by, the day of an entry's expected arrival and how late it is, and a product as the product cell of the order
 * list reads it. One home, so the table, the details and the file of the list word the same number the same way. Every number
 * comes from the wyo server's own count (`internal/purchase`); nothing here counts what to buy.
 */

/** The states in the order the page draws them: «Пора заказать» first. */
export const PURCHASE_STATES: readonly TPurchaseState[] = PURCHASE_STATE_FILTERS;

/** The «Хватит на» above which the page says «больше 365 дней» instead of a number. */
export const LASTS_LIMIT = 365;

/** What a cell holds where wyo has no number. */
export const NO_NUMBER = '—';

/** The tone of a state's badge: red «Пора заказать» when the stock runs out before an order made today arrives, orange when only the reserve is used. */
export function purchaseTone(state: TPurchaseState, urgent: boolean): TTone {
    switch (state) {
        case 'due':
            return urgent ? 'stop' : 'warn';
        case 'soon':
            return 'wait';
        case 'enough':
            return 'ok';
        default:
            return 'off';
    }
}

/** A product as the product cell of the order list (`ProductCell`) reads a line: one unit of it, with what the catalogue knows. */
export function purchaseProductLine(row: Pick<TPurchaseRow, 'id' | 'article' | 'name' | 'barcodes'>): TOrderLine {
    return {
        productId: row.id,
        article: row.article !== '' ? row.article : undefined,
        name: row.name !== '' ? row.name : undefined,
        barcodes: row.barcodes,
        quantity: 1
    };
}

/** The units a day, as a number: the units ordered less the cancelled ones over the counted days; null when the speed is empty. */
export function speedOf(sales: TPurchaseSales): number | null {
    return sales.why === undefined && sales.counted > 0 ? sales.units / sales.counted : null;
}

/** «3,3»: the speed with one place after the comma; a dash when wyo cannot count it. */
export function speedText(sales: TPurchaseSales, lang: TLocale): string {
    const speed = speedOf(sales);
    return speed === null ? NO_NUMBER : decimalText(speed.toFixed(1), lang);
}

/** A number of days in words: «3 дня». */
export function daysText(count: number, lang: TLocale): string {
    return tPlural('purchase.days', count, lang);
}

/** «Хватит на»: «3 дня», «больше 365 дней», a dash when the speed is empty. */
export function lastsText(lasts: number | undefined, lang: TLocale): string {
    if (lasts === undefined) return NO_NUMBER;
    return lasts > LASTS_LIMIT ? t('purchase.lasts.over', lang, { limit: LASTS_LIMIT }) : daysText(lasts, lang);
}

/** A whole count of units as the language writes it, a dash when there is none to say. */
export function unitsText(count: number | undefined, lang: TLocale): string {
    return count === undefined ? NO_NUMBER : formatCount(count, lang);
}

/**
 * «В пути» (Plan 14): the units on their way to the marketplaces' own warehouses and not yet accepted, as the wyo server counted
 * them — 0 is a real 0. A marketplace whose key does not open the goods on their way makes it «не видно», alone or after the
 * units the others give: wyo does not know what goes to that marketplace and never writes a 0 for it.
 */
export function onTheWayText(row: TPurchaseRow, lang: TLocale): string {
    if (row.hidden.length === 0) return formatCount(row.onTheWay, lang);
    if (row.onTheWay === 0) return t('purchase.onTheWay.hidden', lang);
    return t('purchase.onTheWay.partly', lang, { units: formatCount(row.onTheWay, lang) });
}

/** The day `n` days after (or before, when negative) a day `YYYY-MM-DD`, as `YYYY-MM-DD`; read and written in UTC, so no zone moves it. */
export function addDays(day: string, n: number): string {
    const moment = new Date(`${day}T12:00:00.000Z`);
    moment.setUTCDate(moment.getUTCDate() + n);
    return moment.toISOString().slice(0, 10);
}

/** How many days `to` is after `from` (negative when before), both `YYYY-MM-DD`. */
export function daysBetween(from: string, to: string): number {
    return Math.round((Date.parse(`${to}T12:00:00.000Z`) - Date.parse(`${from}T12:00:00.000Z`)) / 86_400_000);
}

/** «Заказать до»: «сегодня» on the day itself or when it is past, else the day written out; a dash without a day. */
export function orderByText(orderBy: string | undefined, today: string, lang: TLocale): string {
    if (orderBy === undefined) return NO_NUMBER;
    return orderBy <= today ? t('purchase.orderBy.today', lang) : formatIsoDay(orderBy, lang);
}

/** How many days ago an entry's expected day passed; 0 while it has not passed (the day itself is not late). */
export function overdueDays(expectedOn: string, today: string): number {
    return Math.max(daysBetween(expectedOn, today), 0);
}

/** Why the speed is empty, in words with the period's days; null when the speed is counted. */
export function noSpeedText(sales: TPurchaseSales, lang: TLocale): string | null {
    return sales.why === undefined ? null : t(`purchase.noSpeed.${sales.why}`, lang, { days: sales.days });
}

/** The number of days after which «На моём складе» is marked «проверьте, верно ли оно сейчас»: wyo does not know when those units sell. */
export const MY_STOCK_OLD_DAYS = 30;

/** «На моём складе» typed more than 30 days before `today` (both `YYYY-MM-DD`); the 30th day is not yet old. */
export function myStockIsOld(setOn: string, today: string): boolean {
    return daysBetween(setOn, today) > MY_STOCK_OLD_DAYS;
}

/** An amount of whole kopecks written as roubles in a sentence («43 200,00 ₽»); a dash where wyo has no amount. */
export function moneyText(kopecks: number | undefined, lang: TLocale): string {
    if (kopecks === undefined) return NO_NUMBER;
    return `${formatMoneyMajor(kopecksToText(kopecks), lang)}\u00a0₽`;
}
