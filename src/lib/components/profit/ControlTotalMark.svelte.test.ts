import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { controlMarkOf } from '$test/support/profit';
import ControlTotalMark from './ControlTotalMark.svelte';

const PROPS = { lang: 'ru' as const, marketplace: THIRD_MARKETPLACE_CODE, dataTest: 'mark' };

/** The wyo server's sum set against the marketplace's control total: a mark that never corrects a number. */
describe('ControlTotalMark', () => {
    it('says «Сходится» when the sums agree', () => {
        render(ControlTotalMark, { props: { ...PROPS, mark: controlMarkOf({ state: 'agrees' }) } });

        expect(screen.getByTestId('mark')).toHaveTextContent('Сходится');
        expect(screen.queryByTestId('mark-way')).toBeNull();
    });

    it.each([
        [123456, 'Не сходится на 1 234,56 ₽', 'Сумма wyo больше итога маркетплейса'],
        [-123456, 'Не сходится на 1 234,56 ₽', 'Сумма wyo меньше итога маркетплейса']
    ])('says by how much and which way the sums differ when the difference is %i kopecks', (difference, label, way) => {
        render(ControlTotalMark, { props: { ...PROPS, mark: controlMarkOf({ state: 'differs', difference }) } });

        expect(screen.getByTestId('mark').textContent?.replace(/\s/g, ' ')).toContain(label);
        expect(screen.getByTestId('mark-way')).toHaveTextContent(way);
    });

    it.each([
        ['none', 'Итога маркетплейса нет'],
        ['partial', 'Прочитаны не все дни']
    ] as const)('says «%s» in words: %s', (state, words) => {
        render(ControlTotalMark, { props: { ...PROPS, mark: controlMarkOf({ state }) } });

        expect(screen.getByTestId('mark')).toHaveTextContent(words);
    });

    it('explains in its «?» what a control total is, that it only marks and corrects nothing, and what to do when it does not agree', async () => {
        render(ControlTotalMark, { props: { ...PROPS, mark: controlMarkOf({ state: 'differs', difference: 100 }) } });

        await fireEvent.click(screen.getByTestId('mark-help-button'));
        const help = screen.getByTestId('mark-help-tooltip');
        expect(help).toHaveTextContent('Контрольный итог — сумма, которую маркетплейс сам называет');
        expect(help).toHaveTextContent('Отметка только показывает разницу и ничего не исправляет');
        expect(help).toHaveTextContent('откройте этот документ в личном кабинете маркетплейса');
    });

    it('adds the marketplace’s own name of its control total to the «?» when the marketplace has one, and nothing when it has none', async () => {
        const { unmount } = render(ControlTotalMark, {
            props: { ...PROPS, marketplace: MARKETPLACE_CODE, mark: controlMarkOf() }
        });
        await fireEvent.click(screen.getByTestId('mark-help-button'));
        expect(screen.getByTestId('mark-help-tooltip')).toHaveTextContent('«Итого к оплате»');
        unmount();

        render(ControlTotalMark, { props: { ...PROPS, marketplace: SECOND_MARKETPLACE_CODE, mark: controlMarkOf() } });
        await fireEvent.click(screen.getByTestId('mark-help-button'));
        expect(screen.getByTestId('mark-help-tooltip')).toHaveTextContent('раздел «Баланс» в разделе «Финансы»');
    });
});
