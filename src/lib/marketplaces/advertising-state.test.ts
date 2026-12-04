import { describe, expect, it } from 'vitest';
import { accountOf, moneyReadingOf, MARKETPLACE_CODE } from '$test/support/marketplaces';
import { advertisingReadingOf } from '$test/support/profit';
import { advertisingCategoriesLacked, advertisingHelpKeys, advertisingStateOf } from './advertising-state';

/** Whether wyo reads an account's advertising, and how far it has come. */
describe('advertisingStateOf', () => {
    it.each([
        ['an account that reads no advertising', { reads: false }, {}, 'none'],
        ['an account that waits for its second key', { needsSecondKey: true }, {}, 'needsKey'],
        ['an account whose key lacks the category of the promotion', {}, { missingCategories: ['promotion'] }, 'lacks'],
        [
            'an account whose advertising needs the financial level its key lacks',
            { categories: ['finance'] },
            { missingCategories: ['finance'] },
            'lacks'
        ],
        [
            'an account whose key lacks a category its advertising does not need',
            { categories: ['finance'], historyBegun: true, historyDone: true },
            { missingCategories: ['promotion'] },
            'read'
        ],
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

    it.each([
        ['money documents are not read either', 'noneAtAll', { reads: false }],
        ['money documents are read', 'none', { reads: true }]
    ])('says an account that reads no advertising, whose %s, is «%s»', (_case, expected, money) => {
        const account = accountOf({
            advertising: advertisingReadingOf({ reads: false }),
            money: moneyReadingOf(money)
        });

        expect(advertisingStateOf(account)).toBe(expected);
    });

    it('keeps «none» for an account that reads no advertising and whose answer carries no reading of its money', () => {
        expect(advertisingStateOf(accountOf({ advertising: advertisingReadingOf({ reads: false }) }))).toBe('none');
    });

    it('says nothing of an account whose answer carries no reading of its advertising', () => {
        expect(advertisingStateOf(accountOf())).toBeNull();
    });
});

describe('advertisingCategoriesLacked', () => {
    it('names the categories the account’s advertising needs and the key lacks, and nothing when the key has them', () => {
        const advertising = advertisingReadingOf();
        expect(
            advertisingCategoriesLacked(accountOf({ missingCategories: ['finance', 'promotion'], advertising }))
        ).toEqual(['promotion']);
        expect(advertisingCategoriesLacked(accountOf({ missingCategories: ['finance'], advertising }))).toEqual([]);
        expect(
            advertisingCategoriesLacked(
                accountOf({
                    missingCategories: ['finance', 'promotion'],
                    advertising: advertisingReadingOf({ categories: ['finance'] })
                })
            )
        ).toEqual(['finance']);
    });

    it('names nothing for an account whose answer carries no reading of its advertising', () => {
        expect(advertisingCategoriesLacked(accountOf({ missingCategories: ['promotion'] }))).toEqual([]);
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
