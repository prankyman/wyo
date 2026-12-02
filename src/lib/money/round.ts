import type { TMoneyInput } from './types';
export type { TMoneyInput } from './types';

/** Decimal text as the wyo server's API writes it: an optional sign, digits, a dot, digits. */
const DECIMAL_TEXT = /^([+-]?)(\d*)(?:\.(\d*))?$/;

/**
 * Rounds an amount to `scale` decimal places, half up — a half goes away from zero — and returns canonical text with exactly
 * `scale` decimals: `roundHalfUp('1.005', 2)` is `'1.01'`, never the `'1.00'` that `(1.005).toFixed(2)` gives, because 1.005 has
 * no exact binary form.
 *
 * The work is done on whole numbers (`BigInt`), so no digit is ever lost, whatever the size. A zero result carries no sign.
 */
export function roundHalfUp(value: TMoneyInput, scale: number): string {
    const text = value.toString().trim();
    const match = DECIMAL_TEXT.exec(text);
    if (!match || (match[2] === '' && (match[3] ?? '') === '')) throw new Error(`Not a decimal amount: ${text}`);

    const [, sign, whole, fraction = ''] = match;
    const kept = fraction.slice(0, scale).padEnd(scale, '0');
    const next = fraction.length > scale ? Number(fraction[scale]) : 0;

    let units = BigInt(`${whole || '0'}${kept}`);
    if (next >= 5) units += 1n;

    const digits = units.toString().padStart(scale + 1, '0');
    const head = digits.slice(0, digits.length - scale);
    const tail = digits.slice(digits.length - scale);
    const negative = sign === '-' && units !== 0n;
    return `${negative ? '-' : ''}${head}${scale > 0 ? `.${tail}` : ''}`;
}

/**
 * An amount (decimal text) as money text with exactly two decimals, half up: `'1.005'` → `'1.01'`; a missing amount is `'0.00'`.
 */
export function moneyDecimalText(value: TMoneyInput | null | undefined): string {
    if (value === null || value === undefined) return '0.00';
    return roundHalfUp(value, 2);
}
