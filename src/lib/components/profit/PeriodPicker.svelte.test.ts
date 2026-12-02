import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { sendForm } from '$test/support/superform-answer';

vi.mock('$app/navigation', async () => (await import('$test/support/navigation')).navigationModule);

import { goto } from '$app/navigation';
import PeriodPicker from './PeriodPicker.svelte';

const TODAY = new Date(2026, 10, 18, 12);
const PROPS = { lang: 'ru' as const, today: TODAY, dataTest: 'period' };
const urlOf = (search = '') => new URL(`http://localhost/profit${search}`);

afterEach(() => vi.mocked(goto).mockReset());

/** The choice of the period of «Прибыль»: five ready ones and the owner's own, held in the page's address. */
describe('PeriodPicker', () => {
    it('draws the five ready periods and «Свой период» in this order, with the one the address holds marked', () => {
        render(PeriodPicker, {
            props: { ...PROPS, url: urlOf('?from=2026-11-12&to=2026-11-18'), from: '2026-11-12', to: '2026-11-18' }
        });

        const ids = ['yesterday', 'week', 'month30', 'thisMonth', 'lastMonth', 'custom'];
        const labels = ['Вчера', '7 дней', '30 дней', 'Этот месяц', 'Прошлый месяц', 'Свой период'];
        ids.forEach((id, index) => expect(screen.getByTestId(`period-tab-${id}`)).toHaveTextContent(labels[index]));
        expect(screen.getByTestId('period-tab-week')).toHaveClass('active');
        expect(screen.getByTestId('period-tab-month30')).not.toHaveClass('active');
        expect(screen.queryByTestId('period-form')).toBeNull();
    });

    it.each([
        ['yesterday', '2026-11-17', '2026-11-17'],
        ['week', '2026-11-12', '2026-11-18'],
        ['month30', '2026-10-20', '2026-11-18'],
        ['thisMonth', '2026-11-01', '2026-11-18'],
        ['lastMonth', '2026-10-01', '2026-10-31']
    ])('goes to the address of %s, from %s to %s, and starts the lists again', async (id, from, to) => {
        render(PeriodPicker, {
            props: { ...PROPS, url: urlOf('?tab=sales&page=3&row=41&q=DRESS'), from: '2026-11-01', to: '2026-11-02' }
        });

        await fireEvent.click(screen.getByTestId(`period-tab-${id}`));

        expect(goto).toHaveBeenCalledExactlyOnceWith(`/profit?tab=sales&q=DRESS&from=${from}&to=${to}`, {
            keepFocus: true,
            noScroll: true
        });
    });

    it('opens the two days for «Свой период», filled with the period shown, and goes to the days typed', async () => {
        render(PeriodPicker, { props: { ...PROPS, url: urlOf(), from: '2026-11-01', to: '2026-11-18' } });

        expect(screen.queryByTestId('period-form')).toBeNull();
        await fireEvent.click(screen.getByTestId('period-tab-custom'));
        expect(screen.getByTestId('period-from')).toHaveValue('2026-11-01');
        expect(screen.getByTestId('period-to')).toHaveValue('2026-11-18');

        await fireEvent.input(screen.getByTestId('period-from'), { target: { value: '2026-10-05' } });
        await sendForm(screen.getByTestId('period-form'));

        await waitFor(() =>
            expect(goto).toHaveBeenCalledExactlyOnceWith('/profit?from=2026-10-05&to=2026-11-18', {
                keepFocus: true,
                noScroll: true
            })
        );
    });

    it('opens on its own for a period that is none of the ready ones, so the days are in sight', () => {
        render(PeriodPicker, {
            props: { ...PROPS, url: urlOf('?from=2026-10-05&to=2026-11-18'), from: '2026-10-05', to: '2026-11-18' }
        });

        expect(screen.getByTestId('period-tab-custom')).toHaveClass('active');
        expect(screen.getByTestId('period-from')).toHaveValue('2026-10-05');
    });

    it('refuses a last day that stands before the first, under the last day, and goes nowhere', async () => {
        render(PeriodPicker, {
            props: { ...PROPS, url: urlOf('?from=2026-10-05&to=2026-11-18'), from: '2026-10-05', to: '2026-11-18' }
        });

        await fireEvent.input(screen.getByTestId('period-to'), { target: { value: '2026-10-01' } });
        await sendForm(screen.getByTestId('period-form'));

        await waitFor(() =>
            expect(screen.getByTestId('period-form')).toHaveTextContent('Конец периода стоит раньше начала')
        );
        expect(goto).not.toHaveBeenCalled();
    });

    it('refuses an empty day, because a period of its own needs both', async () => {
        render(PeriodPicker, {
            props: { ...PROPS, url: urlOf('?from=2026-10-05&to=2026-11-18'), from: '2026-10-05', to: '2026-11-18' }
        });

        await fireEvent.input(screen.getByTestId('period-from'), { target: { value: '' } });
        await sendForm(screen.getByTestId('period-form'));

        await waitFor(() => expect(screen.getByTestId('period-form')).toHaveTextContent('Это поле нужно заполнить.'));
        expect(goto).not.toHaveBeenCalled();
    });

    it('explains the choice in a «?»', async () => {
        render(PeriodPicker, { props: { ...PROPS, url: urlOf(), from: '2026-11-01', to: '2026-11-18' } });

        await fireEvent.click(screen.getByTestId('period-help-button'));
        expect(screen.getByTestId('period-help-tooltip')).toHaveTextContent('Период, за который wyo считает продажи');
    });
});
