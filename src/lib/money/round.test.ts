import { describe, expect, it } from 'vitest';
import { moneyDecimalText, roundHalfUp } from './round';

/** A number class that keeps its digits as text and writes them with `toString()`, as a decimal library's number does. */
class DecimalText {
    constructor(private readonly digits: string) {}
    toString(): string {
        return this.digits;
    }
}

/** Rounding of money: half up, away from zero, on decimal text — never a float. */
describe('roundHalfUp', () => {
    it.each([
        ['1.005', 2, '1.01'],
        ['1.004', 2, '1.00'],
        ['-1.005', 2, '-1.01'],
        ['2.675', 2, '2.68'],
        ['0.3', 2, '0.30'],
        ['12', 2, '12.00'],
        ['0.0049', 2, '0.00'],
        ['-0.004', 2, '0.00'],
        ['6.6', 0, '7'],
        ['123.45675', 4, '123.4568'],
        ['999999999999.995', 2, '1000000000000.00'],
        ['+5', 2, '5.00'],
        ['.5', 0, '1']
    ])('rounds %s to %i places as %s', (value, scale, expected) => {
        expect(roundHalfUp(value, scale)).toBe(expected);
    });

    it('takes anything that writes itself as decimal text and never goes through a JavaScript number', () => {
        // 30 days × 0.22 ₽ as floats is 6.6000000000000005; as decimal text it is exactly 6.60.
        expect(roundHalfUp(new DecimalText('6.6'), 2)).toBe('6.60');
        expect(roundHalfUp(new DecimalText('1234567890123.456'), 2)).toBe('1234567890123.46');
    });

    it.each(['', 'abc', '1,5', '1e3', '--1', '1.2.3'])('refuses %j, which is not decimal text', (value) => {
        expect(() => roundHalfUp(value, 2)).toThrow(`Not a decimal amount: ${value}`);
    });
});

describe('money text with two decimals', () => {
    it.each([
        ['1.005', '1.01'],
        [new DecimalText('2800.5'), '2800.50'],
        [new DecimalText('0.0000001'), '0.00'],
        [new DecimalText('-12.345'), '-12.35'],
        [null, '0.00'],
        [undefined, '0.00']
    ])('%s → %s', (value, expected) => {
        expect(moneyDecimalText(value)).toBe(expected);
    });
});
