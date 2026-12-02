import type { ICsvRecord, ICsvParseResult } from './types';
export type { ICsvRecord, ICsvParseResult } from './types';
/**
 * RFC 4180 CSV reader, the mirror of the writer in `csv.ts`.
 *
 * It exists to read back the files that writer produces after a spreadsheet has been at
 * them, which is why it is stricter in one place and looser in two others than a parser
 * written for the writer's own output would need to be:
 *
 * - **UTF-8 is required.** A file saved from Excel as plain "CSV" on a Russian Windows is
 *   Windows-1251, and every Cyrillic name in it would silently arrive as mojibake and be
 *   saved that way. Guessing between single-byte encodings is not
 *   possible, so an invalid byte sequence is refused with a message naming "CSV UTF-8".
 * - **The delimiter is detected**, because Excel writes `;` wherever the system list
 *   separator is a semicolon (Russian, German, French locales) and `,` elsewhere.
 * - **Line endings may be CRLF, LF or CR**, since round-tripping through a text editor or
 *   a Mac spreadsheet rewrites them.
 *
 * Every record carries the 1-based line the record STARTED on, so an error can send the
 * person to the right row of a file that may contain quoted newlines.
 */

const CSV_DELIMITERS = [',', ';', '\t'] as const;
export type TCsvDelimiter = (typeof CSV_DELIMITERS)[number];

export class CsvParseError extends Error {
    public readonly messageKey: string;

    constructor(messageKey: string) {
        super(messageKey);
        this.name = 'CsvParseError';
        this.messageKey = messageKey;
    }
}

const BOM = '\ufeff';

/**
 * Decodes the chosen file’s bytes as UTF-8, refusing anything that is not.
 * The BOM the writer in `csv.ts` writes is stripped; it is not part of the first column's name.
 */
export function decodeCsv(bytes: Uint8Array): string {
    let text: string;
    try {
        text = new TextDecoder('utf-8', { fatal: true }).decode(bytes);
    } catch {
        throw new CsvParseError('files.csv.notUtf8');
    }
    return text.startsWith(BOM) ? text.slice(BOM.length) : text;
}

/**
 * Picks the delimiter from the header line: the candidate that appears most often OUTSIDE
 * quotes. Counting on the header alone is deliberate — it is the one line guaranteed to
 * hold several columns and no free text.
 */
export function detectDelimiter(text: string): TCsvDelimiter {
    let headerEnd = text.length;
    let inQuotes = false;
    for (let i = 0; i < text.length; i++) {
        const char = text[i];
        if (char === '"') {
            inQuotes = text[i + 1] === '"' && inQuotes ? (i++, inQuotes) : !inQuotes;
        } else if (!inQuotes && (char === '\n' || char === '\r')) {
            headerEnd = i;
            break;
        }
    }

    const header = text.slice(0, headerEnd);
    let best: TCsvDelimiter = ',';
    let bestCount = 0;

    for (const candidate of CSV_DELIMITERS) {
        let count = 0;
        let quoted = false;
        for (let i = 0; i < header.length; i++) {
            if (header[i] === '"') quoted = !quoted;
            else if (!quoted && header[i] === candidate) count++;
        }
        if (count > bestCount) {
            best = candidate;
            bestCount = count;
        }
    }

    return best;
}

function splitRecords(text: string, delimiter: string): ICsvRecord[] {
    const records: ICsvRecord[] = [];
    let cells: string[] = [];
    let cell = '';
    let inQuotes = false;
    let line = 1;
    let recordLine = 1;
    let started = false;

    const endCell = () => {
        cells.push(cell);
        cell = '';
    };
    const endRecord = () => {
        endCell();
        records.push({ line: recordLine, cells });
        cells = [];
        started = false;
    };

    for (let i = 0; i < text.length; i++) {
        const char = text[i];

        if (!started && char !== '\n' && char !== '\r') {
            recordLine = line;
            started = true;
        }

        if (inQuotes) {
            if (char === '"') {
                if (text[i + 1] === '"') {
                    cell += '"';
                    i++;
                } else {
                    inQuotes = false;
                }
            } else {
                if (char === '\n') line++;
                cell += char;
            }
            continue;
        }

        if (char === '"') {
            inQuotes = true;
        } else if (char === delimiter) {
            endCell();
        } else if (char === '\r') {
            // CRLF and a lone CR both end the record; the LF of a CRLF is consumed here.
            if (text[i + 1] === '\n') i++;
            line++;
            endRecord();
        } else if (char === '\n') {
            line++;
            endRecord();
        } else {
            cell += char;
        }
    }

    if (inQuotes) throw new CsvParseError('files.csv.unterminatedQuote');
    if (started || cell !== '' || cells.length > 0) endRecord();

    return records;
}

/**
 * Parses a decoded CSV document into a header and its data records.
 *
 * A record whose cell count differs from the header's is NOT repaired: a short row means
 * the file was edited by something that dropped a column, and guessing which one is how an
 * import writes the right value into the wrong field.
 */
export function parseCsv(text: string, delimiter: TCsvDelimiter = detectDelimiter(text)): ICsvParseResult {
    const all = splitRecords(text, delimiter);
    const nonEmpty = all.filter((record) => record.cells.some((value) => value.trim() !== ''));

    if (nonEmpty.length === 0) throw new CsvParseError('files.csv.emptyFile');

    const [headerRecord, ...records] = nonEmpty;

    return {
        delimiter,
        header: headerRecord.cells.map((value) => value.trim()),
        records
    };
}
