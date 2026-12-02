import { z } from 'zod';
import { decimalText } from '$lib/i18n/format-number';
import type { TLocale } from '$lib/i18n/types';
import { kopecksToText } from '$lib/money/kopecks';
import { roublesToKopecks } from '$lib/money/roubles';
import { numberField } from './number-input';

/**
 * The cost price of one unit of a product, as the form on «Прибыль» takes it: roubles with up to two decimals («300», «300,50»),
 * from a day. The wyo server keeps whole kopecks; the two steps between the box and the call are here, done on whole numbers
 * only — no floating-point step ever touches an amount. The wyo server checks the same again and is the authority.
 */

/** What a cost price may be: 0 to 100 000 000 roubles, two places. Zero is a price a person may mean (goods that cost nothing). */
const PRICE_RULE = { decimals: 2, min: 0, max: 100_000_000 } as const;

const PRICE_MESSAGES = {
    default: 'costPrice.price.error.wrong',
    empty: 'errors.required',
    belowMin: 'errors.out_of_range',
    aboveMax: 'errors.out_of_range'
} as const;

/** «Себестоимость одной единицы товара, ₽» and «Действует с»; the price is the canonical decimal text, a dot for the mark. */
export const costPriceSchema = z.object({
    price: numberField(PRICE_RULE, PRICE_MESSAGES),
    from: z.string().regex(/^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$/, 'errors.invalid')
});

export type TCostPriceValues = z.infer<typeof costPriceSchema>;

/** The box's text for a stored price: 30050 kopecks is «300,5» in Russian and «300.5» in the other languages; 30000 is «300». */
export function costPriceBoxText(kopecks: number, lang: TLocale): string {
    return decimalText(
        kopecksToText(kopecks)
            .replace(/\.00$/, '')
            .replace(/(\.\d)0$/, '$1'),
        lang
    );
}

/** The call that keeps a product's cost price (`PUT /api/v1/cost-prices`): the price in whole kopecks. */
export function costPricePayload(
    product: string,
    values: TCostPriceValues
): { product: string; price: number; from: string } {
    return { product, price: roublesToKopecks(values.price), from: values.from };
}
