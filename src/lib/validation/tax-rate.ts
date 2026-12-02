import { getLocale } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import { numberField, readNumberText } from './number-input';

/**
 * The tax rate of «Настройки». A person types it as per cent with up to two decimals («6», «6,5»); the wyo server keeps it as
 * whole hundredths of a per cent (`tax.rate`: 600 is 6 %, 650 is 6,5 %), because money and rates are never floating-point
 * numbers. The two steps between the box and the call are here, done on whole numbers only.
 */

/** What a rate may be: 0 to 100 per cent, two places. */
const RATE_RULE = { decimals: 2, min: 0, max: 100 } as const;

/** The refusal texts of a typed rate: its own sentence for a text that is not a rate, the shared one for a rate out of bounds. */
const RATE_MESSAGES = {
    default: 'settings.tax.rate.error.wrong',
    negative: 'errors.out_of_range',
    belowMin: 'errors.out_of_range',
    aboveMax: 'errors.out_of_range'
} as const;

/**
 * The check of the rate's box: 0 to 100 per cent, two places at the most. A blank box means no tax is counted (0). The value that
 * passes is the canonical decimal text, a dot for the decimal mark.
 */
export function taxRateField() {
    return numberField(RATE_RULE, RATE_MESSAGES, { blank: 'zero' });
}

/** The box's text for a stored rate: 650 is «6,5» in Russian and «6.5» in English; 600 is «6». */
export function hundredthsToPercentText(hundredths: number, lang?: TLocale): string {
    const whole = Math.trunc(hundredths / 100);
    const fraction = String(hundredths % 100)
        .padStart(2, '0')
        .replace(/0+$/, '');
    if (fraction === '') return String(whole);
    const mark = new Intl.NumberFormat(getLocale(lang))
        .formatToParts(1.5)
        .find((part) => part.type === 'decimal')?.value;
    return `${whole}${mark ?? '.'}${fraction}`;
}

/**
 * The whole hundredths of a per cent a rate is: «6.5» and «6,5» are 650, a blank box is 0 (no tax). Whole-number arithmetic, no
 * floating-point step. A text that is not a rate is an error: the box's check refuses it before this is called.
 */
export function percentTextToHundredths(text: string): number {
    if (text.trim() === '') return 0;
    const reading = readNumberText(text, RATE_RULE);
    if (!reading.ok) throw new Error(`Not a tax rate: ${text}`);
    const [whole, fraction = ''] = reading.value.split('.');
    return Number(whole) * 100 + Number(fraction.padEnd(2, '0'));
}
