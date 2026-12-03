import { describe, expect, it } from 'vitest';
import { FOLD_FROM, FOLD_TO, foldSearchText } from './search-fold';

describe('foldSearchText', () => {
    it.each([
        // Russian ё — the case this exists for. Both spellings must land on the same text.
        ['Шлёпанцы', 'шлепанцы'],
        ['Шлепанцы', 'шлепанцы'],
        ['Наволочка «Лён»', 'наволочка «лен»'],
        // Latin accents, for en/es/fr
        ['Café RÉSUMÉ', 'cafe resume'],
        ['Año NIÑO', 'ano nino'],
        ['Ångström', 'angstrom'],
        // 1:many expansions, which cannot go through the 1:1 map
        ['cœur', 'coeur'],
        ['Œuvre', 'oeuvre'],
        ['Straße', 'strasse'],
        ['ĲSSEL', 'ijssel'],
        ['Præsten', 'praesten'],
        ['', '']
    ])('folds %j to %j', (input, expected) => {
        expect(foldSearchText(input)).toBe(expected);
    });

    it('leaves Cyrillic letters that only look accented alone, so «мой» never matches «мои»', () => {
        expect(foldSearchText('Мой ЙОД')).toBe('мой йод');
        expect(foldSearchText('Київ')).toBe('київ');
        expect(foldSearchText('Ўзвышша')).toBe('ўзвышша');
        expect(foldSearchText('Ґанок')).toBe('ґанок');
    });

    it('normalizes decomposed input first, so a combining diaeresis folds like a real \u0451', () => {
        // 'е' + U+0308 COMBINING DIAERESIS — what a paste out of some editors produces.
        // Written as an escape so no editor or formatter can silently normalize it away.
        const decomposed = '\u0435\u0308\u043b\u043a\u0430';
        expect(decomposed).not.toBe('\u0451\u043b\u043a\u0430');
        expect(foldSearchText(decomposed)).toBe('\u0435\u043b\u043a\u0430');
    });

    it('is idempotent, so folding already-folded text is safe', () => {
        const once = foldSearchText('Чёрные Челси');
        expect(foldSearchText(once)).toBe(once);
    });
});

describe('the 1:1 fold map', () => {
    it('stays index-aligned and duplicate-free', () => {
        const from = [...FOLD_FROM];
        const to = [...FOLD_TO];

        expect(from).toHaveLength(to.length);
        expect(new Set(from).size).toBe(from.length);
        expect(from.every((char) => char === char.toLowerCase())).toBe(true);
    });
});
