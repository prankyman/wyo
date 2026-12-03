import { describe, expect, it } from 'vitest';
import { realWarehousePayload, realWarehouseSchema } from './real-warehouse';

describe('realWarehouseSchema', () => {
    it('accepts a name and two places', () => {
        expect(realWarehouseSchema.safeParse({ name: 'Склад на Ленина', places: ['7:501', '8:9'] }).success).toBe(true);
    });

    it('refuses an empty name, a name over 100 characters and fewer than two places, each with the text key of its field', () => {
        const empty = realWarehouseSchema.safeParse({ name: '  ', places: ['7:501', '8:9'] });
        const long = realWarehouseSchema.safeParse({ name: 'я'.repeat(101), places: ['7:501', '8:9'] });
        const few = realWarehouseSchema.safeParse({ name: 'Склад', places: ['7:501'] });

        expect(empty.error?.issues.map((issue) => [issue.path.join('.'), issue.message])).toEqual([
            ['name', 'errors.required']
        ]);
        expect(long.error?.issues.map((issue) => [issue.path.join('.'), issue.message])).toEqual([
            ['name', 'stock.real.form.name.long']
        ]);
        expect(few.error?.issues.map((issue) => [issue.path.join('.'), issue.message])).toEqual([
            ['places', 'stock.real.form.places.tooFew']
        ]);
    });
});

describe('realWarehousePayload', () => {
    it('sends the name trimmed and each ticked place as its account and warehouse', () => {
        expect(realWarehousePayload({ name: ' Склад ', places: ['7:501', '8:9'] })).toEqual({
            name: 'Склад',
            places: [
                { accountId: 7, warehouse: '501' },
                { accountId: 8, warehouse: '9' }
            ]
        });
    });
});
