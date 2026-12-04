import type { TOrderLine } from '$lib/components/orders/types';
import { hasMessage, t } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import type { TStockColumn, TStockPlace, TStockProduct } from './types';

/**
 * The words of the page «Остатки» that depend on the data: which of the five kinds of number a place gives and how each is
 * named, a place's name, and a marketplace product as the product cell of the order list reads it. One home, so that the table
 * of a place, a product's details and the view «По товарам» word the same number the same way.
 */

/** The five kinds of number, in the order a table draws them; a place gives some of them (`StockPlace.columns`). */
export const STOCK_COLUMNS: readonly TStockColumn[] = ['available', 'reserved', 'total', 'toBuyers', 'fromBuyers'];

/**
 * The units on their way to a warehouse of the marketplace's own (Plan 14): «Едет на этот склад» — on their way and not accepted yet,
 * from the deliveries or the marketplace's own counter — and «В заявках на поставку» — not sent yet, where the marketplace gives them.
 * They are not columns of a place's table: a product's numbers in a place list them after the stock.
 */
export const ON_THE_WAY = ['onTheWay', 'planned'] as const;

/**
 * The key of the «?» of a column: the marketplace's own text first — `marketplace.<code>.stock.column.<column>.help`, where the
 * marketplace's words are quoted — and the shared one, `stock.column.<column>.help`, when it has none. A marketplace is named
 * only in its own texts, so a new marketplace adds its texts and no screen changes.
 */
export function stockColumnHelpKey(column: TStockColumn, marketplace?: string): string {
    const own = marketplace === undefined ? null : `marketplace.${marketplace}.stock.column.${column}.help`;
    return own !== null && hasMessage(own) ? own : `stock.column.${column}.help`;
}

/**
 * The key of the text said of a place whose stock the marketplace refused at its last reading (`StockPlace.notGiven`): the
 * marketplace's own words — `marketplace.<code>.stock.notGiven`, its «?» `….help` — or the shared ones, `stock.card.notGiven`.
 */
export function stockNotGivenKey(marketplace?: string): string {
    const own = marketplace === undefined ? null : `marketplace.${marketplace}.stock.notGiven`;
    return own !== null && hasMessage(own) ? own : 'stock.card.notGiven';
}

/** The key of the «?» of a group of warehouses that share one stock: the marketplace's own text, or the shared one. */
export function stockGroupHelpKey(marketplace?: string): string {
    const own = marketplace === undefined ? null : `marketplace.${marketplace}.stock.group.help`;
    return own !== null && hasMessage(own) ? own : 'stock.card.group.help';
}

/** The place's name: the warehouse's name, or «Склад <номер>» when the marketplace gave none. */
export function stockPlaceName(place: TStockPlace, lang: TLocale): string {
    return place.warehouseName !== ''
        ? place.warehouseName
        : t('stock.place.unnamed', lang, { number: place.warehouse });
}

/**
 * A marketplace product as the product cell of the order list (`ProductCell`) reads a line: one unit of it, with only what the
 * marketplace named. `withArticle: false` leaves the article out, for a table that shows it in a column of its own.
 */
export function stockProductLine(product: TStockProduct, { withArticle = true } = {}): TOrderLine {
    return {
        productId: product.number,
        article: withArticle && product.article !== '' ? product.article : undefined,
        name: product.name !== '' ? product.name : undefined,
        size: product.size !== '' ? product.size : undefined,
        barcodes: product.barcodes,
        quantity: 1
    };
}

/**
 * A number the marketplace named in a word of its own (`StockNumbers.other`): the name it is drawn under and its «?». When the
 * marketplace's own texts have the word — `marketplace.<code>.stock.kind.<WORD>`, its Russian name, and `….help`, its explanation
 * from the marketplace's own description — the name is written with the word beside it, «Брак (DEFECT)», so the reader can find
 * it in the marketplace's cabinet; a word the marketplace has no text for is drawn as it came, with the shared explanation.
 */
export function stockOtherWord(
    word: string,
    marketplace: string | undefined,
    lang: TLocale
): { label: string; help: string } {
    const own = marketplace === undefined ? null : `marketplace.${marketplace}.stock.kind.${word}`;
    if (own === null || !hasMessage(own, lang)) return { label: word, help: t('stock.other.help', lang) };
    const help = hasMessage(`${own}.help`, lang) ? t(`${own}.help`, lang) : t('stock.other.help', lang);
    return { label: `${t(own, lang)} (${word})`, help };
}
