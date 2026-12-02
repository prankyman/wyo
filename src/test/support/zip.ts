import { deflateRawSync } from 'node:zlib';

/**
 * Hand-made zip archives for the tests of the .xlsx size check
 * (`src/lib/files/xlsx-unpacked-size.ts`). Those tests need archives an ordinary zip writer
 * refuses to produce: sizes that lie, an entry left out of the table of contents, a streamed entry
 * whose sizes follow its data. The layout is PKWARE's APPNOTE.TXT, section 4.3.
 */
export interface IZipEntry {
    name: string;
    /** What the entry really holds once unpacked. */
    content: Uint8Array;
    /** Compressed with deflate (8, the default) or stored as it is (0). */
    method?: 0 | 8;
    /** The unpacked size the headers claim; the real one when omitted. */
    declaredSize?: number;
    /** Zero sizes in the local header and the real ones in a data descriptor after the data (bit 3). */
    streamed?: boolean;
    /** Left out of the central directory, the archive's table of contents. */
    hidden?: boolean;
}

const LOCAL_FILE_HEADER = 0x04034b50;
const CENTRAL_FILE_HEADER = 0x02014b50;
const END_OF_CENTRAL_DIRECTORY = 0x06054b50;
const DATA_DESCRIPTOR = 0x08074b50;
const FLAG_DATA_DESCRIPTOR = 0x08;
const VERSION = 20;

/** Little-endian fields in order: [width in bytes, value]. */
function fields(...values: [2 | 4, number][]): Buffer {
    const buffer = Buffer.alloc(values.reduce((sum, [width]) => sum + width, 0));
    let offset = 0;
    for (const [width, value] of values) {
        if (width === 2) buffer.writeUInt16LE(value, offset);
        else buffer.writeUInt32LE(value, offset);
        offset += width;
    }
    return buffer;
}

export function buildZip(entries: readonly IZipEntry[]): Uint8Array<ArrayBuffer> {
    const locals: Buffer[] = [];
    const centrals: Buffer[] = [];
    let offset = 0;

    for (const entry of entries) {
        const method = entry.method ?? 8;
        const data = method === 8 ? deflateRawSync(entry.content) : Buffer.from(entry.content);
        const name = Buffer.from(entry.name, 'utf8');
        const flags = entry.streamed ? FLAG_DATA_DESCRIPTOR : 0;
        const declared = entry.declaredSize ?? entry.content.length;
        // The CRC is left at zero: nothing under test checks it.
        const local = Buffer.concat([
            fields([4, LOCAL_FILE_HEADER], [2, VERSION], [2, flags], [2, method], [2, 0], [2, 0], [4, 0]),
            fields([4, entry.streamed ? 0 : data.length], [4, entry.streamed ? 0 : declared]),
            fields([2, name.length], [2, 0]),
            name,
            data,
            entry.streamed ? fields([4, DATA_DESCRIPTOR], [4, 0], [4, data.length], [4, declared]) : Buffer.alloc(0)
        ]);
        if (!entry.hidden) {
            centrals.push(
                Buffer.concat([
                    fields([4, CENTRAL_FILE_HEADER], [2, VERSION], [2, VERSION], [2, flags], [2, method], [2, 0]),
                    fields([2, 0], [4, 0], [4, data.length], [4, declared], [2, name.length], [2, 0], [2, 0]),
                    fields([2, 0], [2, 0], [4, 0], [4, offset]),
                    name
                ])
            );
        }
        locals.push(local);
        offset += local.length;
    }

    const directory = Buffer.concat(centrals);
    const end = fields(
        [4, END_OF_CENTRAL_DIRECTORY],
        [2, 0],
        [2, 0],
        [2, centrals.length],
        [2, centrals.length],
        [4, directory.length],
        [4, offset],
        [2, 0]
    );
    return new Uint8Array(Buffer.concat([...locals, directory, end]));
}
