import { describe, expect, it } from 'vitest';
import { choiceLabel } from './choice-label';

describe('choiceLabel', () => {
    it('is the text of the choice for a setting that has texts', () => {
        expect(choiceLabel('tax.base', 'profit', 'ru')).toBe('С прибыли');
    });

    it('is the city and the distance from Greenwich for a zone', () => {
        expect(choiceLabel('time.zone', 'Asia/Yekaterinburg', 'ru')).toBe('Екатеринбург (UTC+5)');
    });
});
