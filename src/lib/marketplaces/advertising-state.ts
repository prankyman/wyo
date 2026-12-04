import type { TAccount } from '$lib/components/marketplaces/types';
import { messages } from '$lib/i18n/messages';
import type { TLocale } from '$lib/i18n/types';
import { categoriesLacked } from './key-categories';

/**
 * `read` — wyo reads the advertising; `lacks` — the key lacks the category without which it reads none; `none` — it reads none
 * apart from the money documents; `needsKey` — it waits for the account's second key; `notRead` — it reads it but nothing was
 * read yet; `history` — the days of the past months are still being read; `noneAtAll` — it reads none, and the money documents, where the other marketplaces' advertising
 * costs are, are not read either.
 */
export type TAdvertisingState = 'read' | 'lacks' | 'none' | 'noneAtAll' | 'needsKey' | 'notRead' | 'history';

/**
 * What the account's card says in its line «Реклама». The account's own reading of its advertising (`Account.advertising`) says
 * whether it reads any, whether it waits for the second key, whether anything was read yet and whether the history of the past
 * months is still being read; a key that lacks the category of the promotion reads none. A history the marketplace refused to
 * give (`historyStoppedText`) leaves the new days read as usual, so it is `read` here and the card says the refusal in a note of
 * its own. An advertising that is not read where the money documents are not read either is `noneAtAll`: there are no financial
 * reports to take its costs from. An answer with no reading says nothing: `null`, and the card draws no line.
 */
export function advertisingStateOf(account: TAccount): TAdvertisingState | null {
    const reading = account.advertising;
    if (reading === undefined) return null;
    if (!reading.reads) return account.money?.reads === false ? 'noneAtAll' : 'none';
    if (reading.needsSecondKey) return 'needsKey';
    if (advertisingCategoriesLacked(account).length > 0) return 'lacks';
    if (reading.readAt === undefined) return 'notRead';
    if (!reading.historyDone && reading.historyStoppedText === undefined && reading.historyBegun) return 'history';
    return 'read';
}

/**
 * The categories of the account's key without which wyo reads none of its advertising and which the key lacks, in the order the
 * wyo server lists them. The wyo server names the categories the marketplace's advertising needs (`AdvertisingReading.categories`,
 * Plan 13): for one marketplace its category of the promotion, for another its financial level. Each has its sentence
 * in the family `marketplace.<code>.note.missing.<category>` that says in the marketplace's own words what is hidden and how to get
 * it. An account whose answer carries no reading of its advertising lacks none.
 */
export function advertisingCategoriesLacked(account: Pick<TAccount, 'missingCategories' | 'advertising'>): string[] {
    return categoriesLacked(account, account.advertising?.categories ?? []);
}

/**
 * The keys of the texts a marketplace wrote of its advertising (`marketplace.<code>.advertising.<name>`), in the order the file
 * lists them: what its card's line «Реклама» adds to the general words in its «?». A marketplace that wrote none has none.
 */
export function advertisingHelpKeys(code: string, lang: TLocale): string[] {
    const family = `marketplace.${code}.advertising.`;
    return Object.keys(messages[lang] ?? {}).filter((key) => key.startsWith(family));
}
