import { z } from 'zod';
import type { Infer } from 'sveltekit-superforms';
import { readSearch } from '$lib/forms/search-form';

/**
 * The filters of the order list and the journal, and the search of «Остатки». They live in the page's address, so a filtered list can be opened again by its
 * link; the page's load reads them with the same schema the filter form checks them with. Every filter is a text: an empty one
 * filters nothing. The wyo server checks them again.
 */

const DAY = z
    .string()
    .regex(/^(\d{4}-\d{2}-\d{2})?$/, 'errors.invalid')
    .default('');
const ID = z.string().regex(/^\d*$/, 'errors.invalid').default('');

/** The period's two days: the last one may not stand before the first. */
function periodInOrder(values: { from: string; to: string }, context: z.RefinementCtx): void {
    if (values.from !== '' && values.to !== '' && values.to < values.from) {
        context.addIssue({ code: 'custom', path: ['to'], message: 'errors.period_reversed' });
    }
}

export const ORDER_STATES = ['new', 'assembling', 'in_delivery', 'received', 'cancelled', 'unknown'] as const;
export const ORDER_SCHEMES = ['fbs', 'fbo', 'express', 'fby', 'dbs', 'pickup'] as const;
/** The test-orders filter: only the test orders (`only`), none of them (`none`), or both (empty). */
export const ORDER_TESTS = ['only', 'none'] as const;
export const JOURNAL_OUTCOMES = ['done', 'limited', 'refused', 'server_error', 'no_connection', 'key_refused'] as const;

/**
 * The filter of «Заказы»: account, scheme, state, the period of creation, a search by number, article or barcode, and
 * «Требуют внимания» (`true`: only the orders that need the owner), and the test orders (`only`, `none`).
 */
export const orderFilterSchema = z
    .object({
        account: ID,
        scheme: z.enum(['', ...ORDER_SCHEMES]).default(''),
        state: z.enum(['', ...ORDER_STATES]).default(''),
        from: DAY,
        to: DAY,
        q: z.string().trim().max(100, 'errors.search_too_long').default(''),
        attention: z.enum(['', 'true']).default(''),
        test: z.enum(['', ...ORDER_TESTS]).default('')
    })
    .superRefine(periodInOrder);

/** The search of the page «Остатки»: a part of an article, a name or a barcode, the same in both of its views. */
export const stockFilterSchema = z.object({
    q: z.string().trim().max(100, 'errors.search_too_long').default('')
});

export const PROFIT_PRODUCT_FILTERS = ['sold', 'all', 'withoutCost'] as const;
export const SALE_KINDS = ['sale', 'return', 'refusal'] as const;

/**
 * What the page «Прибыль» holds in its address: the period (`from`, `to`; both empty is the default of the wyo server, 30 days back
 * to today), the search of its two lists, the list of «По товарам» (`filter`: `sold` is the default, `all` the whole catalogue,
 * `withoutCost` the ones sold without a cost price) and the kind of record of «Продажи и возвраты» (`kind`).
 */
export const profitFilterSchema = z
    .object({
        from: DAY,
        to: DAY,
        q: z.string().trim().max(100, 'errors.search_too_long').default(''),
        filter: z.enum(['', ...PROFIT_PRODUCT_FILTERS]).default(''),
        kind: z.enum(['', ...SALE_KINDS]).default('')
    })
    .superRefine(periodInOrder);

/** The owner's own period on «Прибыль»: both days are needed, and the last may not stand before the first. */
export const profitPeriodSchema = z
    .object({
        from: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, 'errors.required'),
        to: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, 'errors.required')
    })
    .superRefine(periodInOrder);
export const PROFIT_PERIOD_ID = 'profit-period';

/** The place a request went to that is no marketplace: the fulfilment centre (`GET /api/v1/journal?target=fulfilment`). */
export const FULFILMENT_TARGET = 'fulfilment';

/**
 * The filter of «Журнал запросов»: account, outcome, where the request went (a marketplace's code, or `FULFILMENT_TARGET` for the
 * fulfilment centre) and the period.
 */
export const journalFilterSchema = z
    .object({
        account: ID,
        outcome: z.enum(['', ...JOURNAL_OUTCOMES]).default(''),
        target: z
            .string()
            .regex(/^[A-Za-z0-9_-]*$/, 'errors.invalid')
            .default(''),
        from: DAY,
        to: DAY
    })
    .superRefine(periodInOrder);

/** The filter forms' ids: a page's form and its load read the same values. */
export const ORDER_FILTER_ID = 'orders-filter';
export const JOURNAL_FILTER_ID = 'journal-filter';
export const STOCK_FILTER_ID = 'stock-filter';
export const PROFIT_FILTER_ID = 'profit-filter';

export type TOrderFilter = z.infer<typeof orderFilterSchema>;
export type TJournalFilter = z.infer<typeof journalFilterSchema>;
export type TStockFilter = z.infer<typeof stockFilterSchema>;
export type TProfitFilter = z.infer<typeof profitFilterSchema>;

/**
 * The filter a list's address holds. An address that cannot be read (a state that does not exist, a period turned round) shows
 * the whole list: the filter form then shows empty boxes, and nothing is refused before the person typed anything.
 */
export async function readListFilter<
    TSchema extends
        typeof orderFilterSchema | typeof journalFilterSchema | typeof stockFilterSchema | typeof profitFilterSchema
>(url: URL, schema: TSchema, id: string): Promise<Infer<TSchema, 'zod4'>> {
    const read = await readSearch(url, schema, id);
    if (read.valid) return read.data as Infer<TSchema, 'zod4'>;
    // TSchema is one of four schemas, and TypeScript does not narrow what `parse` returns for such a type, so the empty filter
    // goes through `unknown`; `parse` itself checks the value against the schema it was given.
    return schema.parse({}) as unknown as Infer<TSchema, 'zod4'>;
}
