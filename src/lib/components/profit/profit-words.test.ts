import { describe, expect, it } from 'vitest';
import {
    MARKETPLACE_CODE,
    SECOND_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { saleOf, profitProductOf, costProductOf } from '$test/support/profit';
import { stockProductOf } from '$test/support/stock';
import {
    chargeWords,
    costProductLine,
    dayMonthText,
    listText,
    profitCountedKey,
    profitProductLines,
    rublesText,
    saleProductLine,
    saleStage
} from './profit-words';

const spaced = (text: string) => text.replace(/\s/g, ' ');

describe('chargeWords', () => {
    it('words a charge the marketplace names by a code with the name that opens the marketplace’s own explanation, and the whole explanation as its «?»', () => {
        const words = chargeWords('FEE', [THIRD_MARKETPLACE_CODE], 'ru');

        expect(words.label).toBe('Размещение товара на Маркете');
        expect(words.help).toContain(`плата, которую ${THIRD_MARKETPLACE_NAME} удерживает`);
    });

    it('looks for the kind in the texts of every marketplace given, so the business card words a kind of any of them', () => {
        expect(
            chargeWords('AGENCY', [MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE], 'ru').label
        ).toBe('Приём платежа покупателя');
    });

    it('words a numbered kind with the marketplace’s own name and description when the wyo server gave them, before any text of wyo', () => {
        const names = [
            {
                marketplace: SECOND_MARKETPLACE_CODE,
                number: '42',
                name: 'Логистика',
                description: 'Плата за доставку.'
            },
            { marketplace: THIRD_MARKETPLACE_CODE, number: '42', name: 'Чужое имя', description: 'Не то.' }
        ];

        expect(chargeWords('42', [SECOND_MARKETPLACE_CODE], 'ru', names)).toEqual({
            label: 'Логистика',
            help: 'Плата за доставку.'
        });
        expect(chargeWords('43', [SECOND_MARKETPLACE_CODE], 'ru', names).label).toBe('43');
    });

    it('words a kind of the wyo server’s own — the billed spend of an advertising account — with its own text', () => {
        const words = chargeWords('advertising_account', [SECOND_MARKETPLACE_CODE], 'ru');

        expect(words.label).toBe('Списания рекламного кабинета');
        expect(words.help).toContain('вычитает из прибыли здесь — один раз');
    });

    it('shows a kind no text knows as the marketplace wrote it, with the general explanation', () => {
        const words = chargeWords('Комиссия', [SECOND_MARKETPLACE_CODE], 'ru');

        expect(words.label).toBe('Комиссия');
        expect(words.help).toContain('wyo показывает удержание таким, как назвал его маркетплейс');
    });
});

describe('profitCountedKey', () => {
    it('is the key of what a marketplace’s quick reading counts, under the marketplace’s own family of texts', () => {
        expect(profitCountedKey(MARKETPLACE_CODE)).toBe(`marketplace.${MARKETPLACE_CODE}.profit.counted`);
    });
});

describe('rublesText', () => {
    it.each([
        [30000, '300 ₽'],
        [32050, '320,50 ₽'],
        [5, '0,05 ₽'],
        [123456700, '1 234 567 ₽']
    ])('writes %i kopecks as %s: whole roubles without kopecks, the others with them', (kopecks, text) => {
        expect(spaced(rublesText(kopecks, 'ru'))).toBe(text);
    });
});

describe('the product lines', () => {
    it('reads a matched product as its marketplace products, one line each, with the seller’s article', () => {
        const lines = profitProductLines(
            profitProductOf({ products: [stockProductOf(), stockProductOf({ number: '12', article: 'DRESS-BLUE' })] })
        );

        expect(lines.map((line) => line.article)).toEqual(['DRESS-RED-42', 'DRESS-BLUE']);
        expect(lines[0].barcodes).toEqual(['2040000000017']);
    });

    it('reads a product only a record names, which no catalogue holds, from the product itself', () => {
        const lines = profitProductLines(
            profitProductOf({
                products: [],
                product: costProductOf({ article: 'HAT', name: 'Шапка', barcodes: ['4600000000001'] })
            })
        );

        expect(lines).toEqual([
            { productId: 'b:2040000000017', article: 'HAT', name: 'Шапка', barcodes: ['4600000000001'], quantity: 1 }
        ]);
        expect(costProductLine(costProductOf({ article: '', name: '', barcodes: [] }))).toMatchObject({
            article: undefined,
            name: undefined,
            barcodes: []
        });
    });

    it('reads a sale as its product with the units sold', () => {
        expect(saleProductLine(saleOf({ units: 3, size: '' }))).toEqual({
            productId: 'b:2040000000017',
            article: 'DRESS-RED-42',
            name: 'Платье красное',
            size: undefined,
            barcodes: ['2040000000017'],
            quantity: 3
        });
        expect(saleProductLine(saleOf({ barcode: '' })).barcodes).toEqual([]);
    });
});

describe('saleStage', () => {
    it.each([
        ['a row of a money document whose meaning is not documented', { rowKind: 'Прочее', waiting: true }, 'rowKind'],
        ['a record the marketplace has not named a payout for', { waiting: true }, 'waiting'],
        ['a record a money document made final', { final: true }, 'final'],
        ['a record only the quick list has given', {}, 'preliminary']
    ])('says the stage of %s', (_case, change, stage) => {
        expect(saleStage(saleOf(change))).toBe(stage);
    });
});

describe('dayMonthText', () => {
    it('writes a day of this year as the day and the month in full, and a day of another year with its year', () => {
        const now = new Date('2026-12-04T12:00:00');

        expect(dayMonthText('2026-11-20', 'ru', now)).toBe('20 ноября');
        expect(dayMonthText('2026-01-03', 'ru', now)).toBe('3 января');
        expect(dayMonthText('2025-11-20', 'ru', now)).toBe('20 ноября 2025 г.');
    });
});

describe('listText', () => {
    it('joins one, two and three names the way a sentence does: «a», «a и b», «a, b и c»', () => {
        expect(listText(['300 ₽'], 'ru')).toBe('300 ₽');
        expect(listText(['300 ₽', '320 ₽'], 'ru')).toBe('300 ₽ и 320 ₽');
        expect(listText(['300 ₽', '310 ₽', '320 ₽'], 'ru')).toBe('300 ₽, 310 ₽ и 320 ₽');
        expect(listText([], 'ru')).toBe('');
    });
});
