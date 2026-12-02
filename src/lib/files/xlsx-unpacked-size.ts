import type { TXlsxUnpackedSize } from './types';
export type { TXlsxUnpackedSize } from './types';

/**
 * How much memory reading a chosen .xlsx will take, found out BEFORE the workbook reader (`read-excel-file/browser`) is handed the
 * file.
 *
 * An .xlsx is a zip archive, and deflate packs repetitive XML about a thousand times over: a 5 MB file can hold a sheet of one or two
 * gigabytes. The reader unpacks every `.xml` part completely into memory and parses each as one string, so such a file would freeze
 * the browser tab of the person who chose it. The file-size limit counts packed bytes and cannot see this.
 *
 * The reader ignores the archive's table of contents (the central directory at its end): it reads the parts one after another from
 * the first byte, as a stream is read. A check of the table of contents alone would therefore trust sizes nothing enforces. This
 * walks the archive the way the reader does and, for every part the reader unpacks — a name ending in `.xml` or `.xml.rels` —
 * counts the larger of the size its header declares (the reader allocates that much up front) and the size it really unpacks to,
 * measured by unpacking it here with a hard cap on the output. Parts the reader skips unread, such as pictures, are not counted.
 *
 * It works on plain bytes and the browser's own `DecompressionStream`, so it runs in the browser, where the file is read.
 *
 * Record layouts: PKWARE's APPNOTE.TXT, section 4.3.
 */

const LOCAL_FILE_HEADER = 0x04034b50;
const CENTRAL_FILE_HEADER = 0x02014b50;
const END_OF_CENTRAL_DIRECTORY = 0x06054b50;
const DATA_DESCRIPTOR_SIGNATURE = [0x50, 0x4b, 0x07, 0x08];
const LOCAL_HEADER_LENGTH = 30;
const CENTRAL_HEADER_LENGTH = 46;
/** Signature, CRC and the two sizes: the reader always reads sixteen bytes after streamed data. */
const DATA_DESCRIPTOR_LENGTH = 16;
/** General-purpose bit 3: the sizes follow the data instead of standing in the header. */
const FLAG_DATA_DESCRIPTOR = 0x08;
/** A size field set to this means "see the ZIP64 extension", which a 5 MB workbook never needs. */
const ZIP64_MARKER = 0xffffffff;
const METHOD_STORED = 0;

class UnreadableArchive extends Error {}
class OverTheLimit extends Error {}

interface IPart {
    name: string;
    method: number;
    /** What the header says the part unpacks to; 0 when the header does not say. */
    declaredSize: number;
    data: Uint8Array;
    /** Where the next record starts. */
    next: number;
}

/** The parts read-excel-file unpacks (its `filterZipArchiveEntry`); everything else is drained unread. */
function isUnpackedByReader(name: string): boolean {
    return name.endsWith('.xml') || name.endsWith('.xml.rels');
}

/** Where the data descriptor's signature first stands from `from` on, or -1. */
function indexOfDataDescriptor(archive: Uint8Array, from: number): number {
    for (let at = from; at + DATA_DESCRIPTOR_SIGNATURE.length <= archive.length; at += 1) {
        if (DATA_DESCRIPTOR_SIGNATURE.every((byte, index) => archive[at + index] === byte)) return at;
    }
    return -1;
}

function readPart(archive: Uint8Array, view: DataView, offset: number): IPart {
    const flags = view.getUint16(offset + 6, true);
    const method = view.getUint16(offset + 8, true);
    const compressedSize = view.getUint32(offset + 18, true);
    const uncompressedSize = view.getUint32(offset + 22, true);
    const nameStart = offset + LOCAL_HEADER_LENGTH;
    const nameEnd = nameStart + view.getUint16(offset + 26, true);
    const dataStart = nameEnd + view.getUint16(offset + 28, true);
    if (dataStart > archive.length || compressedSize === ZIP64_MARKER || uncompressedSize === ZIP64_MARKER) {
        throw new UnreadableArchive();
    }
    const name = new TextDecoder().decode(archive.subarray(nameStart, nameEnd));

    // The reader's own rule: the sizes are known unless bit 3 is set AND the header left them at zero.
    if ((flags & FLAG_DATA_DESCRIPTOR) === 0 || compressedSize > 0) {
        const dataEnd = dataStart + compressedSize;
        if (dataEnd > archive.length) throw new UnreadableArchive();
        return {
            name,
            method,
            declaredSize: uncompressedSize,
            data: archive.subarray(dataStart, dataEnd),
            next: dataEnd
        };
    }
    // Streamed data runs up to the data descriptor's signature, exactly where the reader stops it.
    const dataEnd = indexOfDataDescriptor(archive, dataStart);
    if (dataEnd < 0) throw new UnreadableArchive();
    return {
        name,
        method,
        declaredSize: 0,
        data: archive.subarray(dataStart, dataEnd),
        next: dataEnd + DATA_DESCRIPTOR_LENGTH
    };
}

/**
 * How many bytes a raw-deflate stream unpacks to. Reading stops with `OverTheLimit` the moment the output passes `limit`, so a bomb
 * costs this check no more than the limit itself; data that will not inflate rejects with the stream's own error.
 */
async function inflatedSize(data: Uint8Array, limit: number): Promise<number> {
    const packed = new Uint8Array(data);
    const reader = new Blob([packed]).stream().pipeThrough(new DecompressionStream('deflate-raw')).getReader();
    let size = 0;
    for (;;) {
        const { done, value } = await reader.read();
        if (done) return size;
        size += value.length;
        if (size > limit) {
            await reader.cancel();
            throw new OverTheLimit();
        }
    }
}

/** The memory the reader will spend on one part. */
async function unpackedSize(part: IPart, budget: number): Promise<number> {
    if (part.declaredSize > budget) return part.declaredSize;
    // The reader inflates every part whose method is not "stored", whatever number it carries.
    const real = part.method === METHOD_STORED ? part.data.length : await inflatedSize(part.data, Math.max(1, budget));
    return Math.max(part.declaredSize, real);
}

/**
 * `ok` when every part the reader unpacks fits in `maxBytes` together; `tooLarge` when they do not; `unreadable` when the archive is
 * not one the reader could walk.
 */
export async function checkXlsxUnpackedSize(bytes: Uint8Array, maxBytes: number): Promise<TXlsxUnpackedSize> {
    const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
    let total = 0;
    try {
        let offset = 0;
        let inCentralDirectory = false;
        while (offset < bytes.length) {
            const signature = view.getUint32(offset, true);
            if (signature === LOCAL_FILE_HEADER) {
                const part = readPart(bytes, view, offset);
                if (isUnpackedByReader(part.name)) {
                    total += await unpackedSize(part, maxBytes - total);
                    if (total > maxBytes) return 'tooLarge';
                }
                offset = part.next;
            } else if (signature === CENTRAL_FILE_HEADER) {
                inCentralDirectory = true;
                const variable =
                    view.getUint16(offset + 28, true) +
                    view.getUint16(offset + 30, true) +
                    view.getUint16(offset + 32, true);
                offset += CENTRAL_HEADER_LENGTH + variable;
            } else if (signature === END_OF_CENTRAL_DIRECTORY || inCentralDirectory) {
                // The reader stops at the end record, and past the table of contents it skips anything else straight to that
                // record: nothing further is unpacked.
                return 'ok';
            } else {
                return 'unreadable';
            }
        }
        return 'ok';
    } catch (error) {
        // The bytes are the person's: a read past their end or data that will not inflate is a property of the file, like a
        // workbook the reader cannot open.
        return error instanceof OverTheLimit ? 'tooLarge' : 'unreadable';
    }
}
