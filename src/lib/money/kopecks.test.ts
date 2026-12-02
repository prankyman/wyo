import { describe, expect, it } from 'vitest';
import { kopecksToText } from './kopecks';

/** `src/lib/money/kopecks.ts`: whole kopecks, as the wyo server's API gives them, become the decimal text `format.ts` reads. */
describe('kopecksToText', () => {
    it.each([
        [123450, '1234.50'],
        [5, '0.05'],
        [100, '1.00'],
        [0, '0.00'],
        [-5, '-0.05'],
        [-123456, '-1234.56'],
        [9007199254740991, '90071992547409.91']
    ])('writes %i kopecks as %s, by integer arithmetic only', (kopecks, expected) => {
        expect(kopecksToText(kopecks)).toBe(expected);
    });

    it.each([[1.5], [Number.NaN], [Number.POSITIVE_INFINITY]])(
        'refuses %s, which is not a whole number of kopecks',
        (value) => {
            expect(() => kopecksToText(value)).toThrow('Not a whole number of kopecks');
        }
    );
});
