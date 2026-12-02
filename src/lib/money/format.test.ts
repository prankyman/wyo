import { describe, expect, it } from 'vitest';
import { formatMoneyMajor, formatMoneyPlain, formatPrice, formatWholeMoney } from './format';

/** `src/lib/money/format.ts`: the one place an amount becomes text. */

/** Intl puts a narrow or a plain no-break space between thousands; one plain space reads the same. */
const spaced = (text: string) => text.replace(/[\u00a0\u202f]/g, ' ');

/** A number class that keeps its digits as text and writes them with `toString()`, as a decimal library's number does. */
class DecimalText {
    constructor(private readonly digits: string) {}
    toString(): string {
        return this.digits;
    }
}

describe('formatMoneyMajor', () => {
    it.each([
        ['1234567.5', 'ru', '1 234 567,50'],
        ['1234567.5', 'en', '1,234,567.50'],
        ['0', 'ru', '0,00'],
        ['-2.005', 'ru', '-2,01'],
        ['999999999999.99', 'en', '999,999,999,999.99']
    ])('prints %s in %s as %s: rubles and two decimals of kopecks, rounded half up', (amount, locale, expected) => {
        expect(spaced(formatMoneyMajor(amount, locale))).toBe(expected);
    });

    it('prints an amount held as a decimal number exactly', () => {
        expect(spaced(formatMoneyMajor(new DecimalText('6.6'), 'en'))).toBe('6.60');
    });
});

describe('formatWholeMoney', () => {
    it.each([
        ['6999', 'ru', '6 999'],
        ['15000', 'en', '15,000'],
        ['2.5', 'ru', '3'],
        ['0', 'zh', '0']
    ])('prints %s in %s as %s: whole rubles, rounded half up, no kopecks', (amount, locale, expected) => {
        expect(spaced(formatWholeMoney(amount, locale))).toBe(expected);
    });
});

describe('formatPrice', () => {
    it.each([
        ['1241.65', 'ru', '1 241,65'],
        ['0.2', 'en', '0.20'],
        ['12.3456', 'en', '12.3456'],
        ['12.34567', 'en', '12.3457'],
        ['12.3400', 'ru', '12,34']
    ])('prints the price %s in %s as %s: at least two decimals, at most four', (price, locale, expected) => {
        expect(spaced(formatPrice(price, locale))).toBe(expected);
    });
});

describe('formatMoneyPlain', () => {
    it.each([
        ['1234567.505', 'ru', 2, '1234567,51'],
        ['-0.5', 'en', 2, '-0.50'],
        ['0.22', 'ru', 4, '0,2200']
    ])(
        'writes %s in %s for a data file as %s: no grouping, the language’s decimal mark',
        (amount, locale, scale, expected) => {
            expect(formatMoneyPlain(amount, locale, scale)).toBe(expected);
        }
    );
});
