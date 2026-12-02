import type { TOrderLine } from '$lib/components/orders/types';
import { stockProductLine } from '$lib/components/stock/stock-numbers';
import { hasMessage, t } from '$lib/i18n/i18n';
import { formatMoneyMajor, formatWholeMoney } from '$lib/money/format';
import { kopecksToText } from '$lib/money/kopecks';
import type { TLocale } from '$lib/i18n/types';
import type { TCostPriceProduct, TProfitProduct, TSale } from './types';

/**
 * The words of the page «Прибыль» that depend on the data: how a charge a marketplace named is worded, a sum in roubles inside a
 * sentence, and a product or a sale read as the product line of the order list (`ProductCell`). One home, so the tables, the
 * details and the cards word the same thing the same way.
 */

/**
 * A charge the marketplace names, worded: its name and its «?». The marketplace's own text — `marketplace.<code>.charge.<kind>`,
 * «Название: что это такое» — is looked for in the texts of each marketplace in `codes` (the business's card holds the charges of
 * several), and the part before the first colon is the name. A kind no text knows is shown as the marketplace wrote it, with the
 * general explanation. A marketplace is named only in its own texts, so a new marketplace adds its texts and no screen changes.
 */
export function chargeWords(kind: string, codes: readonly string[], lang: TLocale): { label: string; help: string } {
    for (const code of codes) {
        const key = `marketplace.${code}.charge.${kind}`;
        if (!hasMessage(key, lang)) continue;
        const text = t(key, lang);
        const colon = text.indexOf(': ');
        return { label: colon > 0 ? text.slice(0, colon) : text, help: text };
    }
    return { label: kind, help: t('profit.charge.help', lang) };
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
