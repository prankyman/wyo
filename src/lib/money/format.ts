import type { TLocale } from '$lib/i18n/types';
import { roundHalfUp } from './round';
import type { TMoneyInput } from './types';
export type { TMoneyInput } from './types';

/**
 * The ONE place an amount of money becomes text. The locale is required: it is the language code from the address of the page.
 *
 * The amount is rounded on decimal text (`./round.ts`) and only its whole part goes through `Intl.NumberFormat`, as a `BigInt`: no
 * amount is ever a JavaScript floating-point number, so the printed kopecks are exactly the stored ones however large the sum.
 */

/** The locale's way of writing a number: the group separator comes from Intl, with the decimal mark and minus. */
function numberParts(locale: TLocale): { decimal: string; minus: string } {
    const parts = new Intl.NumberFormat(locale).formatToParts(-1.5);
    return {
        decimal: parts.find((part) => part.type === 'decimal')?.value ?? '.',
        minus: parts.find((part) => part.type === 'minusSign')?.value ?? '-'
    };
}

/** Canonical decimal text (`-1234.5600`) written in the locale's own digits grouping and marks. */
function writeDecimal(canonical: string, locale: TLocale): string {
    const negative = canonical.startsWith('-');
    const [whole, fraction] = canonical.replace(/^-/, '').split('.');
    const { decimal, minus } = numberParts(locale);
    const grouped = new Intl.NumberFormat(locale, { useGrouping: true }).format(BigInt(whole));
    return `${negative ? minus : ''}${grouped}${fraction !== undefined ? `${decimal}${fraction}` : ''}`;
}

/**
 * An amount in rubles with two decimals of kopecks, rounded half up: «1 234 567,50» in Russian, "1,234,567.50" in English. No
 * currency sign: the column heading or the sentence around it names the currency.
 */
export function formatMoneyMajor(amount: TMoneyInput, locale: TLocale): string {
    return writeDecimal(roundHalfUp(amount, 2), locale);
}

/**
 * A whole amount in rubles, rounded half up, with no kopecks — «6 999» in Russian, "6,999" in English; no currency sign, the
 * sentence around it names the currency.
 */
export function formatWholeMoney(amount: TMoneyInput, locale: TLocale): string {
    return writeDecimal(roundHalfUp(amount, 0), locale);
}

/**
 * A price kept to four decimals: at least two decimals, the third and fourth only when they are not zero — «1 241,65», «12,3456».
 */
export function formatPrice(price: TMoneyInput, locale: TLocale): string {
    const four = roundHalfUp(price, 4);
    const trimmed = four.replace(/(\.\d{2}\d*?)0+$/, '$1');
    return writeDecimal(trimmed, locale);
}

/**
 * An amount in a data file: rounded half up to `scale` decimals, the locale's decimal mark, no grouping — «1234567,50» — so a
 * spreadsheet or an accounting program reads it back as the number it is.
 */
export function formatMoneyPlain(amount: TMoneyInput, locale: TLocale, scale = 2): string {
    const canonical = roundHalfUp(amount, scale);
    const { decimal, minus } = numberParts(locale);
    return canonical.replace('-', minus).replace('.', decimal);
}
