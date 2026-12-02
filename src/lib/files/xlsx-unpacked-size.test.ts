import { buildZip } from '$test/support/zip';
import type { IZipEntry } from '$test/support/zip';
import { describe, expect, it } from 'vitest';
import writeXlsxFile from 'write-excel-file/browser';
import { checkXlsxUnpackedSize } from './xlsx-unpacked-size';

/**
 * The limit is a parameter, so a few kilobytes stand in for the 25 MB the import uses and no test
 * has to build a real bomb. Content of spaces packs to almost nothing, like the attack's does.
 */
const LIMIT = 4096;
const spaces = (length: number) => new Uint8Array(length).fill(0x20);
const sheet = (fields: Partial<IZipEntry>): IZipEntry => ({
    name: 'xl/worksheets/sheet1.xml',
    content: spaces(100),
    ...fields
});
/** A stored sheet's local record: the 30-byte header, the name, then its 100 bytes as they are. */
const STORED_SHEET_LENGTH = 30 + 'xl/worksheets/sheet1.xml'.length + 100;

describe('checkXlsxUnpackedSize', () => {
    it('passes a real workbook', async () => {
        const workbook = await writeXlsxFile([
            ['Артикул', 'Количество'],
            ['TSHIRT-M', 2]
        ]).toBlob();

        expect(await checkXlsxUnpackedSize(new Uint8Array(await workbook.arrayBuffer()), 25 * 1024 * 1024)).toBe('ok');
    });

    it.each<[string, IZipEntry[]]>([
        ['a sheet that honestly unpacks past the limit', [sheet({ content: spaces(LIMIT + 1) })]],
        ['a sheet whose header claims more than the limit', [sheet({ declaredSize: LIMIT + 1 })]],
        [
            'a sheet whose header claims less than it unpacks to',
            [sheet({ content: spaces(LIMIT * 4), declaredSize: 10 })]
        ],
        ['a streamed sheet, sized only after its data', [sheet({ content: spaces(LIMIT * 4), streamed: true })]],
        [
            'XML parts that pass one by one and not together',
            [sheet({ content: spaces(3000) }), sheet({ name: 'xl/sharedStrings.xml', content: spaces(3000) })]
        ],
        [
            'a part missing from the table of contents',
            [sheet({}), sheet({ name: 'x.xml.rels', content: spaces(LIMIT + 1), hidden: true })]
        ],
        ['a stored (uncompressed) sheet past the limit', [sheet({ content: spaces(LIMIT + 1), method: 0 })]]
    ])('refuses %s', async (_label, entries) => {
        expect(await checkXlsxUnpackedSize(buildZip(entries), LIMIT)).toBe('tooLarge');
    });

    it('does not count a large part the workbook reader never unpacks, such as a picture', async () => {
        const archive = buildZip([sheet({}), { name: 'xl/media/image1.png', content: spaces(LIMIT * 4) }]);

        expect(await checkXlsxUnpackedSize(archive, LIMIT)).toBe('ok');
    });

    it.each<[string, Uint8Array]>([
        ['an archive cut short inside a part', buildZip([sheet({})]).subarray(0, 40)],
        [
            'a part whose data is not deflate',
            buildZip([sheet({ content: spaces(50), method: 0 })]).map((byte, index) => (index === 8 ? 8 : byte))
        ],
        ['a streamed part that never ends', buildZip([sheet({ streamed: true })]).subarray(0, 60)],
        [
            'a record that is not a zip record',
            new Uint8Array([
                ...buildZip([sheet({ method: 0 })]).subarray(0, STORED_SHEET_LENGTH),
                0x41,
                0x42,
                0x43,
                0x44
            ])
        ],
        ['a size only the ZIP64 extension could carry', buildZip([sheet({ declaredSize: 0xffffffff })])]
    ])('reports %s as unreadable', async (_label, archive) => {
        expect(await checkXlsxUnpackedSize(archive, LIMIT)).toBe('unreadable');
    });
});
