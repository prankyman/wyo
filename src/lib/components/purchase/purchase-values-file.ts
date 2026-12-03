import { api } from '$lib/api/api';
import { refusalKey } from '$lib/api/refusal-key';
import type { components } from '$lib/api/wyo-api';
import {
    barcodesOfCell,
    cellText,
    columnIndex,
    type IProductValuesFileConfig,
    type IProductValuesTable,
    type TProductValuesAnswer,
    type TProductValuesRead
} from '$lib/components/files/product-values-file';
import type { TSheetCell } from '$lib/files/spreadsheet';
import type { IParsedRow } from '$lib/files/spreadsheet-read';
import { t } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import type { TPurchaseList, TPurchaseRow } from './types';

/**
 * The file of purchase values, as `ProductValuesFile` is given it (`PURCHASE_VALUES_FILE`): one file for the five purchase
 * settings of a product, «На моём складе» and «Не закупаю». The table the owner downloads lists every product — its barcodes and
 * article, which find it again when the file is loaded, and the seven columns of values. An empty cell leaves the value as it is;
 * «-» clears it back to its default (the wyo server reads both). The table holds only what the owner typed: the supplier, the
 * units «На моём складе» and «Не закупаю» when the owner said it. The four numbers of days and packs are left empty, because the
 * row only knows the value that counts (the product's own, or the default of «Настройки»), and writing a default back into the
 * file would turn it into the product's own value, which would then stop following the default.
 */

type TPurchaseFileRow = components['schemas']['PurchaseFileRow'];

const KEY_COLUMNS = ['barcode', 'article'] as const;
const VALUE_COLUMNS = ['leadDays', 'coverDays', 'safetyDays', 'pack', 'supplier', 'myStock', 'notBought'] as const;
type TKeyColumn = (typeof KEY_COLUMNS)[number];
type TValueColumn = (typeof VALUE_COLUMNS)[number];
type TColumn = TKeyColumn | TValueColumn;

/** The name of a column in the file's header. */
const columnLabel = (column: TColumn, lang: TLocale) => t(`purchase.file.column.${column}`, lang);

/** The table of the file to download: the header and one line for each product that has a barcode or an article to be found by. */
export function purchaseValuesTable(rows: readonly TPurchaseRow[], lang: TLocale): IProductValuesTable {
    return {
        header: [...KEY_COLUMNS, ...VALUE_COLUMNS].map((column) => columnLabel(column, lang)),
        rows: rows
            .filter((row) => row.article !== '' || row.barcodes.length > 0)
            .map((row): TSheetCell[] => [
                row.barcodes.join('; '),
                row.article,
                null,
                null,
                null,
                null,
                row.supplier === '' ? null : row.supplier,
                row.mine ?? null,
                row.notBoughtBy === 'owner' ? t('purchase.file.yes', lang) : null
            ])
    };
}

/** The name of the downloaded file, without its extension. */
export function purchaseValuesFileName(today: string): string {
    return `wyo-purchase-values-${today}`;
}

/** Turns a file's header and lines (`readSpreadsheetFile`) into the rows of the import call. */
export function readPurchaseValuesFile(
    header: readonly string[],
    lines: readonly IParsedRow[],
    lang: TLocale
): TProductValuesRead<TPurchaseFileRow> {
    const at = (column: TColumn) => columnIndex(header, columnLabel(column, lang));
    const [barcode, article] = [at('barcode'), at('article')];
    if (barcode < 0 && article < 0) return { ok: false, messageKey: 'purchase.file.error.noProductColumn' };
    if (VALUE_COLUMNS.every((column) => at(column) < 0)) {
        return { ok: false, messageKey: 'purchase.file.error.noValueColumn' };
    }

    const text = (line: IParsedRow, column: TValueColumn) => cellText(line.cells[at(column)]);
    const rows = lines
        .map((line): TPurchaseFileRow => ({
            line: line.line,
            barcodes: barcodesOfCell(line.cells[barcode]),
            article: cellText(line.cells[article]),
            leadDays: text(line, 'leadDays'),
            coverDays: text(line, 'coverDays'),
            safetyDays: text(line, 'safetyDays'),
            pack: text(line, 'pack'),
            supplier: text(line, 'supplier'),
            myStock: text(line, 'myStock'),
            notBought: text(line, 'notBought')
        }))
        .filter((row) => VALUE_COLUMNS.some((column) => row[column] !== ''));
    return rows.length === 0 ? { ok: false, messageKey: 'purchase.file.error.nothingFilled' } : { ok: true, rows };
}

/** What `ProductValuesFile` needs to be the section «Значения закупки из файла»: its texts, its table, its reading and its saving call. */
export const PURCHASE_VALUES_FILE: IProductValuesFileConfig<TPurchaseFileRow> = {
    testId: 'purchase-file',
    titleKey: 'purchase.file.title',
    helpKey: 'purchase.file.help',
    stepKeys: ['purchase.file.step.download', 'purchase.file.step.fill', 'purchase.file.step.load'],
    downloadKeys: { xlsx: 'purchase.file.download.xlsx', csv: 'purchase.file.download.csv' },
    savedKey: 'purchase.file.saved',
    fileName: purchaseValuesFileName,
    table: async (lang) => {
        // Without a page the wyo server gives every row; «Не закупаю» is a list of its own, so it is asked for too.
        const [counted, notBought] = await Promise.all([
            api.get<TPurchaseList>('/api/v1/purchase'),
            api.get<TPurchaseList>('/api/v1/purchase?state=notBought')
        ]);
        if (!counted.ok) return { ok: false, messageKey: refusalKey(counted.refusal.code) };
        if (!notBought.ok) return { ok: false, messageKey: refusalKey(notBought.refusal.code) };
        return { ok: true, table: purchaseValuesTable([...counted.data.products, ...notBought.data.products], lang) };
    },
    read: readPurchaseValuesFile,
    save: (rows) => api.post<TProductValuesAnswer>('/api/v1/purchase/file', { rows })
};
