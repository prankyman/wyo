import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import SaleKindBadge from './SaleKindBadge.svelte';

/** The kind of a sales record: a sale, a return, a refusal before receipt, each with its «?». */
describe('SaleKindBadge', () => {
    it.each([
        ['sale', 'Продажа', 'Покупатель получил товар и заплатил'],
        ['return', 'Возврат', 'Покупатель вернул товар'],
        ['refusal', 'Отказ до получения', 'Покупатель отказался от товара до того, как получил его']
    ] as const)('names the kind %s %s and explains it', async (kind, label, help) => {
        render(SaleKindBadge, { props: { lang: 'ru', kind, testId: 'kind' } });

        expect(screen.getByTestId('kind')).toHaveTextContent(label);
        await fireEvent.click(screen.getByTestId('kind-help-button'));
        expect(screen.getByTestId('kind-help-tooltip')).toHaveTextContent(help);
    });

    it('shows a row of a money document in the marketplace’s own words and says it is counted nowhere', async () => {
        render(SaleKindBadge, { props: { lang: 'ru', kind: 'sale', rowKind: 'Прочие операции', testId: 'kind' } });

        expect(screen.getByTestId('kind')).toHaveTextContent('Прочие операции');
        await fireEvent.click(screen.getByTestId('kind-help-button'));
        expect(screen.getByTestId('kind-help-tooltip')).toHaveTextContent(
            'wyo показывает строку, но не считает её нигде'
        );
    });
});
