import { render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { coverageOf } from '$test/support/profit';
import ProfitCoverage from './ProfitCoverage.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');

beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-12-04T12:00:00'));
});
afterEach(() => {
    vi.useRealTimers();
});

/** How many sales of a card the loaded financial reports cover: the line that says the profit is counted for part of them. */
describe('ProfitCoverage', () => {
    it('says how many sales the profit is counted for, how many of all, and for how many there is still no report since which day', () => {
        render(ProfitCoverage, { props: { lang: 'ru', coverage: coverageOf(), dataTest: 'cov' } });

        expect(spaced(screen.getByTestId('cov-text').textContent)).toBe(
            'Посчитано по 340 продажам из 352: для 12 продаж с 20 ноября ещё нет финансового отчёта'
        );
        expect(screen.getByTestId('cov-help-button')).toBeInTheDocument();
    });

    it.each([
        [1, 1, 'Посчитано по 1 продаже из 2: для 1 продажи с 20 ноября ещё нет финансового отчёта'],
        [21, 22, 'Посчитано по 21 продаже из 43: для 22 продаж с 20 ноября ещё нет финансового отчёта'],
        [2, 3, 'Посчитано по 2 продажам из 5: для 3 продаж с 20 ноября ещё нет финансового отчёта'],
        [1200, 1, 'Посчитано по 1 200 продажам из 1 201: для 1 продажи с 20 ноября ещё нет финансового отчёта']
    ])('words %i counted and %i without a report in the forms Russian asks for', (counted, uncovered, text) => {
        render(ProfitCoverage, {
            props: { lang: 'ru', coverage: coverageOf({ counted, uncovered }), dataTest: 'cov' }
        });

        expect(spaced(screen.getByTestId('cov-text').textContent)).toBe(text);
    });

    it('leaves the day out when the wyo server names none', () => {
        render(ProfitCoverage, { props: { lang: 'ru', coverage: coverageOf({ since: undefined }), dataTest: 'cov' } });

        expect(spaced(screen.getByTestId('cov-text').textContent)).toBe(
            'Посчитано по 340 продажам из 352: для 12 продаж ещё нет финансового отчёта'
        );
    });

    it('names the year of a day that is not of this year, so it is not taken for one of this', () => {
        render(ProfitCoverage, {
            props: { lang: 'ru', coverage: coverageOf({ since: '2025-11-20' }), dataTest: 'cov' }
        });

        expect(spaced(screen.getByTestId('cov-text').textContent)).toContain('с 20 ноября 2025 г. ещё нет');
    });

    it.each([
        ['every sale is covered', { uncovered: 0 }],
        ['no sale is covered (the card then says why the profit is not counted)', { counted: 0 }]
    ])('draws nothing when %s', (_, change) => {
        const { container } = render(ProfitCoverage, {
            props: { lang: 'ru', coverage: coverageOf(change), dataTest: 'cov' }
        });

        expect(container.querySelector('[data-test="cov"]')).toBeNull();
    });
});
