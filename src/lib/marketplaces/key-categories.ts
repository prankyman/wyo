import type { TAccount } from '$lib/components/marketplaces/types';

/**
 * The categories of `categories` the account's key lacks (`Account.missingCategories`), in the order the wyo server lists them:
 * the one filter behind what the key lacks for the sales, the money documents and the advertising.
 */
export function categoriesLacked(
    account: Pick<TAccount, 'missingCategories'>,
    categories: readonly string[]
): string[] {
    return account.missingCategories.filter((category) => categories.includes(category));
}
