import type { TCsvDelimiter } from './csv-parse';

/** One record of a CSV file. */
export interface ICsvRecord {
    /** 1-based line where this record begins, counting physical lines. */
    line: number;
    cells: string[];
}

/** A CSV file read: its delimiter, its header and its data records. */
export interface ICsvParseResult {
    delimiter: TCsvDelimiter;
    header: string[];
    /** Data records, header excluded. */
    records: ICsvRecord[];
}

/** The file formats the wyo interface writes. */
export type TExportFormat = 'csv' | 'xlsx';

/** A file format an interface offers for download (`FileFormatButtons`). */
export type TFileFormat = 'csv' | 'xlsx' | 'pdf' | 'xml' | 'zip';

/** A file the wyo interface has written and offers for saving. */
export interface IDownloadFile {
    body: string | Uint8Array;
    contentType: string;
    filename: string;
}

/** How `buildSpreadsheet`'s caller wants particular columns written. */
export interface ISpreadsheetOptions {
    /**
     * Zero-based positions of the columns written exactly as given, even in CSV: codes that may legitimately start with `+` or
     * `-` and that machines read byte for byte.
     */
    exactColumns?: readonly number[];
    /**
     * The CSV column separator: `,` by default, `;` for a reader whose language writes a decimal comma. A workbook has no
     * separator.
     */
    delimiter?: ',' | ';';
}

/** One named sheet of a workbook (`buildWorkbook`): its header, its rows, its byte-exact columns. */
export interface ISheetTable {
    name: string;
    /** Lines written above the header — a report's title and period. */
    preamble?: (string | number | ISheetDate | ISheetNumber | null)[][];
    header: string[];
    rows: (string | number | ISheetDate | ISheetNumber | null)[][];
    exactColumns: number[];
}

/**
 * An amount of money or a quantity for a spreadsheet cell. It arrives as decimal text, already rounded; a workbook stores it as a
 * REAL number cell shown in `excelFormat` — converted from the text only inside the sheet builder — so the reader can add it up; a
 * CSV gets `text`, already written in the reader's language.
 */
export interface ISheetNumber {
    decimal: string;
    excelFormat: string;
    text: string;
}

/**
 * A date, or a date and time, for a spreadsheet cell. A workbook stores `wallClock` as a REAL date cell — the day and time in its
 * UTC fields, no zone — shown in `excelFormat`, so the reader can sort and filter by it; a CSV has no cell types and gets `text`,
 * already written in the reader's language.
 */
export interface ISheetDate {
    wallClock: Date;
    excelFormat: string;
    text: string;
}

/**
 * What `checkXlsxUnpackedSize` makes of a chosen workbook: small enough to read, too large once unpacked, or not an archive the
 * workbook reader could open at all.
 */
export type TXlsxUnpackedSize = 'ok' | 'tooLarge' | 'unreadable';

/** One cell of a file read back: the text of a cell, a date, or nothing. */
export type TRawCell = string | Date | null;

/** One data row of a file read back, with the 1-based line it stands on. */
export interface IParsedRow {
    line: number;
    cells: TRawCell[];
}
