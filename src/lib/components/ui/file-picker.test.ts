import { describe, expect, it } from 'vitest';
import { acceptsOnlyPictures, fileFieldValue, holdsNoFile, keptFiles } from './file-picker';

const file = (name: string) => new File(['x'], name);

describe('acceptsOnlyPictures', () => {
    it.each([
        ['image/*', true],
        ['image/jpeg', true],
        ['image/jpeg, image/png', true],
        ['.jpg,.png', true],
        ['.csv,text/csv', false],
        ['.pdf,.png,.jpg', false],
        ['image/jpeg,image/png,application/pdf,.xlsx', false],
        ['', false]
    ])('%s → %s', (accept, pictures) => {
        expect(acceptsOnlyPictures(accept)).toBe(pictures);
    });
});

describe('keptFiles', () => {
    it('keeps the earlier files first and the new ones up to the limit, telling what was left out', () => {
        const [a, b, c] = [file('a'), file('b'), file('c')];
        expect(keptFiles([a], [b], 3)).toEqual({ kept: [a, b], leftOut: false });
        expect(keptFiles([a], [b, c], 2)).toEqual({ kept: [a, b], leftOut: true });
        expect(keptFiles([], [a, b], Infinity)).toEqual({ kept: [a, b], leftOut: false });
    });
});

describe('fileFieldValue', () => {
    it('gives a one-file field its first file, or nothing when none is kept', () => {
        const [first, second] = [file('a.pdf'), file('b.pdf')];
        expect(fileFieldValue([first, second], false)).toBe(first);
        expect(fileFieldValue([], false)).toBeUndefined();
    });

    it('gives a several-files field the whole list, the empty list included', () => {
        const kept = [file('a.pdf'), file('b.pdf')];
        expect(fileFieldValue(kept, true)).toEqual(kept);
        expect(fileFieldValue([], true)).toEqual([]);
    });
});

describe('holdsNoFile', () => {
    it.each([
        [undefined, true],
        [null, true],
        [[], true],
        [[file('a.pdf')], false],
        [file('a.pdf'), false]
    ])('reads %s as empty: %s', (value, empty) => {
        expect(holdsNoFile(value)).toBe(empty);
    });
});
