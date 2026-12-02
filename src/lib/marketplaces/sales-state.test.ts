import { describe, expect, it } from 'vitest';
import { accountOf, salesReadingOf, SECOND_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { historyMonthOf, salesCategoriesLacked, salesStateOf } from './sales-state';

/** Whether wyo reads an account's sales and returns, from what its card already knows: the kind of key and the categories it lacks. */
describe('salesStateOf', () => {
    it.each([
        ['an account with every access', {}, 'read'],
        ['a key lacking only categories sales do not need', { missingCategories: ['content', 'analytics'] }, 'read'],
        ['a key lacking the category of the sales list', { missingCategories: ['statistics', 'content'] }, 'partial'],
        [
            'a key without access to the lists of postings and of returns',
            { marketplace: SECOND_MARKETPLACE_CODE, missingCategories: ['sales_fbs', 'returns'] },
            'partial'
        ],
        ['a test key of a marketplace that has no test mode for sales', { test: true }, 'none'],
        [
            'a test key of a marketplace whose test mode has sales',
            { test: true, marketplace: SECOND_MARKETPLACE_CODE },
            'read'
        ]
    ])('says %s is «%s»', (_case, change, expected) => {
        expect(salesStateOf(accountOf(change))).toBe(expected);
    });
});

describe('salesStateOf with the account’s own reading of its sales', () => {
    it.each([
        ['an account that reads no sales', { reads: false, read: false }, {}, 'none'],
        ['an account whose sales were not read yet', { read: false }, {}, 'notRead'],
        [
            'an account whose history is still being read',
            { historyDone: false, historyReadBackTo: '2026-05-10T12:00:00' },
            {},
            'history'
        ],
        ['an account whose history is read', {}, {}, 'read'],
        [
            'an account whose history the marketplace stopped, which still reads the new sales',
            { historyDone: false, historyStoppedText: 'too old', historyReadBackTo: '2026-05-10T12:00:00' },
            {},
            'read'
        ],
        [
            'an account whose key lacks a category of sales, though the reading says it reads',
            {},
            { missingCategories: ['statistics'] },
            'partial'
        ]
    ])('says %s is «%s»', (_case, reading, change, expected) => {
        const account = accountOf({ ...change, sales: salesReadingOf(reading) });

        expect(salesStateOf(account)).toBe(expected);
    });
});

describe('historyMonthOf', () => {
    it('names the month the history has been read back to, in the genitive, with its year', () => {
        expect(historyMonthOf('2026-05-10T12:00:00', 'ru')).toEqual({ month: 'мая', year: '2026' });
        expect(historyMonthOf('2025-12-01T12:00:00', 'ru')).toEqual({ month: 'декабря', year: '2025' });
    });
});

describe('salesCategoriesLacked', () => {
    it('lists the categories of sales the key lacks, in its order, and none of the other categories it lacks', () => {
        expect(salesCategoriesLacked(accountOf({ missingCategories: ['content', 'statistics'] }))).toEqual([
            'statistics'
        ]);
        expect(salesCategoriesLacked(accountOf({ missingCategories: ['returns', 'product', 'sales_fbs'] }))).toEqual([
            'returns',
            'sales_fbs'
        ]);
        expect(salesCategoriesLacked(accountOf({ missingCategories: ['content'] }))).toEqual([]);
    });
});
