import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { saleOf } from '$test/support/profit';
import SaleStageBadge from './SaleStageBadge.svelte';

/** Whether a record's amounts are final, preliminary, not yet given, or a row counted nowhere — each with its «?». */
describe('SaleStageBadge', () => {
    it.each([
        ['a record a money document made final', { final: true }, 'Окончательно', 'Суммы окончательные'],
        ['a record only the quick list has given', {}, 'Предварительно', 'Суммы предварительные'],
        ['a record with no payout yet', { waiting: true }, 'Ждём суммы', 'Суммы ещё не пришли'],
        [
            'a row whose meaning the marketplace did not document',
            { rowKind: 'Прочее', waiting: true },
            'Нигде не считается',
            'wyo показывает её словами маркетплейса и не считает'
        ]
    ])('names the stage of %s and explains it', async (_case, change, label, help) => {
        render(SaleStageBadge, { props: { lang: 'ru', sale: saleOf(change), testId: 'stage' } });

        expect(screen.getByTestId('stage')).toHaveTextContent(label);
        await fireEvent.click(screen.getByTestId('stage-help-button'));
        expect(screen.getByTestId('stage-help-tooltip')).toHaveTextContent(help);
    });
});
