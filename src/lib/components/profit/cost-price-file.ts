import type { ISheetNumber, TSheetCell } from '$lib/files/spreadsheet';
import type { IParsedRow, TRawCell } from '$lib/files/spreadsheet-read';
import { decimalText } from '$lib/i18n/format-number';
import { t } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import { marketplaceName } from '$lib/marketplaces/marketplace-name';
import { kopecksToText } from '$lib/money/kopecks';
import { costPriceBoxText } from '$lib/validation/cost-price';
import type { TCostPriceProduct, TCostPriceRow } from './types';

/**
 * The cost-price file. The table the owner downloads lists every product that can keep a price — its article, name, barcodes, the
 * marketplaces that sell it and the price that counts today — with two empty columns, «Себестоимость, ₽» and «Действует с», to fill in; the same table, read back,
 * becomes the rows `POST /api/v1/cost-prices/import` takes. The columns are found by their names, in any order and however the
 * capitals and spaces were typed. A line whose price is empty is left out: the owner fills only the products they know. The price
 * and the day go to the wyo server as written; it reads them, and it is the authority on what a price and a day are.
 */

const COLUMNS = ['article', 'name', 'barcodes', 'marketplaces', 'current', 'price', 'from'] as const;
type TColumn = (typeof COLUMNS)[number];

const columnLabel = (column: TColumn, lang: TLocale) => t(`costPrice.file.column.${column}`, lang);

/** The price that counts on `today`: the latest one whose day has come; none when there is none or the product's parts had different ones. */
function priceOn(product: TCostPriceProduct, today: string): number | undefined {
    if (product.different.length > 0) return undefined;
    return [...product.history].filter((entry) => entry.from <= today).sort((a, b) => b.from.localeCompare(a.from))[0]
        ?.price;
}

/** The price that counts as a number cell of a workbook and as the language's text in a CSV. */
function currentPriceCell(kopecks: number, lang: TLocale): ISheetNumber {
    return { decimal: kopecksToText(kopecks), excelFormat: '#,##0.00', text: costPriceBoxText(kopecks, lang) };
}

/** The table of the file to download: the header and one line for each product that can keep a price. */
export function costPriceTable(
    products: readonly TCostPriceProduct[],
    lang: TLocale,
    today: string
): { header: string[]; rows: TSheetCell[][] } {
    return {
        header: COLUMNS.map((column) => columnLabel(column, lang)),
        rows: products
            .filter((product) => product.canKeep)
            .map((product): TSheetCell[] => {
                const current = priceOn(product, today);
                return [
                    product.article,
                    product.name,
                    product.barcodes.join('; '),
                    product.marketplaces.map((code) => marketplaceName(code, lang)).join('; '),
                    current === undefined ? null : currentPriceCell(current, lang),
                    null,
                    null
                ];
            })
    };
}

/** The name of the downloaded file, without its extension. */
export function costPriceFileName(today: string): string {
    return `wyo-cost-prices-${today}`;
}

/** The CSV column separator of a language: «;» where the decimal mark is a comma, so a price with kopecks stays in one cell. */
export function costPriceCsvDelimiter(lang: TLocale): ',' | ';' {
    return decimalText('0.5', lang).includes(',') ? ';' : ',';
}

const normalised = (text: string) => text.toLowerCase().replace(/\s+/g, ' ').trim();

function textOf(cell: TRawCell | undefined): string {
    if (cell === null || cell === undefined) return '';
    // A workbook stores a day as a date at midnight with no zone: its UTC fields are the day the cell shows.
    return cell instanceof Date ? cell.toISOString().slice(0, 10) : cell;
}

/** A file read as the rows to send, or the message key of why its columns or its lines are no use. */
export type TCostPriceFileRead = { ok: true; rows: TCostPriceRow[] } | { ok: false; messageKey: string };

/** Turns a file's header and lines (`readSpreadsheetFile`) into the rows of the import call. */
export function readCostPriceFile(
    header: readonly string[],
    lines: readonly IParsedRow[],
    lang: TLocale
): TCostPriceFileRead {
    const names = header.map(normalised);
    const at = (column: TColumn) => names.indexOf(normalised(columnLabel(column, lang)));
    const [article, barcodes, price, from] = [at('article'), at('barcodes'), at('price'), at('from')];
    if (price < 0) return { ok: false, messageKey: 'costPrice.file.error.noPriceColumn' };
    if (article < 0 && barcodes < 0) return { ok: false, messageKey: 'costPrice.file.error.noProductColumn' };

    const rows = lines
        .map((line): TCostPriceRow => ({
            line: line.line,
            barcodes: textOf(line.cells[barcodes])
                .split(/[\s;,]+/)
                .filter((code) => code !== ''),
            article: textOf(line.cells[article]),
            price: textOf(line.cells[price]),
            from: textOf(line.cells[from])
        }))
        .filter((row) => row.price !== '');
    return rows.length === 0 ? { ok: false, messageKey: 'costPrice.file.error.nothingFilled' } : { ok: true, rows };
}
