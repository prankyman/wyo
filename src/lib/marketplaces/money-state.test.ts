import { describe, expect, it } from 'vitest';
import { accountOf, moneyReadingOf, SECOND_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { moneyCategoriesLacked, moneyStateOf } from './money-state';

/** Whether wyo reads an account's money documents (the marketplace's financial reports), and how far it has come. */
describe('moneyStateOf', () => {
    it.each([
        ['an account that reads no money documents', { reads: false, readAt: undefined }, {}, 'none'],
        ['an account whose key lacks the category of the reports', {}, { missingCategories: ['finance'] }, 'partial'],
        [
            'an account whose key lacks the access to a marketplace’s accruals',
            {},
            { marketplace: SECOND_MARKETPLACE_CODE, missingCategories: ['accruals'] },
            'partial'
        ],
        ['an account whose documents were not read yet', { readAt: undefined, historyBegun: false }, {}, 'notRead'],
        ['an account whose history is still being read', { historyDone: false, historyLeft: 7 }, {}, 'history'],
        [
            'an account whose history the marketplace stopped, which still reads the new documents',
            { historyDone: false, historyLeft: 7, historyStoppedText: 'too old' },
            {},
            'read'
        ],
        ['an account whose documents and history are read', {}, {}, 'read']
    ])('says %s is «%s»', (_case, reading, change, expected) => {
        expect(moneyStateOf(accountOf({ ...change, money: moneyReadingOf(reading) }))).toBe(expected);
    });

    it('says «notRead» of an account whose answer carries no reading of its money documents', () => {
        expect(moneyStateOf(accountOf())).toBe('notRead');
    });
});

describe('moneyCategoriesLacked', () => {
    it('lists the categories and access levels of the money documents the key lacks, in the wyo server’s order, and none of the others', () => {
        expect(moneyCategoriesLacked(accountOf({ missingCategories: ['content', 'finance', 'statistics'] }))).toEqual([
            'finance'
        ]);
        expect(moneyCategoriesLacked(accountOf({ missingCategories: ['balance', 'product', 'accruals'] }))).toEqual([
            'balance',
            'accruals'
        ]);
        expect(moneyCategoriesLacked(accountOf({ missingCategories: ['content'] }))).toEqual([]);
    });
});
