import { describe, expect, it } from 'vitest';
import { MARKETPLACE_CODE } from '$test/support/marketplaces';
import { purchaseRowOf, salesOf } from '$test/support/purchase';
import {
    addDays,
    daysBetween,
    daysText,
    lastsText,
    moneyText,
    myStockIsOld,
    noSpeedText,
    onTheWayText,
    orderByText,
    overdueDays,
    purchaseProductLine,
    purchaseTone,
    speedOf,
    speedText,
    unitsText
} from './purchase-words';

/** The words of «Закупка»: every number is written the same way in the table, the details and the file. */
describe('the speed of sales', () => {
    it('is the units ordered less the cancelled ones over the counted days, with one place after the comma', () => {
        expect(speedOf(salesOf())).toBeCloseTo(3.333, 3);
        expect(speedText(salesOf(), 'ru')).toBe('3,3');
        expect(speedText(salesOf({ units: 54, counted: 27 }), 'ru')).toBe('2,0');
    });

    it('is a dash when wyo cannot count it, whatever the numbers say', () => {
        const empty = salesOf({ units: 0, ordered: 0, cancelled: 0, why: 'noSales' });

        expect(speedOf(empty)).toBeNull();
        expect(speedText(empty, 'ru')).toBe('—');
        expect(speedText(salesOf({ counted: 0, why: 'noStock' }), 'ru')).toBe('—');
    });

    it('says why it is empty, with the days of the period', () => {
        expect(noSpeedText(salesOf({ why: 'noSales' }), 'ru')).toBe(
            'За 30 дней не заказано ни одной единицы товара, которую не отменили: wyo не может посчитать скорость продаж и на сколько дней хватит товара.'
        );
        expect(noSpeedText(salesOf({ why: 'noStock' }), 'ru')).toContain('Все 30 дней товара не было в наличии');
        expect(noSpeedText(salesOf(), 'ru')).toBeNull();
    });
});

describe('the days a stock lasts', () => {
    it.each([
        [1, '1 день'],
        [3, '3 дня'],
        [12, '12 дней'],
        [21, '21 день'],
        [365, '365 дней'],
        [366, 'больше 365 дней'],
        [4000, 'больше 365 дней'],
        [undefined, '—']
    ])('writes %s as «%s»', (lasts, text) => {
        expect(lastsText(lasts, 'ru')).toBe(text);
    });

    it('writes a number of days with the right ending', () => {
        expect(daysText(22, 'ru')).toBe('22 дня');
    });
});

describe('the day to order by', () => {
    it('is «сегодня» on the day itself and when it is past, the day written out later, a dash without a day', () => {
        expect(orderByText('2026-12-03', '2026-12-03', 'ru')).toBe('сегодня');
        expect(orderByText('2026-12-01', '2026-12-03', 'ru')).toBe('сегодня');
        expect(orderByText('2026-12-09', '2026-12-03', 'ru')).toBe('09 дек. 2026 г.');
        expect(orderByText(undefined, '2026-12-03', 'ru')).toBe('—');
    });
});

describe('days on the calendar', () => {
    it('adds days across a month and a year, and counts the days between two days', () => {
        expect(addDays('2026-12-03', 14)).toBe('2026-12-17');
        expect(addDays('2026-12-30', 3)).toBe('2027-01-02');
        expect(addDays('2026-03-01', -1)).toBe('2026-02-28');
        expect(daysBetween('2026-12-01', '2026-12-04')).toBe(3);
        expect(daysBetween('2026-12-04', '2026-12-01')).toBe(-3);
    });

    it('counts a day as late only after the expected day has passed', () => {
        expect(overdueDays('2026-11-30', '2026-12-03')).toBe(3);
        expect(overdueDays('2026-12-03', '2026-12-03')).toBe(0);
        expect(overdueDays('2026-12-10', '2026-12-03')).toBe(0);
    });
});

describe('numbers and tones', () => {
    it('writes units with the digits grouped, and nothing where there is no number', () => {
        expect(unitsText(1234, 'ru').replace(/\s/g, ' ')).toBe('1 234');
        expect(unitsText(undefined, 'ru')).toBe('—');
    });

    it('writes «В пути» as the units counted, 0 included, and «не видно» where a key hides the goods on their way, never a 0', () => {
        expect(onTheWayText(purchaseRowOf({ onTheWay: 0 }), 'ru')).toBe('0');
        expect(onTheWayText(purchaseRowOf({ onTheWay: 1234 }), 'ru').replace(/\s/g, ' ')).toBe('1 234');
        const hidden = [{ accountName: 'Магазин одежды', marketplace: MARKETPLACE_CODE, category: 'supplies' }];
        expect(onTheWayText(purchaseRowOf({ onTheWay: 0, hidden }), 'ru')).toBe('не видно');
        expect(onTheWayText(purchaseRowOf({ onTheWay: 5, hidden }), 'ru')).toBe('5 + не видно');
    });

    it('gives «Пора заказать» the red tone when the stock runs out before an order made today arrives and the orange one otherwise', () => {
        expect(purchaseTone('due', true)).toBe('stop');
        expect(purchaseTone('due', false)).toBe('warn');
        expect(purchaseTone('soon', false)).toBe('wait');
        expect(purchaseTone('enough', false)).toBe('ok');
        expect(purchaseTone('noSales', false)).toBe('off');
        expect(purchaseTone('notBought', false)).toBe('off');
    });

    it('reads a product as the line of the product cell, leaving out what the catalogue did not give', () => {
        expect(purchaseProductLine(purchaseRowOf())).toEqual({
            productId: 'b:2040000000017',
            article: 'DRESS-RED-42',
            name: 'Платье красное',
            barcodes: ['2040000000017'],
            quantity: 1
        });
        expect(purchaseProductLine(purchaseRowOf({ article: '', name: '' }))).toMatchObject({
            article: undefined,
            name: undefined
        });
    });

    it('marks «На моём складе» as old once it was typed more than 30 days ago, and not on the 30th day', () => {
        expect(myStockIsOld('2026-11-03', '2026-12-03')).toBe(false);
        expect(myStockIsOld('2026-11-02', '2026-12-03')).toBe(true);
        expect(myStockIsOld('2026-12-03', '2026-12-03')).toBe(false);
    });

    it('writes kopecks as roubles with the sign, a dash where there is no sum', () => {
        expect(moneyText(4_320_000, 'ru').replace(/\s/g, ' ')).toBe('43 200,00 ₽');
        expect(moneyText(30050, 'ru').replace(/\s/g, ' ')).toBe('300,50 ₽');
        expect(moneyText(undefined, 'ru')).toBe('—');
    });
});
