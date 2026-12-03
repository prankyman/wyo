import { describe, expect, it } from 'vitest';
import { filterComboboxItems } from './combobox-filter';
import type { IComboboxItem } from './types';

const items: IComboboxItem[] = [
    { value: 'a', label: 'Меринос', sublabel: 'Шерсть' },
    { value: 'b', label: 'Альпака', sublabel: 'Шерсть' },
    { value: 'c', label: 'Телячья кожа', sublabel: 'Кожа' },
    { value: 'd', label: 'Лён' },
    { value: 'e', label: 'Чёрные челси', sublabel: 'Обувь' },
    { value: 'f', label: 'Café Crème', sublabel: 'Naïve' }
];

describe('filterComboboxItems', () => {
    it('returns every item for an empty query', () => {
        expect(filterComboboxItems(items, '')).toHaveLength(6);
    });

    it('returns every item for a whitespace-only query', () => {
        expect(filterComboboxItems(items, '   ')).toHaveLength(6);
    });

    it('matches on the label as a substring', () => {
        expect(filterComboboxItems(items, 'ринос').map((i) => i.value)).toEqual(['a']);
    });

    it('matches on the sublabel, so a whole group comes back at once', () => {
        expect(filterComboboxItems(items, 'Шерсть').map((i) => i.value)).toEqual(['a', 'b']);
    });

    it('is case-insensitive on both label and sublabel', () => {
        expect(filterComboboxItems(items, 'МЕРИНОС').map((i) => i.value)).toEqual(['a']);
        expect(filterComboboxItems(items, 'кОжА').map((i) => i.value)).toEqual(['c']);
    });

    it('tolerates an item with no sublabel', () => {
        expect(filterComboboxItems(items, 'лён').map((i) => i.value)).toEqual(['d']);
    });

    it('returns an empty list when nothing matches', () => {
        expect(filterComboboxItems(items, 'zzzznope')).toEqual([]);
    });

    it('never returns the caller its own array, so a consumer cannot mutate the source', () => {
        expect(filterComboboxItems(items, '')).not.toBe(items);
    });
    it.each([
        ['шлепанцы typed without the ё', 'чернЫе челси', 'e'],
        ['ё typed where the label has е', 'Лён', 'd'],
        ['е typed where the label has ё', 'лен', 'd'],
        ['Latin accents dropped by the user', 'cafe creme', 'f'],
        ['Latin accents typed in full', 'Café Crème', 'f'],
        ['a diaeresis the label spells differently', 'naive', 'f']
    ])('folds accents and ё so %s still matches', (_label, query, expected) => {
        expect(filterComboboxItems(items, query).map((i) => i.value)).toEqual([expected]);
    });

    it('matches the typed words in any order, which plain substring matching could not', () => {
        expect(filterComboboxItems(items, 'челси чёрные').map((i) => i.value)).toEqual(['e']);
        expect(filterComboboxItems(items, 'чёрные челси').map((i) => i.value)).toEqual(['e']);
        // a word from the label and a word from the sublabel together
        expect(filterComboboxItems(items, 'обувь челси').map((i) => i.value)).toEqual(['e']);
    });

    it('still requires every typed word to be present, so word-order matching is not fuzzy', () => {
        expect(filterComboboxItems(items, 'челси синие')).toEqual([]);
    });

    it('searches the keywords of an item as well, which are never drawn: a zone is found by its name as the list writes it', () => {
        const zones: IComboboxItem[] = [
            { value: 'Europe/Berlin', label: 'Германия (UTC+1)', keywords: 'Europe/Berlin' },
            { value: 'Asia/Vladivostok', label: 'Владивосток (UTC+10)', keywords: 'Asia/Vladivostok' }
        ];

        expect(filterComboboxItems(zones, 'BERLIN').map((i) => i.value)).toEqual(['Europe/Berlin']);
        expect(filterComboboxItems(zones, 'europe/ber').map((i) => i.value)).toEqual(['Europe/Berlin']);
        expect(filterComboboxItems(zones, 'владивосток asia').map((i) => i.value)).toEqual(['Asia/Vladivostok']);
        expect(filterComboboxItems(zones, 'германия')).toHaveLength(1);
    });
});
