import { describe, expect, it } from 'vitest';
import { kopecksToText } from './kopecks';
import { roublesToKopecks } from './roubles';

/** The step from the roubles a person typed to the kopecks the wyo server keeps: whole numbers only, no floating point. */
describe('roublesToKopecks', () => {
    it.each([
        ['300', 30000],
        ['300.5', 30050],
        ['300.50', 30050],
        ['0.07', 7],
        ['0', 0],
        ['0.29', 29],
        ['1.15', 115],
        ['19.99', 1999],
        ['1000000', 100000000],
        ['100000000', 10000000000]
    ])('turns %s roubles into %i kopecks exactly', (text, kopecks) => {
        expect(roublesToKopecks(text)).toBe(kopecks);
    });

    it('is the exact opposite of kopecksToText for every amount a floating-point step would spoil', () => {
        for (const kopecks of [1, 29, 57, 115, 1005, 1999, 290001, 12345678]) {
            expect(roublesToKopecks(kopecksToText(kopecks))).toBe(kopecks);
        }
    });

    it.each([[''], ['abc'], ['1.234'], ['-5'], ['1,5'], ['1e3'], ['.5']])(
        'refuses %j, which is no canonical amount',
        (text) => {
            expect(() => roublesToKopecks(text)).toThrow('Not an amount in roubles');
        }
    );
});
