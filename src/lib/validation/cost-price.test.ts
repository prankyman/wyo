import { describe, expect, it } from 'vitest';
import { costPriceBoxText, costPricePayload, costPriceSchema } from './cost-price';

describe('costPriceSchema', () => {
    it.each([
        ['300', '300'],
        ['300,5', '300.5'],
        ['1 200,25', '1200.25'],
        ['0', '0'],
        ['100000000', '100000000']
    ])('reads the price %j as the exact decimal text %j', (typed, canonical) => {
        const read = costPriceSchema.safeParse({ price: typed, from: '2026-11-18' });

        expect(read.success).toBe(true);
        expect(read.data?.price).toBe(canonical);
    });

    it.each([
        ['', 'errors.required'],
        ['abc', 'costPrice.price.error.wrong'],
        ['300,555', 'costPrice.price.error.wrong'],
        ['-5', 'costPrice.price.error.wrong'],
        ['100000001', 'errors.out_of_range']
    ])('refuses the price %j with %s', (typed, message) => {
        const read = costPriceSchema.safeParse({ price: typed, from: '2026-11-18' });

        expect(read.success).toBe(false);
        expect(read.error?.issues.map((issue) => issue.message)).toEqual([message]);
    });

    it.each([[''], ['18.11.2026'], ['2026-13-40x']])('refuses the day %j: a day is typed as YYYY-MM-DD', (from) => {
        const read = costPriceSchema.safeParse({ price: '300', from });

        expect(read.success).toBe(false);
        expect(read.error?.issues[0].path).toEqual(['from']);
    });
});

describe('costPriceBoxText', () => {
    it.each([
        [30000, '300'],
        [30050, '300,5'],
        [30055, '300,55'],
        [5, '0,05'],
        [0, '0']
    ])('writes %i kopecks in the box as %s, with the decimal comma of a Russian keyboard', (kopecks, text) => {
        expect(costPriceBoxText(kopecks, 'ru')).toBe(text);
    });
});

describe('costPricePayload', () => {
    it('is the call that keeps the price: the product, the price in whole kopecks, the day', () => {
        expect(costPricePayload('b:2040000000017', { price: '300.5', from: '2026-11-18' })).toEqual({
            product: 'b:2040000000017',
            price: 30050,
            from: '2026-11-18'
        });
    });
});
