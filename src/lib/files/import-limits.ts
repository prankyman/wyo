/**
 * What one spreadsheet or CSV file the wyo interface reads may carry. Every screen that reads a file refuses the same file for the
 * same reason.
 */

/** The largest file a screen accepts, in bytes: 5 MB. */
export const IMPORT_MAX_BYTES = 5 * 1024 * 1024;

/**
 * The most an Excel workbook's XML parts may unpack to, all together: 25 MB. An .xlsx is a zip archive, so the 5 MB above are PACKED
 * bytes, and repetitive XML packs about a thousand times over. 25 MB leaves room for a workbook's styles and themes while keeping a
 * planted "zip bomb" from filling the browser's memory (`./xlsx-unpacked-size.ts`).
 */
export const IMPORT_MAX_UNPACKED_BYTES = 25 * 1024 * 1024;

/** The most data rows one file may carry: 10 000. A file above the limit is refused before anything is read, with a message saying to split it. */
export const IMPORT_MAX_ROWS = 10_000;
