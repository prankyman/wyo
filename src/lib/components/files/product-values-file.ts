import type { TApiResult } from '$lib/api/api';
import type { components } from '$lib/api/wyo-api';
import type { TSheetCell } from '$lib/files/spreadsheet';
import type { IParsedRow, TRawCell } from '$lib/files/spreadsheet-read';
import { decimalText } from '$lib/i18n/format-number';
import type { TLocale } from '$lib/i18n/types';

/**
 * What every file of per-product values shares (`ProductValuesFile`): the table the owner downloads, fills in their own
 * spreadsheet program and loads back, the reading of its columns by their names, and the answer the wyo server gives — how many
 * lines were saved, how many changed something, and each refused line with its reason. The two files that exist — the cost
 * prices and the purchase values — differ only in what a `IProductValuesFileConfig` says: their columns, their texts, the table
 * written for download, the rows read from a file and the call that saves them.
 */

/** The wyo server's answer to a loaded file: the cost-price file's and the purchase file's are one shape. */
export type TProductValuesAnswer = components['schemas']['CostPriceImportAnswer'];
/** One line the wyo server refused: its line, the code of the reason (a message key) and the product it names. */
export type TProductValuesRefused = components['schemas']['CostPriceRefusedRow'];

/** The table to download: its header and its lines. */
export interface IProductValuesTable {
    header: string[];
    rows: TSheetCell[][];
}

/** The table, or the message key of why it could not be fetched. */
export type TProductValuesTableResult = { ok: true; table: IProductValuesTable } | { ok: false; messageKey: string };

/** A file read as the rows to send, or the message key of why its columns or its lines are no use. */
export type TProductValuesRead<TRow> = { ok: true; rows: TRow[] } | { ok: false; messageKey: string };

/** What makes one file of per-product values different from another. */
export interface IProductValuesFileConfig<TRow> {
    /**
     * The prefix of every `data-test` of the section: the section is `<testId>`, its heading `<testId>-heading`, its steps
     * `<testId>-steps`, the downloads `<testId>-download-<format>`, the picker `<testId>-picker`, «Загрузить» `<testId>-load`,
     * the answer `<testId>-answer`, `<testId>-saved`, `<testId>-refused` and `<testId>-refused-line`.
     */
    testId: string;
    /** The section's name and its «?». */
    titleKey: string;
    helpKey: string;
    /** The three steps: download, fill, load. */
    stepKeys: readonly [string, string, string];
    /** The words of the two download buttons. */
    downloadKeys: { xlsx: string; csv: string };
    /** «Сохранено строк: {saved}; … {changed}»: what a loaded file did. */
    savedKey: string;
    /** The name of the downloaded file, without its extension. */
    fileName: (today: string) => string;
    /** The table to download, fetched and written; `today` is the day the file is named by and the values that count today. */
    table: (lang: TLocale, today: string) => Promise<TProductValuesTableResult>;
    /** Turns a loaded file's header and lines into the rows of the saving call, or says why they are no use. */
    read: (header: readonly string[], lines: readonly IParsedRow[], lang: TLocale) => TProductValuesRead<TRow>;
    /** Sends the rows to the wyo server. */
    save: (rows: TRow[]) => Promise<TApiResult<TProductValuesAnswer>>;
}

/** The CSV column separator of a language: «;» where the decimal mark is a comma, so a number with kopecks stays in one cell. */
export function productValuesCsvDelimiter(lang: TLocale): ',' | ';' {
    return decimalText('0.5', lang).includes(',') ? ';' : ',';
}

/** A name of a column as the reader compares it: however the capitals and the spaces were typed. */
export function normalisedColumnName(text: string): string {
    return text.toLowerCase().replace(/\s+/g, ' ').trim();
}

/** Where a column stands in a file's header, found by its name; -1 when the file has none. */
export function columnIndex(header: readonly string[], label: string): number {
    return header.map(normalisedColumnName).indexOf(normalisedColumnName(label));
}

/** The text of a cell: empty for no cell; a day the workbook stored as a date at midnight with no zone is the day the cell shows. */
export function cellText(cell: TRawCell | undefined): string {
    if (cell === null || cell === undefined) return '';
    return cell instanceof Date ? cell.toISOString().slice(0, 10) : cell;
}

/** The barcodes written in one cell, told apart by spaces, semicolons or commas. */
export function barcodesOfCell(cell: TRawCell | undefined): string[] {
    return cellText(cell)
        .split(/[\s;,]+/)
        .filter((code) => code !== '');
}
