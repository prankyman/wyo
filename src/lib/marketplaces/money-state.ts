import type { TAccount } from '$lib/components/marketplaces/types';
import { categoriesLacked } from './key-categories';

/**
 * The categories and levels of access of a key without which wyo does not read all the money documents of an account (the
 * missing categories the wyo server lists in `Account.missingCategories`): the category of the financial reports (`finance`),
 * the access to the accruals (`accruals`) and the access to the balance (`balance`). Each has its sentence in the family
 * `marketplace.<code>.note.missing.<category>` that says in the marketplace's own words what is hidden and how to get it.
 */
const MONEY_CATEGORIES: readonly string[] = ['finance', 'accruals', 'balance'];

/**
 * `read` — wyo reads the money documents; `partial` — it reads them without something the key lacks; `none` — it reads none;
 * `notRead` — it reads them but nothing was read yet; `history` — the documents of past months are still being read.
 */
export type TMoneyState = 'read' | 'partial' | 'none' | 'notRead' | 'history';

/**
 * What the account's card says in its line «Финансовые отчёты». The account's own reading of its money documents
 * (`Account.money`) says whether it reads them at all, whether anything was read yet and how many documents of the history are
 * left; a key that lacks a category of them reads them partly. A history the marketplace refused to give (`historyStoppedText`)
 * leaves the new documents read as usual, so it is `read` here and the card says the refusal in a note of its own. An answer
 * with no reading is `notRead`.
 */
export function moneyStateOf(account: TAccount): TMoneyState {
    const reading = account.money;
    if (reading !== undefined && !reading.reads) return 'none';
    if (moneyCategoriesLacked(account).length > 0) return 'partial';
    if (reading === undefined || reading.readAt === undefined) return 'notRead';
    if (!reading.historyDone && reading.historyStoppedText === undefined && reading.historyBegun) return 'history';
    return 'read';
}

/** The categories of money documents the account's key lacks (`MONEY_CATEGORIES`), in the order the wyo server lists them. */
export function moneyCategoriesLacked(account: Pick<TAccount, 'missingCategories'>): string[] {
    return categoriesLacked(account, MONEY_CATEGORIES);
}
