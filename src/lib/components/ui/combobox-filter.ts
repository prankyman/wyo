import { foldSearchText } from '$lib/utils/search-fold';
import type { IComboboxItem } from './types';

/**
 * The one substring filter the `Combobox` uses, so this function is where a picker's search behaviour is decided.
 *
 * Matching is **accent- and `ё`-insensitive** via `foldSearchText`, so «Шлепанцы» finds «Шлёпанцы».
 *
 * Matching is also **word-order independent**: every whitespace-separated word must appear somewhere in the option, but in any
 * order. Typing «время москва» finds «Москва (UTC+3)» and «москва время» alike. A one-word query is a plain substring match.
 *
 * The sublabel and the keywords are searched with the label, so typing a group's name returns the whole group, and an item is
 * found by words that are never drawn.
 *
 * Deliberately NOT fuzzy: every result contains what the person typed, a contract they can hold in their head.
 */
export function filterComboboxItems(items: readonly IComboboxItem[], query: string): IComboboxItem[] {
    const words = foldSearchText(query).split(/\s+/).filter(Boolean);
    if (words.length === 0) return [...items];

    return items.filter((item) => {
        const haystack = foldSearchText(`${item.label} ${item.sublabel ?? ''} ${item.keywords ?? ''}`);
        return words.every((word) => haystack.includes(word));
    });
}
