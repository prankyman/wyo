import { describe, expect, it } from 'vitest';
import { IMPORT_MAX_BYTES, IMPORT_MAX_ROWS, IMPORT_MAX_UNPACKED_BYTES } from './import-limits';

describe('the limits of a file the wyo interface reads', () => {
    it.each([
        ['the size of the file: 5 MB', IMPORT_MAX_BYTES, 5_242_880],
        ['the size it unpacks to: 25 MB', IMPORT_MAX_UNPACKED_BYTES, 26_214_400],
        ['the number of data rows: 10 000', IMPORT_MAX_ROWS, 10_000]
    ])('are fixed: %s', (_what, limit, expected) => {
        expect(limit).toBe(expected);
    });
});
