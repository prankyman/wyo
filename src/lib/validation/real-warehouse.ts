import { z } from 'zod';
import { placeOfKey } from '$lib/components/stock/real-warehouses';
import type { TRealWarehousePlace } from '$lib/components/stock/types';

/**
 * The form «Объединить склады» / «Изменить» of a real warehouse: its name and the places ticked (each `account:warehouse`). The
 * wyo server checks the same again — a name, two places or more, each one an account lists, none in another real warehouse — and is
 * the authority; the messages are keys of `messages/`.
 */

/** The longest name of a real warehouse, in characters; the wyo server holds the same limit. */
export const REAL_WAREHOUSE_NAME_MAX = 100;

/** The fewest places that make one real warehouse: a single warehouse has nothing to join. */
export const REAL_WAREHOUSE_PLACES_MIN = 2;

export const realWarehouseSchema = z.object({
    name: z.string().trim().min(1, 'errors.required').max(REAL_WAREHOUSE_NAME_MAX, 'stock.real.form.name.long'),
    places: z.array(z.string()).min(REAL_WAREHOUSE_PLACES_MIN, 'stock.real.form.places.tooFew')
});

export type TRealWarehouseValues = z.infer<typeof realWarehouseSchema>;

/** The call that keeps a real warehouse (`POST /api/v1/stock/real-warehouses`, `PUT …/{id}`). */
export function realWarehousePayload(values: TRealWarehouseValues): { name: string; places: TRealWarehousePlace[] } {
    return { name: values.name.trim(), places: values.places.map(placeOfKey) };
}
