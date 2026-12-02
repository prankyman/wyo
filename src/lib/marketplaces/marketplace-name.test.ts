import { describe, expect, it } from 'vitest';
import {
    MARKETPLACE_CODE,
    MARKETPLACE_NAME,
    THIRD_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { marketplaceName } from './marketplace-name';

describe('marketplaceName', () => {
    it('names a marketplace by its own text, found by the adapter’s code', () => {
        expect(marketplaceName(MARKETPLACE_CODE, 'ru')).toBe(MARKETPLACE_NAME);
        expect(marketplaceName(THIRD_MARKETPLACE_CODE, 'ru')).toBe(THIRD_MARKETPLACE_NAME);
    });

    it('names a marketplace without a text of its own by its code, so a new adapter is still told apart', () => {
        expect(marketplaceName('memory', 'ru')).toBe('memory');
    });
});
