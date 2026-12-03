/**
 * Search-text folding: the one rule every search of the interface compares through.
 *
 * The problem it solves: to a computer `ё` and `е` are different letters, so searching «Шлепанцы» never finds «Шлёпанцы»
 * even though Russians write the word both ways. The same gap hits Latin letters: `cafe` and `café`, `ano` and `año`.
 *
 * Folding is applied to BOTH sides of every comparison: the text the person typed, and the text being searched.
 *
 * WHAT IS FOLDED, AND WHY THAT LINE IS WHERE IT IS
 *
 * `ё` becomes `е` because writers routinely spell `ё` as `е` themselves, so the two spellings denote the same word.
 *
 * Cyrillic `й`, `і`, `ї`, `ў`, `ґ` are NOT folded. They look like accented vowels but are distinct letters that no writer
 * substitutes: folding `й` to `и` would make «мой» match «мои», inventing an ambiguity the language does not have.
 *
 * Latin accents ARE folded, `ñ` and `ç` included. In a search box a false positive costs the person one extra row to skim,
 * while a false negative costs them the result entirely, and people type accents inconsistently, especially on a phone.
 */

/**
 * The 1:1 character map. Source and target MUST have the same number of characters and stay index-aligned; a test guards it.
 */
export const FOLD_FROM = 'ёàáâãäåāăąçćĉċčďđèéêëēĕėęěĝğġģĥħìíîïĩīĭįıĵķĺļľłñńņňòóôõöøōŏőŕŗřśŝşšșţťŧțùúûüũūŭůűųŵýÿŷźżž';
export const FOLD_TO = 'еaaaaaaaaacccccddeeeeeeeeegggghhiiiiiiiiijkllllnnnnooooooooorrrsssssttttuuuuuuuuuuwyyyzzz';

/**
 * Characters that fold to more than one character, so they cannot go through the 1:1 map.
 * Applied before it, in this order.
 */
export const FOLD_EXPANSIONS: ReadonlyArray<readonly [string, string]> = [
    ['ß', 'ss'],
    ['æ', 'ae'],
    ['œ', 'oe'],
    ['ĳ', 'ij']
];

const FOLD_MAP = new Map<string, string>([...FOLD_FROM].map((char, index) => [char, [...FOLD_TO][index]]));

/**
 * Folds text for comparison: NFC-normalize → lowercase → expansions → 1:1 map.
 *
 * Nothing else: no trimming, no whitespace collapsing.
 *
 * NFC comes first so text carrying a combining diaeresis (`е` + U+0308, which is what a paste
 * from some editors produces) becomes the single codepoint `ё` before the map looks for it.
 *
 * `Шлёпанцы` → `шлепанцы`, `Café` → `cafe`, `Año` → `ano`, `cœur` → `coeur`, `Мой` → `мой`
 */
export function foldSearchText(value: string): string {
    let folded = value.normalize('NFC').toLowerCase();

    for (const [from, to] of FOLD_EXPANSIONS) {
        folded = folded.replaceAll(from, to);
    }

    let result = '';
    for (const char of folded) {
        result += FOLD_MAP.get(char) ?? char;
    }
    return result;
}
