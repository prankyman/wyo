import { describe, expect, it } from 'vitest';
import { accountOf } from '$test/support/marketplaces';
import { categoriesLacked } from './key-categories';

describe('categoriesLacked', () => {
    it('keeps the categories of the list the key lacks, in the order the wyo server lists them, and none of any other list', () => {
        const account = accountOf({ missingCategories: ['returns', 'promotion', 'finance', 'statistics'] });

        expect(categoriesLacked(account, ['statistics', 'returns'])).toEqual(['returns', 'statistics']);
        expect(categoriesLacked(account, ['balance'])).toEqual([]);
    });
});
