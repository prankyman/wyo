import { describe, expect, it } from 'vitest';
import { base64Of, fileBase64 } from './file-base64';

/** A file's bytes written as base64 text, the way the wyo server's calls that carry a whole file ask for them. */
describe('base64Of', () => {
    it('writes bytes as base64 text, with the padding the standard asks for', () => {
        expect(base64Of(new Uint8Array([]))).toBe('');
        expect(base64Of(new Uint8Array([77]))).toBe('TQ==');
        expect(base64Of(new Uint8Array([77, 97]))).toBe('TWE=');
        expect(base64Of(new Uint8Array([77, 97, 110]))).toBe('TWFu');
    });

    it('writes more bytes than one piece holds, and every byte value, so a large file is not cut or changed', () => {
        const bytes = new Uint8Array(100_000).map((_, index) => index % 256);

        const text = base64Of(bytes);

        expect(Buffer.from(text, 'base64').equals(Buffer.from(bytes))).toBe(true);
    });
});

describe('fileBase64', () => {
    it('reads a chosen file whole and gives its bytes as base64', async () => {
        const file = new File([new Uint8Array([80, 75, 3, 4, 255, 0])], 'report.xlsx');

        expect(await fileBase64(file)).toBe('UEsDBP8A');
    });
});
