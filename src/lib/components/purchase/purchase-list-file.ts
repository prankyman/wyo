import type { IProductValuesTable } from '$lib/components/files/product-values-file';
import type { ISheetDate, ISheetNumber, TSheetCell } from '$lib/files/spreadsheet';
import { decimalText } from '$lib/i18n/format-number';
import { t } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import { formatMoneyPlain } from '$lib/money/format';
import { kopecksToText } from '$lib/money/kopecks';
import { addDays, LASTS_LIMIT, speedOf } from './purchase-words';
import type { components } from '$lib/api/wyo-api';
import type { TPurchaseRow } from './types';

/**
 * The purchase list as a file the owner can send to a supplier: the products with something to buy (`buy` over 0), grouped by
 * supplier — suppliers in alphabetical order, the products with no supplier last, each supplier's products by article — one line
 * each, with the units to buy, the cost price, the sum, the day to order by, the speed of sales and the days the stock lasts.
 * The file is written in the browser from the rows the page holds; wyo sends it to nobody.
 */

const COLUMNS = ['supplier', 'article', 'name', 'barcode', 'buy', 'price', 'sum', 'orderBy', 'speed', 'lasts'] as const;
/** The columns that hold codes (the article and the barcode), written exactly as they are, even where a CSV guards a leading «-». */
export const PURCHASE_LIST_EXACT_COLUMNS = [1, 3] as const;

/** The name of the downloaded file, without its extension. */
export function purchaseListFileName(today: string): string {
    return `wyo-purchase-list-${today}`;
}

/** The rows that go into the list: those with something to buy, grouped by supplier; the rows given are not changed. */
export function purchaseListRows(rows: readonly TPurchaseRow[], lang: TLocale): TPurchaseRow[] {
    const compare = (a: string, b: string) => a.localeCompare(b, lang, { numeric: true });
    return rows
        .filter((row) => row.buy > 0)
        .sort((a, b) => {
            if ((a.supplier === '') !== (b.supplier === '')) return a.supplier === '' ? 1 : -1;
            return compare(a.supplier, b.supplier) || compare(a.article, b.article);
        });
}

/** A day as the supplier reads it, `DD.MM.YYYY`. */
function dottedDay(day: string): string {
    return `${day.slice(8, 10)}.${day.slice(5, 7)}.${day.slice(0, 4)}`;
}

function dayCell(day: string): ISheetDate {
    return { wallClock: new Date(`${day}T00:00:00.000Z`), excelFormat: 'dd.mm.yyyy', text: dottedDay(day) };
}

function moneyCell(kopecks: number, lang: TLocale): ISheetNumber {
    const decimal = kopecksToText(kopecks);
    return { decimal, excelFormat: '#,##0.00', text: formatMoneyPlain(decimal, lang) };
}

function unitsCell(units: number): ISheetNumber {
    return { decimal: String(units), excelFormat: '0', text: String(units) };
}

/** The table of the file to download: the header and one line for each product to buy. */
export function purchaseListTable(rows: readonly TPurchaseRow[], lang: TLocale, today: string): IProductValuesTable {
    return {
        header: COLUMNS.map((column) => t(`purchase.list.column.${column}`, lang)),
        rows: purchaseListRows(rows, lang).map((row): TSheetCell[] => {
            const speed = speedOf(row.sales);
            return [
                row.supplier === '' ? t('purchase.list.noSupplier', lang) : row.supplier,
                row.article,
                row.name,
                row.barcodes.join('; '),
                unitsCell(row.buy),
                row.price === undefined ? null : moneyCell(row.price, lang),
                row.sum === undefined ? null : moneyCell(row.sum, lang),
                row.orderBy === undefined ? null : dayCell(row.orderBy < today ? today : row.orderBy),
                speed === null
                    ? null
                    : { decimal: speed.toFixed(1), excelFormat: '0.0', text: decimalText(speed.toFixed(1), lang) },
                row.lasts === undefined
                    ? null
                    : row.lasts > LASTS_LIMIT
                      ? t('purchase.list.lasts.over', lang, { limit: LASTS_LIMIT })
                      : row.lasts
            ];
        })
    };
}

/** The entries «Отметить всё как заказанное» sends: for each product to buy, the units of «Купить» expected on today plus its delivery. */
export function purchaseOrderEntries(
    rows: readonly TPurchaseRow[],
    today: string,
    lang: TLocale
): components['schemas']['SupplierOrdersEntry'][] {
    return purchaseListRows(rows, lang).map((row) => ({
        productId: row.id,
        units: row.buy,
        expectedOn: addDays(today, row.leadDays)
    }));
}
