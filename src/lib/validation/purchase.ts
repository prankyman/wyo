import { z } from 'zod';
import type { components } from '$lib/api/wyo-api';
import type { Infer } from 'sveltekit-superforms';
import { readSearch } from '$lib/forms/search-form';
import { numberField } from './number-input';

/**
 * The numbers the owner types on «Закупка»: a product's five purchase settings, «На моём складе», an entry of «Заказано у
 * поставщика» and the answer «Пришло». The browser checks them with the same limits the wyo server checks them with
 * (`internal/purchase/owner.go`, `limit…`); the wyo server checks again and is the authority. Every number is whole.
 */

type TSettingsInput = components['schemas']['PurchaseSettingsInput'];
type TMyStockInput = components['schemas']['MyStockInput'];
type TOrderInput = components['schemas']['SupplierOrderInput'];
type TSettingsView = components['schemas']['PurchaseSettingsView'];

/** The limits of each number, whole numbers, both ends included; the texts of the fields name the same ones. */
export const PURCHASE_LIMITS = {
    leadDays: { min: 0, max: 365 },
    coverDays: { min: 1, max: 365 },
    safetyDays: { min: 0, max: 365 },
    pack: { min: 1, max: 100_000 },
    myStock: { min: 0, max: 10_000_000 },
    entryUnits: { min: 1, max: 10_000_000 }
} as const;

/** The longest supplier's name or note, in characters. */
export const PURCHASE_TEXT_MAX = 200;

const MESSAGES = {
    default: 'errors.wrong_kind',
    empty: 'errors.required',
    belowMin: 'errors.out_of_range',
    aboveMax: 'errors.out_of_range'
} as const;

/** A whole number within its limits; a blank box is no value: the product is counted by the default of «Настройки». */
const optionalWhole = (limit: { min: number; max: number }) =>
    numberField({ decimals: 0, ...limit }, MESSAGES, { blank: 'none' });

/** A whole number within its limits that must be typed. */
const requiredWhole = (limit: { min: number; max: number }) => numberField({ decimals: 0, ...limit }, MESSAGES);

const DAY = z.string().regex(/^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$/, 'errors.invalid');
const TEXT = z.string().trim().max(PURCHASE_TEXT_MAX, 'errors.out_of_range');

/** «Срок поставки», «Запас на», «Страховой запас», «Кратность», «Поставщик» and «Не закупаю» of one product. */
export const purchaseSettingsSchema = z.object({
    leadDays: optionalWhole(PURCHASE_LIMITS.leadDays),
    coverDays: optionalWhole(PURCHASE_LIMITS.coverDays),
    safetyDays: optionalWhole(PURCHASE_LIMITS.safetyDays),
    pack: optionalWhole(PURCHASE_LIMITS.pack),
    supplier: TEXT,
    notBought: z.boolean()
});

export type TPurchaseSettingsValues = z.infer<typeof purchaseSettingsSchema>;

/** What the boxes hold when the settings of a product open: a product's own value, and nothing where the default counts. */
export function purchaseSettingsStart(view: TSettingsView): {
    leadDays: string;
    coverDays: string;
    safetyDays: string;
    pack: string;
    supplier: string;
    notBought: boolean;
} {
    const own = (setting: TSettingsView['leadDays']) => (setting.own ? String(setting.value) : '');
    return {
        leadDays: own(view.leadDays),
        coverDays: own(view.coverDays),
        safetyDays: own(view.safetyDays),
        pack: own(view.pack),
        supplier: view.supplier,
        notBought: view.notBought
    };
}

/**
 * The call that keeps a product's settings (`PUT /api/v1/purchase/products/{id}/settings`): a blank box is left out (the product
 * is counted by the default again), and «Не закупаю» is sent only when the owner said it, now or before, so that a product the
 * marketplaces archived keeps following their archive until the owner decides.
 */
export function purchaseSettingsPayload(values: TPurchaseSettingsValues, view: TSettingsView): TSettingsInput {
    const payload: TSettingsInput = {};
    if (values.leadDays !== null) payload.leadDays = Number(values.leadDays);
    if (values.coverDays !== null) payload.coverDays = Number(values.coverDays);
    if (values.safetyDays !== null) payload.safetyDays = Number(values.safetyDays);
    if (values.pack !== null) payload.pack = Number(values.pack);
    if (values.supplier !== '') payload.supplier = values.supplier;
    if (view.notBoughtOwn || values.notBought !== view.notBought) payload.notBought = values.notBought;
    return payload;
}

/** «На моём складе»: the units, or nothing to remove the number. */
export const myStockSchema = z.object({ units: optionalWhole(PURCHASE_LIMITS.myStock) });

export type TMyStockValues = z.infer<typeof myStockSchema>;

/** The call that keeps «На моём складе» (`PUT /api/v1/purchase/products/{id}/my-stock`): a blank box removes the number. */
export function myStockPayload(values: TMyStockValues): TMyStockInput {
    return values.units === null ? {} : { units: Number(values.units) };
}

/** «Заказал»: the units ordered, the day they are expected and a note. */
export const supplierOrderSchema = z.object({
    units: requiredWhole(PURCHASE_LIMITS.entryUnits),
    expectedOn: DAY,
    note: TEXT
});

export type TSupplierOrderValues = z.infer<typeof supplierOrderSchema>;

/** The call that adds an entry of «Заказано у поставщика»; an empty note is left out. */
export function supplierOrderPayload(values: TSupplierOrderValues): TOrderInput {
    const payload: TOrderInput = { units: Number(values.units), expectedOn: values.expectedOn };
    if (values.note !== '') payload.note = values.note;
    return payload;
}

/** «Пришло»: whether the units went to a warehouse no marketplace knows, so they are added to «На моём складе». */
export const arrivedSchema = z.object({ addToMine: z.boolean() });

/** The states of the list as the address names them; empty is every state but «Не закупаю». */
export const PURCHASE_STATE_FILTERS = ['due', 'soon', 'enough', 'noSales', 'notBought'] as const;

/** The id of the filter form of «Закупка». */
export const PURCHASE_FILTER_ID = 'purchase-filter';

/**
 * What the address of «Закупка» holds: the state (`state`, chosen by the tabs above the list), the supplier and the search (the
 * filter form's two boxes). Every filter is text; an empty one filters nothing. The wyo server checks them again.
 */
export const purchaseFilterSchema = z.object({
    state: z.enum(['', ...PURCHASE_STATE_FILTERS]).default(''),
    supplier: z.string().trim().max(PURCHASE_TEXT_MAX, 'errors.out_of_range').default(''),
    q: z.string().trim().max(100, 'errors.search_too_long').default('')
});

export type TPurchaseFilter = z.infer<typeof purchaseFilterSchema>;

/** The filter the address holds; an address that cannot be read shows the whole list, with empty boxes. */
export async function readPurchaseFilter(url: URL): Promise<Infer<typeof purchaseFilterSchema, 'zod4'>> {
    const read = await readSearch(url, purchaseFilterSchema, PURCHASE_FILTER_ID);
    return read.valid ? read.data : purchaseFilterSchema.parse({});
}
