import writeXlsxFile from 'write-excel-file/browser';
import type { Row } from 'write-excel-file/browser';
import { toCsv } from './csv';
import type { IDownloadFile, ISheetDate, ISheetNumber, ISheetTable, ISpreadsheetOptions, TExportFormat } from './types';
export type { IDownloadFile, ISheetDate, ISheetNumber, ISheetTable, ISpreadsheetOptions, TExportFormat } from './types';

/**
 * One table, written in the browser as the file the owner asked for: CSV or an Excel workbook. Every file the wyo interface hands
 * out goes through here, so a header row, a column width and a download look the same in each of them.
 *
 * Cells are text, numbers, amounts or dates. A date arrives as an `ISheetDate` the caller built in the installation's time zone: a
 * workbook gets a real date cell carrying that wall-clock time (an Excel date has no zone, so it reads the same on every
 * computer), a CSV gets the text in the reader's language.
 */

export const CSV_CONTENT_TYPE = 'text/csv; charset=utf-8';
export const XLSX_CONTENT_TYPE = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';

export type TSheetCell = string | number | ISheetDate | ISheetNumber | null;

function isSheetDate(cell: TSheetCell): cell is ISheetDate {
    return typeof cell === 'object' && cell !== null && 'wallClock' in cell;
}

function isSheetNumber(cell: TSheetCell): cell is ISheetNumber {
    return typeof cell === 'object' && cell !== null && 'decimal' in cell;
}

/** What a CSV holds for the cell: a date or an amount becomes its text, anything else stays as it is. */
function csvValue(cell: TSheetCell): string | number | null {
    return isSheetDate(cell) || isSheetNumber(cell) ? cell.text : cell;
}

/**
 * The first characters that make Excel and LibreOffice read a CSV cell as a formula (OWASP, "CSV
 * Injection": https://owasp.org/www-community/attacks/CSV_Injection). A product name or a marketplace's
 * number is text the marketplace's seller sets, and `=HYPERLINK(...)` or a DDE call in it would run on
 * the computer that opens the file.
 */
const FORMULA_STARTS = ['=', '+', '-', '@', '\t', '\r'];

/** A leading apostrophe makes the spreadsheet show the rest as text; the apostrophe is not shown. */
function asCsvText(value: string | number | null): string | number | null {
    return typeof value === 'string' && FORMULA_STARTS.some((start) => value.startsWith(start)) ? `'${value}` : value;
}

function csvRows(
    rows: readonly (readonly TSheetCell[])[],
    exactColumns: readonly number[]
): (string | number | null)[][] {
    return rows.map((row) =>
        row.map((cell, index) => (exactColumns.includes(index) ? csvValue(cell) : asCsvText(csvValue(cell))))
    );
}

/** Column widths in characters: wide enough for the longest value, never absurdly wide. */
const MIN_WIDTH = 10;
const MAX_WIDTH = 60;

function columnWidths(header: readonly string[], rows: readonly (readonly TSheetCell[])[]): { width: number }[] {
    return header.map((label, index) => {
        const longest = rows.reduce(
            (max, row) => Math.max(max, String(csvValue(row[index] ?? null) ?? '').length),
            label.length
        );
        return { width: Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, longest + 2)) };
    });
}

/**
 * One cell as the workbook writes it: a date as a real date cell, an amount as a real number cell —
 * the ONE place decimal text becomes a spreadsheet number, after it was rounded.
 */
function workbookCell(cell: TSheetCell) {
    if (isSheetDate(cell)) return { value: cell.wallClock, type: Date, format: cell.excelFormat };
    if (isSheetNumber(cell)) return { value: Number(cell.decimal), type: Number, format: cell.excelFormat };
    return cell;
}

/** One sheet's rows: the preamble lines, the header in bold, dates and amounts as real cells. */
function sheetData(
    header: readonly string[],
    rows: readonly (readonly TSheetCell[])[],
    preamble: readonly (readonly TSheetCell[])[] = []
): Row[] {
    return [
        ...preamble.map((row) => row.map(workbookCell)),
        header.map((value) => ({ value, fontWeight: 'bold' as const })),
        ...rows.map((row) => row.map(workbookCell))
    ];
}

async function toXlsx(header: readonly string[], rows: readonly (readonly TSheetCell[])[]): Promise<Uint8Array> {
    const blob = await writeXlsxFile(sheetData(header, rows), { columns: columnWidths(header, rows) }).toBlob();
    return new Uint8Array(await blob.arrayBuffer());
}

/**
 * Builds the file. `baseName` is the file name without its extension.
 *
 * CSV is written by `toCsv` (`./csv.ts`): UTF-8 with a BOM so Excel reads Cyrillic,
 * columns split by `options.delimiter` (`,` unless the caller passes the reader's `;`), and every
 * character kept exactly — which is what lets a code keep a separator character —
 * except that a text cell starting like a formula gets a leading apostrophe, outside the
 * `exactColumns`.
 *
 * A workbook needs no such guard: write-excel-file writes every string as a shared-string cell
 * (`t="s"`), and a spreadsheet evaluates only a cell's formula element (`<f>`), which the writer
 * produces solely for cells typed `'Formula'` — none here. An apostrophe there would be shown
 * as part of the text.
 */
export async function buildSpreadsheet(
    format: TExportFormat,
    header: readonly string[],
    rows: readonly (readonly TSheetCell[])[],
    baseName: string,
    options: ISpreadsheetOptions = {}
): Promise<IDownloadFile> {
    if (format === 'csv') {
        const body = toCsv(header, csvRows(rows, options.exactColumns ?? []), options.delimiter);
        return { body, contentType: CSV_CONTENT_TYPE, filename: `${baseName}.csv` };
    }
    return { body: await toXlsx(header, rows), contentType: XLSX_CONTENT_TYPE, filename: `${baseName}.xlsx` };
}

/**
 * An Excel workbook of several named sheets, each laid out like the one-sheet workbook of `buildSpreadsheet`. A workbook has no
 * CSV-style formula guard to apply, so `exactColumns` does not matter here.
 */
export async function buildWorkbook(sheets: readonly ISheetTable[], baseName: string): Promise<IDownloadFile> {
    const blob = await writeXlsxFile(
        sheets.map((sheet) => ({
            data: sheetData(sheet.header, sheet.rows, sheet.preamble),
            sheet: sheet.name,
            columns: columnWidths(sheet.header, sheet.rows)
        }))
    ).toBlob();
    return {
        body: new Uint8Array(await blob.arrayBuffer()),
        contentType: XLSX_CONTENT_TYPE,
        filename: `${baseName}.xlsx`
    };
}

/**
 * Hands a built file to the browser's «save as»: the file becomes a temporary address, a link to it is clicked, and a moment later
 * the address is given back (at once, Firefox has not started the save yet — the writer library waits the same 100 ms). The file
 * never leaves the computer — the wyo server is not asked for it.
 */
export function saveFile(file: IDownloadFile): void {
    const body = typeof file.body === 'string' ? file.body : new Uint8Array(file.body);
    const url = URL.createObjectURL(new Blob([body], { type: file.contentType }));
    const link = document.createElement('a');
    link.style.display = 'none';
    link.href = url;
    link.download = file.filename;
    document.body.appendChild(link);
    link.click();
    setTimeout(() => {
        URL.revokeObjectURL(url);
        link.remove();
    }, 100);
}
