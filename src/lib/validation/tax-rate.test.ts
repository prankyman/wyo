import { describe, expect, it } from 'vitest';
import { hundredthsToPercentText, percentTextToHundredths, taxRateField } from './tax-rate';

/** The tax rate is typed as per cent with up to two decimals and travels as whole hundredths of a per cent (600 is 6 %). */
describe('hundredthsToPercentText', () => {
    it.each([
        [600, 'ru', '6'],
        [650, 'ru', '6,5'],
        [1, 'ru', '0,01'],
        [1234, 'ru', '12,34'],
        [10000, 'ru', '100'],
        [0, 'ru', '0'],
        [650, 'en', '6.5']
    ])('writes %i hundredths in %s as «%s», the way a person types a percentage', (hundredths, lang, expected) => {
        expect(hundredthsToPercentText(hundredths, lang)).toBe(expected);
    });
});

describe('percentTextToHundredths', () => {
    it.each([
        ['6', 600],
        ['6.5', 650],
        ['0.01', 1],
        ['12.34', 1234],
        ['100', 10000],
        ['0', 0],
        ['6,5', 650],
        ['', 0]
    ])('reads «%s» as %i hundredths, by whole-number arithmetic', (text, expected) => {
        expect(percentTextToHundredths(text)).toBe(expected);
    });
});

describe('percentTextToHundredths of a text that is not a rate', () => {
    it('is an error, because the box’s check refuses such a text before it is read', () => {
        expect(() => percentTextToHundredths('101')).toThrow('Not a tax rate: 101');
    });
});

describe('taxRateField', () => {
    it.each([
        ['6', '6'],
        ['6,5', '6.5'],
        ['0,01', '0.01'],
        ['100', '100'],
        ['', '0'],
        ['   ', '0']
    ])('accepts «%s» and reads it as %s; a blank box means no tax', (typed, canonical) => {
        const result = taxRateField().safeParse(typed);

        expect(result.success).toBe(true);
        expect(result.data).toBe(canonical);
    });

    it.each([
        ['101', 'errors.out_of_range'],
        ['-1', 'errors.out_of_range'],
        ['6,555', 'settings.tax.rate.error.wrong'],
        ['шесть', 'settings.tax.rate.error.wrong'],
        ['6,5,5', 'settings.tax.rate.error.wrong']
    ])('refuses «%s» with the text %s', (typed, key) => {
        const result = taxRateField().safeParse(typed);

        expect(result.success).toBe(false);
        expect(result.error?.issues.map((issue) => issue.message)).toEqual([key]);
    });
});
