import type { TOrderLine } from '$lib/components/orders/types';
import { stockProductLine } from '$lib/components/stock/stock-numbers';
import { formatDate, zoneCalendarDay } from '$lib/i18n/format-date';
import { hasMessage, t } from '$lib/i18n/i18n';
import { formatMoneyMajor, formatWholeMoney } from '$lib/money/format';
import { kopecksToText } from '$lib/money/kopecks';
import type { TLocale } from '$lib/i18n/types';
import type { TChargeName, TCostPriceProduct, TProfitProduct, TSale } from './types';

/**
 * The words of the page «Прибыль» that depend on the data: how a charge a marketplace named is worded, a sum in roubles inside a
 * sentence, and a product or a sale read as the product line of the order list (`ProductCell`). One home, so the tables, the
 * details and the cards word the same thing the same way.
 */

/**
 * A charge the marketplace names, worded: its name and its «?». A kind a marketplace names only by a number (`names`: the marketplace's
 * own name and description, as the wyo server read them from its documents) is worded with that name and that description. Else the
 * marketplace's own text — `marketplace.<code>.charge.<kind>`,
 * «Название: что это такое» — is looked for in the texts of each marketplace in `codes` (the business's card holds the charges of
 * several), and the part before the first colon is the name. A kind no text knows is shown as the marketplace wrote it, with the
 * general explanation. A marketplace is named only in its own texts, so a new marketplace adds its texts and no screen changes.
 */
export function chargeWords(
    kind: string,
    codes: readonly string[],
    lang: TLocale,
    names: readonly TChargeName[] = []
): { label: string; help: string } {
    const named = names.find((name) => name.number === kind && codes.includes(name.marketplace));
    if (named) return { label: named.name, help: named.description };
    for (const code of codes) {
        const key = `marketplace.${code}.charge.${kind}`;
        if (!hasMessage(key, lang)) continue;
        const text = t(key, lang);
        const colon = text.indexOf(': ');
        return { label: colon > 0 ? text.slice(0, colon) : text, help: text };
    }
    const own = `profit.charge.own.${kind}`;
    if (hasMessage(own, lang)) return { label: t(own, lang), help: t(`${own}.help`, lang) };
    return { label: kind, help: t('profit.charge.help', lang) };
}

/**
 * A «?» text that may carry a marketplace's own words: the general text `baseKey`, then, for each marketplace of `codes` that has
 * one, its own sentence (`ownKey` gives the key of it for a marketplace's code). A marketplace is named only in its own texts
 * (rule R6), so an example or a term that names a marketplace stands in its family and the general text names none.
 */
export function helpWithOwnWords(
    baseKey: string,
    ownKey: (code: string) => string,
    codes: readonly string[],
    lang: TLocale
): string {
    const own = codes
        .map(ownKey)
        .filter((key) => hasMessage(key, lang))
        .map((key) => t(key, lang));
    return [t(baseKey, lang), ...own].join(' ');
}

/** The key of what a marketplace's quick reading counts and what it leaves out («Что учтено»), in the marketplace's own texts. */
export function profitCountedKey(marketplace: string): string {
    return `marketplace.${marketplace}.profit.counted`;
}

/** A sum of kopecks inside a sentence: «300 ₽» when it has no kopecks, «320,50 ₽» when it has. */
export function rublesText(kopecks: number, lang: TLocale): string {
    const text = kopecksToText(kopecks);
    return `${kopecks % 100 === 0 ? formatWholeMoney(text, lang) : formatMoneyMajor(text, lang)}\u00A0₽`;
}

/** A product only a record names (`products` empty) as one product line of the list: what the cost-price record knows. */
export function costProductLine(product: TCostPriceProduct): TOrderLine {
    return {
        productId: product.id,
        article: product.article === '' ? undefined : product.article,
        name: product.name === '' ? undefined : product.name,
        barcodes: product.barcodes,
        quantity: 1
    };
}

/**
 * The lines `ProductCell` draws for a matched product: each marketplace product the matching rule joined, or the product itself,
 * each with the seller's article.
 */
export function profitProductLines(item: TProfitProduct): TOrderLine[] {
    return item.products.length > 0
        ? item.products.map((product) => stockProductLine(product))
        : [costProductLine(item.product)];
}

/**
 * The stage of a record's amounts: `rowKind` — a row of a money document whose meaning the marketplace did not document, counted
 * nowhere; `waiting` — the marketplace has not named the payout; `final` — a money document gave the amounts; `preliminary` — only
 * the quick list did. One place, so the table, the badge and the details word the same stage.
 */
export function saleStage(
    sale: Pick<TSale, 'rowKind' | 'waiting' | 'final'>
): 'rowKind' | 'waiting' | 'final' | 'preliminary' {
    if (sale.rowKind !== undefined && sale.rowKind !== '') return 'rowKind';
    if (sale.waiting) return 'waiting';
    return sale.final ? 'final' : 'preliminary';
}

/** The line `ProductCell` draws for a sale: its product with the units sold. */
export function saleProductLine(sale: TSale): TOrderLine {
    return {
        productId: sale.productId,
        article: sale.article === '' ? undefined : sale.article,
        name: sale.name === '' ? undefined : sale.name,
        size: sale.size === '' ? undefined : sale.size,
        barcodes: sale.barcode === '' ? [] : [sale.barcode],
        quantity: sale.units
    };
}

/**
 * A calendar day `YYYY-MM-DD` as the day and the month in full — «20 ноября» — and with its year — «20 ноября 2025 г.» — when it
 * is not of the year `now` stands in, so a day of last year is never taken for one of this.
 */
export function dayMonthText(day: string, lang: TLocale, now: Date = new Date()): string {
    const sameYear = Number(day.slice(0, 4)) === zoneCalendarDay(now).year;
    return formatDate(`${day}T00:00:00.000Z`, lang, {
        day: 'numeric',
        month: 'long',
        ...(sameYear ? {} : { year: 'numeric' as const }),
        timeZone: 'UTC'
    });
}

/** «300 ₽», «300 ₽ и 320 ₽», «300 ₽, 310 ₽ и 320 ₽»: the names joined as a sentence joins them. */
export function listText(items: readonly string[], lang: TLocale): string {
    return items.length < 2
        ? items.join('')
        : `${items.slice(0, -1).join(', ')} ${t('profit.notCounted.and', lang)} ${items[items.length - 1]}`;
}
