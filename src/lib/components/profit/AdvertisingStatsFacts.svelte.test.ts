import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import AdvertisingStatsFacts from './AdvertisingStatsFacts.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');
const PROPS = { lang: 'ru' as const, dataTest: 'stats' };
const FULL = { shows: 1000, clicks: 40, toCart: 12, orders: 2, orderSum: 250000, wholeCard: false };

/** The advertising statistics of a campaign or a product: the marketplace's numbers, and the ratios wyo counts from them. */
describe('AdvertisingStatsFacts', () => {
    it('lists the numbers the marketplace gave and marks CTR and ДРР as counted by wyo', () => {
        render(AdvertisingStatsFacts, { props: { ...PROPS, stats: FULL, spend: 50000 } });

        expect(spaced(screen.getByTestId('stats-shows').textContent)).toBe('1 000');
        expect(screen.getByTestId('stats-clicks')).toHaveTextContent('40');
        expect(screen.getByTestId('stats-toCart')).toHaveTextContent('12');
        expect(screen.getByTestId('stats-orders')).toHaveTextContent('2');
        expect(spaced(screen.getByTestId('stats-orderSum').textContent)).toBe('2 500,00 ₽');
        expect(spaced(screen.getByTestId('stats-ctr').textContent)).toBe('4,0 % · посчитано wyo');
        expect(spaced(screen.getByTestId('stats-drr').textContent)).toBe('20,0 % · посчитано wyo');
        expect(screen.queryByTestId('stats-share')).toBeNull();
        expect(screen.queryByTestId('stats-whole-card')).toBeNull();
    });

    it('explains every figure behind its «?» with a worked example in whole numbers', async () => {
        render(AdvertisingStatsFacts, {
            props: { ...PROPS, stats: FULL, spend: 50000, share: { spend: 50000, revenue: 1000000 } }
        });

        const examples: Record<string, string> = {
            ctr: '40 ÷ 1 000 = 4,0 %',
            drr: '500 ÷ 2 500 = 20,0 %',
            share: '500 ÷ 10 000 = 5,0 %'
        };
        for (const key of ['shows', 'clicks', 'ctr', 'toCart', 'orders', 'orderSum', 'drr', 'share']) {
            await fireEvent.click(screen.getByTestId(`stats-${key}-help-button`));
            const tooltip = spaced(screen.getByTestId(`stats-${key}-help-tooltip`).textContent);
            expect(tooltip, key).toMatch(/\d/);
            if (examples[key]) expect(tooltip).toContain(examples[key]);
        }
    });

    it('says the marketplace does not give a number it gave none of, never 0, and does not count the ratios built from it', () => {
        render(AdvertisingStatsFacts, { props: { ...PROPS, stats: { wholeCard: false }, spend: 50000 } });

        for (const key of ['shows', 'clicks', 'toCart', 'orders', 'orderSum']) {
            expect(screen.getByTestId(`stats-${key}`)).toHaveTextContent('маркетплейс не даёт этих данных');
        }
        expect(screen.getByTestId('stats-ctr')).toHaveTextContent('не посчитан: маркетплейс не даёт показы или клики');
        expect(screen.getByTestId('stats-ctr')).not.toHaveTextContent('посчитано wyo');
        expect(screen.getByTestId('stats-drr')).toHaveTextContent('не посчитан: маркетплейс не даёт сумму заказов');
    });

    it('shows a real 0 as 0 and says why a ratio with a divisor of 0 is not counted', () => {
        render(AdvertisingStatsFacts, {
            props: { ...PROPS, stats: { shows: 0, clicks: 0, orders: 0, orderSum: 0, wholeCard: false }, spend: 50000 }
        });

        expect(screen.getByTestId('stats-shows')).toHaveTextContent(/^0$/);
        expect(screen.getByTestId('stats-ctr')).toHaveTextContent('показов не было, а делить на ноль нельзя');
        expect(screen.getByTestId('stats-drr')).toHaveTextContent('сумма заказов из рекламы равна нулю');
    });

    it('adds the share of advertising in the revenue for a product', () => {
        render(AdvertisingStatsFacts, {
            props: { ...PROPS, stats: FULL, spend: 50000, share: { spend: 20010, revenue: 100000 } }
        });

        expect(spaced(screen.getByTestId('stats-share').textContent)).toBe('20,0 % · посчитано wyo');

        const none = render(AdvertisingStatsFacts, {
            props: { ...PROPS, dataTest: 'none', stats: FULL, spend: 50000, share: { spend: 20010, revenue: 0 } }
        });
        expect(none.getByTestId('none-share')).toHaveTextContent('выручки товара за период нет');
    });

    it('notes that the numbers are the whole card’s and counts neither ДРР nor the share, while CTR stands', () => {
        render(AdvertisingStatsFacts, {
            props: {
                ...PROPS,
                stats: { ...FULL, wholeCard: true },
                spend: 50000,
                share: { spend: 50000, revenue: 1000000 }
            }
        });

        expect(screen.getByTestId('stats-whole-card')).toHaveTextContent(
            'Числа всей карточки товара, всех её размеров: маркетплейс не делит их по размерам'
        );
        expect(spaced(screen.getByTestId('stats-ctr').textContent)).toBe('4,0 % · посчитано wyo');
        expect(screen.getByTestId('stats-drr')).toHaveTextContent(
            'расход относится к размеру, а заказы — ко всей карточке'
        );
        expect(screen.getByTestId('stats-share')).toHaveTextContent(
            'расход относится к размеру, а выручка — ко всей карточке'
        );
    });
});
