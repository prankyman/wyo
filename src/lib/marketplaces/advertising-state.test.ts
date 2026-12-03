import { describe, expect, it } from 'vitest';
import { accountOf, MARKETPLACE_CODE } from '$test/support/marketplaces';
import { advertisingReadingOf } from '$test/support/profit';
import { advertisingCategoriesLacked, advertisingHelpKeys, advertisingStateOf } from './advertising-state';

/** Whether wyo reads an account's advertising, and how far it has come. */
describe('advertisingStateOf', () => {
    it.each([
        ['an account that reads no advertising', { reads: false }, {}, 'none'],
        ['an account that waits for its second key', { needsSecondKey: true }, {}, 'needsKey'],
        ['an account whose key lacks the category of the promotion', {}, { missingCategories: ['promotion'] }, 'lacks'],
        ['an account whose advertising was not read yet', { readAt: undefined, historyBegun: false }, {}, 'notRead'],
        ['an account whose history is still being read', { historyBegun: true, historyDone: false }, {}, 'history'],
        [
            'an account whose history the marketplace stopped, which still reads the new days',
            {
                historyBegun: true,
                historyDone: false,
                historyStoppedCode: 'advertising.too_old',
                historyStoppedText: 'x'
            },
            {},
            'read'
        ],
        ['an account whose advertising and history are read', { historyBegun: true, historyDone: true }, {}, 'read']
    ])('says %s is «%s»', (_case, reading, change, expected) => {
        expect(advertisingStateOf(accountOf({ ...change, advertising: advertisingReadingOf(reading) }))).toBe(expected);
    });

    it('says nothing of an account whose answer carries no reading of its advertising', () => {
        expect(advertisingStateOf(accountOf())).toBeNull();
    });
});

describe('advertisingCategoriesLacked', () => {
    it('names the category of advertising the key lacks, and nothing when the key has it', () => {
        expect(advertisingCategoriesLacked(accountOf({ missingCategories: ['finance', 'promotion'] }))).toEqual([
            'promotion'
        ]);
        expect(advertisingCategoriesLacked(accountOf({ missingCategories: ['finance'] }))).toEqual([]);
    });
});

/** The helps a marketplace writes of its advertising, which the card's «Реклама» line carries in its «?». */
describe('advertisingHelpKeys', () => {
    it('lists the texts of the marketplace’s own family, in the order they are written, and none of another marketplace', () => {
        expect(advertisingHelpKeys(MARKETPLACE_CODE, 'ru')).toEqual([
            'marketplace.wildberries.advertising.mediaNotCounted',
            'marketplace.wildberries.advertising.bonusesAndCashback'
        ]);
        expect(advertisingHelpKeys('nobody', 'ru')).toEqual([]);
    });
});
