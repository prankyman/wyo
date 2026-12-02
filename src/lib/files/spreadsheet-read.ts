import { readSheet } from 'read-excel-file/browser';
import { CsvParseError, decodeCsv, parseCsv } from './csv-parse';
import { IMPORT_MAX_BYTES, IMPORT_MAX_ROWS, IMPORT_MAX_UNPACKED_BYTES } from './import-limits';
import type { IParsedRow, TRawCell } from './types';
import { checkXlsxUnpackedSize } from './xlsx-unpacked-size';
export type { IParsedRow, TRawCell } from './types';

/**
 * A table file chosen by the owner, read in the browser: CSV (`csv-parse.ts`) or an Excel workbook (`read-excel-file/browser`).
 * Every screen that loads a file goes through here, so the same file is refused for the same reason on every screen.
 *
 * The order of the checks is the order of their cost: an empty file, a file over the size limit, a workbook that would unpack past
 * the memory limit (`xlsx-unpacked-size.ts`, measured BEFORE the workbook reader sees the file), a file that cannot be read, and
 * a file over the row limit. Whether the columns are the right ones is the screen's own business: it gets the header and every
 * non-empty row, each with the line it stands on.
 */

/** The first bytes of every .xlsx: an .xlsx is a zip archive. */
const ZIP_SIGNATURE = [0x50, 0x4b, 0x03, 0x04];

/** The refusals of the reader, as message keys the screen words. */
export const SHEET_READ_REFUSAL = {
    fileRequired: 'files.read.fileRequired',
    fileTooLarge: 'files.read.fileTooLarge',
    badFormat: 'files.read.badFormat',
    tooManyRows: 'files.read.tooManyRows'
} as const;

/** A file read: its format, its header and its non-empty data rows; or the message key of why it was refused. */
export type TSheetRead =
    { ok: true; format: 'csv' | 'xlsx'; header: string[]; rows: IParsedRow[] } | { ok: false; messageKey: string };

function isZip(bytes: Uint8Array): boolean {
    return ZIP_SIGNATURE.every((byte, index) => bytes[index] === byte);
}

function readCsv(bytes: Uint8Array): TSheetRead {
    try {
        // `decodeCsv` refuses a Windows-1251 file by name, and `parseCsv` detects `;` vs `,`.
        const parsed = parseCsv(decodeCsv(bytes));
        // Every cell is trimmed, as the Excel reader's are: a number pasted with a trailing space must still be the number, and
        // a cell of spaces only is empty.
        const rows = parsed.records.map((record) => ({
            line: record.line,
            cells: record.cells.map((cell) => cell.trim())
        }));
        return { ok: true, format: 'csv', header: parsed.header, rows };
    } catch (error) {
        if (error instanceof CsvParseError) return { ok: false, messageKey: error.messageKey };
        throw error;
    }
}

function toRawCell(value: unknown): TRawCell {
    if (value === null || value === undefined) return null;
    if (value instanceof Date) return value;
    return String(value).trim();
}

function isBlankRow(cells: readonly TRawCell[]): boolean {
    return cells.every((cell) => cell === null || cell === '');
}

function textOf(cell: TRawCell): string {
    if (cell === null) return '';
    return cell instanceof Date ? cell.toISOString() : cell;
}

async function readXlsx(buffer: ArrayBuffer): Promise<TSheetRead> {
    let data: unknown[][];
    try {
        // Numbers come back as the text Excel stored, never as a JavaScript float: a price of 0.3 must stay "0.3", and a long
        // barcode must not lose its last digits.
        data = await readSheet<string>(buffer, { parseNumber: (value) => value });
    } catch {
        // The bytes are the person's; any failure to read them is a property of the file — a zip that is not a workbook, a
        // damaged archive — not a fault of the wyo interface.
        return { ok: false, messageKey: SHEET_READ_REFUSAL.badFormat };
    }

    const rows = data
        .map((cells, index) => ({ line: index + 1, cells: cells.map(toRawCell) }))
        .filter((row) => !isBlankRow(row.cells));
    if (rows.length === 0) return { ok: false, messageKey: 'files.csv.emptyFile' };

    const [header, ...records] = rows;
    return { ok: true, format: 'xlsx', header: header.cells.map(textOf), rows: records };
}

/** Reads a chosen table file (CSV or .xlsx), or says by a message key why it was refused. */
export async function readSpreadsheetFile(file: Blob): Promise<TSheetRead> {
    // A browser hands over a file box left empty as a nameless file of zero bytes.
    if (file.size === 0) return { ok: false, messageKey: SHEET_READ_REFUSAL.fileRequired };
    if (file.size > IMPORT_MAX_BYTES) return { ok: false, messageKey: SHEET_READ_REFUSAL.fileTooLarge };

    const buffer = await file.arrayBuffer();
    const bytes = new Uint8Array(buffer);
    const zip = isZip(bytes);
    if (zip) {
        const unpacked = await checkXlsxUnpackedSize(bytes, IMPORT_MAX_UNPACKED_BYTES);
        if (unpacked === 'tooLarge') return { ok: false, messageKey: SHEET_READ_REFUSAL.fileTooLarge };
        if (unpacked === 'unreadable') return { ok: false, messageKey: SHEET_READ_REFUSAL.badFormat };
    }
    const read = zip ? await readXlsx(buffer) : readCsv(bytes);
    if (read.ok && read.rows.length > IMPORT_MAX_ROWS) return { ok: false, messageKey: SHEET_READ_REFUSAL.tooManyRows };
    return read;
}
