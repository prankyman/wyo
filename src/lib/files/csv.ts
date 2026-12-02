/**
 * RFC 4180 CSV serialisation for the files the wyo interface writes.
 *
 * The files are meant to be read back by the wyo interface after a spreadsheet has been at them, so the format is the strict one
 * every parser agrees on: comma delimiter, CRLF line endings, `"` quoting with doubled inner quotes. A UTF-8 BOM is prepended
 * because the primary consumer opens them in Excel, which otherwise reads Cyrillic as mojibake.
 *
 * A caller passes `;` instead when the reader's language writes a decimal comma: Excel splits a CSV on the system's list separator,
 * which is `;` there. Quoting follows whichever delimiter is in use.
 */
const BOM = '\ufeff';
const DEFAULT_DELIMITER = ',';
const LINE_ENDING = '\r\n';

function serializeValue(value: unknown): string {
    if (value === null || value === undefined) return '';
    if (value instanceof Date) return value.toISOString();
    if (typeof value === 'string') return value;
    // Any object exposing toString (never "[object Object]" here: every written column is a scalar).
    return String(value);
}

/** Quotes a field that holds the delimiter, a quote or a line break — and only such a field. */
function escapeField(value: string, delimiter: string): string {
    if (!value.includes(delimiter) && !/["\r\n]/.test(value)) return value;
    return `"${value.replaceAll('"', '""')}"`;
}

export function toCsv(
    header: readonly string[],
    rows: ReadonlyArray<ReadonlyArray<unknown>>,
    delimiter: ',' | ';' = DEFAULT_DELIMITER
): string {
    const lines = [header.map((column) => escapeField(column, delimiter)).join(delimiter)];
    for (const row of rows) {
        lines.push(row.map((cell) => escapeField(serializeValue(cell), delimiter)).join(delimiter));
    }
    return BOM + lines.join(LINE_ENDING) + LINE_ENDING;
}
