import { describe, expect, it } from 'vitest';
import {
    purchaseFilterSchema,
    readPurchaseFilter,
    myStockPayload,
    myStockSchema,
    purchaseSettingsPayload,
    purchaseSettingsSchema,
    purchaseSettingsStart,
    supplierOrderPayload,
    supplierOrderSchema
} from './purchase';
import type { components } from '$lib/api/wyo-api';

type TSettingsView = components['schemas']['PurchaseSettingsView'];

const VIEW: TSettingsView = {
    leadDays: { value: 21, own: true },
    coverDays: { value: 30, own: false },
    safetyDays: { value: 7, own: false },
    pack: { value: 12, own: true },
    supplier: 'Фабрика Север',
    notBought: false,
    notBoughtOwn: false
};
const BLANK = { leadDays: '', coverDays: '', safetyDays: '', pack: '', supplier: '', notBought: false };

/** The numbers typed on «Закупка»: the same limits as the wyo server, a blank box meaning «по умолчанию» or «убрать». */
describe('the settings of a product', () => {
    it('starts the boxes with the product’s own values and leaves them empty where the default of «Настройки» counts', () => {
        expect(purchaseSettingsStart(VIEW)).toEqual({
            leadDays: '21',
            coverDays: '',
            safetyDays: '',
            pack: '12',
            supplier: 'Фабрика Север',
            notBought: false
        });
    });

    it('reads blank boxes as no value and typed ones as whole numbers, and sends only what was typed', () => {
        const parsed = purchaseSettingsSchema.parse({ ...BLANK, leadDays: '21', pack: ' 12 ', supplier: ' Фабрика ' });

        expect(parsed).toEqual({
            leadDays: '21',
            coverDays: null,
            safetyDays: null,
            pack: '12',
            supplier: 'Фабрика',
            notBought: false
        });
        expect(purchaseSettingsPayload(parsed, VIEW)).toEqual({ leadDays: 21, pack: 12, supplier: 'Фабрика' });
    });

    it.each([
        ['leadDays', '366'],
        ['leadDays', '-1'],
        ['coverDays', '0'],
        ['safetyDays', '366'],
        ['pack', '0'],
        ['pack', '100001'],
        ['pack', '1,5'],
        ['leadDays', 'abc']
    ])('refuses %s typed as «%s»', (field, text) => {
        expect(purchaseSettingsSchema.safeParse({ ...BLANK, [field]: text }).success).toBe(false);
    });

    it('refuses a supplier’s name longer than 200 characters', () => {
        expect(purchaseSettingsSchema.safeParse({ ...BLANK, supplier: 'я'.repeat(201) }).success).toBe(false);
        expect(purchaseSettingsSchema.safeParse({ ...BLANK, supplier: 'я'.repeat(200) }).success).toBe(true);
    });

    it('sends «Не закупаю» only when the owner changed it or had said it before, so an archived product keeps following the archive', () => {
        const ticked = { ...purchaseSettingsSchema.parse(BLANK), notBought: true };
        const archived = { ...VIEW, notBought: true, notBoughtOwn: false };
        const owned = { ...VIEW, notBought: true, notBoughtOwn: true };

        expect(purchaseSettingsPayload(purchaseSettingsSchema.parse(BLANK), VIEW)).toEqual({});
        expect(purchaseSettingsPayload(ticked, VIEW)).toEqual({ notBought: true });
        expect(purchaseSettingsPayload(ticked, archived)).toEqual({});
        expect(purchaseSettingsPayload({ ...ticked, notBought: false }, owned)).toEqual({ notBought: false });
    });
});

describe('«На моём складе»', () => {
    it('takes whole units from 0 to 10 000 000 and removes the number when the box is blank', () => {
        expect(myStockPayload(myStockSchema.parse({ units: '30' }))).toEqual({ units: 30 });
        expect(myStockPayload(myStockSchema.parse({ units: '0' }))).toEqual({ units: 0 });
        expect(myStockPayload(myStockSchema.parse({ units: '' }))).toEqual({});
        expect(myStockSchema.safeParse({ units: '10000001' }).success).toBe(false);
        expect(myStockSchema.safeParse({ units: '2,5' }).success).toBe(false);
    });
});

describe('an entry of «Заказано у поставщика»', () => {
    it('needs units from 1 to 10 000 000 and a day, and leaves an empty note out', () => {
        const parsed = supplierOrderSchema.parse({ units: '144', expectedOn: '2026-12-17', note: '' });

        expect(supplierOrderPayload(parsed)).toEqual({ units: 144, expectedOn: '2026-12-17' });
        expect(supplierOrderPayload({ ...parsed, note: 'Счёт 14' })).toEqual({
            units: 144,
            expectedOn: '2026-12-17',
            note: 'Счёт 14'
        });
        expect(supplierOrderSchema.safeParse({ units: '', expectedOn: '2026-12-17', note: '' }).success).toBe(false);
        expect(supplierOrderSchema.safeParse({ units: '0', expectedOn: '2026-12-17', note: '' }).success).toBe(false);
        expect(supplierOrderSchema.safeParse({ units: '5', expectedOn: '17.12.2026', note: '' }).success).toBe(false);
    });
});

/** What the address of «Закупка» holds: the state, the supplier and the search. */
describe('the filter of «Закупка»', () => {
    it('reads the state, the supplier and the search from the address, trimmed', async () => {
        const filter = await readPurchaseFilter(new URL('http://x/purchase?state=due&supplier=%20Север%20&q=DRESS'));

        expect(filter).toEqual({ state: 'due', supplier: 'Север', q: 'DRESS' });
    });

    it('is empty for an address with no filter, which is the list of every state but «Не закупаю»', async () => {
        expect(await readPurchaseFilter(new URL('http://x/purchase'))).toEqual({ state: '', supplier: '', q: '' });
    });

    it('shows the whole list for a state that does not exist, and for a search that is too long', async () => {
        expect(await readPurchaseFilter(new URL('http://x/purchase?state=lost&q=DRESS'))).toEqual({
            state: '',
            supplier: '',
            q: ''
        });
        expect(await readPurchaseFilter(new URL(`http://x/purchase?q=${'a'.repeat(101)}`))).toEqual({
            state: '',
            supplier: '',
            q: ''
        });
    });

    it('refuses a supplier longer than a supplier’s name can be', () => {
        expect(purchaseFilterSchema.safeParse({ state: '', supplier: 'я'.repeat(201), q: '' }).success).toBe(false);
        expect(purchaseFilterSchema.safeParse({ state: '', supplier: 'я'.repeat(200), q: '' }).success).toBe(true);
    });
});
