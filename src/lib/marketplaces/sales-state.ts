import type { TAccount } from '$lib/components/marketplaces/types';
import { getLocale } from '$lib/i18n/i18n';
import type { TLocale } from '$lib/i18n/types';
import { accountTextKey } from './refusals';
import { categoriesLacked } from './key-categories';

/**
 * The categories and levels of access of a key without which wyo does not read all the sales and returns of an account
 * (the missing categories the wyo server lists in `Account.missingCategories`). Each has its sentence in the family
 * `marketplace.<code>.note.missing.<category>` that says in the marketplace's own words what is hidden and how to get it.
 */
const SALES_CATEGORIES: readonly string[] = ['statistics', 'sales_fbs', 'returns'];

/**
 * `read` — wyo reads sales and returns; `partial` — it reads them without something the key lacks; `none` — it reads none;
 * `notRead` — it reads them but nothing was read yet; `history` — the past months are still being read.
 */
export type TSalesState = 'read' | 'partial' | 'none' | 'notRead' | 'history';

/**
 * What the account's card says in its line «Продажи». The account's own reading of its sales (`Account.sales`) says whether it
 * reads sales at all, whether anything was read yet and how far the history has come; a key that lacks a category of sales reads
 * them partly. A history the marketplace refused to give (`historyStoppedText`) leaves the new sales read as usual, so it is
 * `read` here and the card says the refusal in a note of its own. An account whose answer carries no reading is worked out from
 * the kind of key and the categories it lacks: a test key of a marketplace that has a text `note.testNoSales` reads no sales,
 * because that marketplace has no test mode for them.
 */
export function salesStateOf(account: TAccount): TSalesState {
    const reading = account.sales;
    const none = reading
        ? !reading.reads
        : account.test && accountTextKey('note', 'testNoSales', account.marketplace) !== null;
    if (none) return 'none';
    if (salesCategoriesLacked(account).length > 0) return 'partial';
    if (reading === undefined) return 'read';
    if (!reading.read) return 'notRead';
    if (!reading.historyDone && reading.historyStoppedText === undefined && reading.historyReadBackTo !== undefined)
        return 'history';
    return 'read';
}

/**
 * The month a history has been read back to, as the genitive month and the year for a sentence («мая» and «2026» for «до мая
 * 2026 года»). The day is read as written in the date, at midday, so no time zone moves it to the next or the previous month.
 */
export function historyMonthOf(readBackTo: string, lang?: TLocale): { month: string; year: string } {
    const parts = new Intl.DateTimeFormat(getLocale(lang), {
        day: 'numeric',
        month: 'long',
        year: 'numeric'
    }).formatToParts(new Date(`${readBackTo.slice(0, 10)}T12:00:00`));
    const part = (type: string) => parts.find((candidate) => candidate.type === type)?.value ?? '';
    return { month: part('month'), year: part('year') };
}

/** The categories of sales the account's key lacks (`SALES_CATEGORIES`), in the order the wyo server lists them. */
export function salesCategoriesLacked(account: Pick<TAccount, 'missingCategories'>): string[] {
    return categoriesLacked(account, SALES_CATEGORIES);
}
