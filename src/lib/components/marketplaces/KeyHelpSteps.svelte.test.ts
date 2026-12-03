import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import KeyHelpSteps from './KeyHelpSteps.svelte';

/** How a seller makes the key a marketplace's adapter asks for: a folded section with the strip of steps and each step in full. */
describe('KeyHelpSteps', () => {
    it('draws the adapter’s steps as a strip and as a numbered list, with the introduction, in a section open on arrival', () => {
        render(KeyHelpSteps, { props: { lang: 'ru', code: MARKETPLACE_CODE, id: 'key-help', open: true } });

        const section = screen.getByTestId('key-help') as HTMLDetailsElement;
        expect(section.open).toBe(true);
        expect(screen.getByTestId('key-help-heading')).toHaveTextContent('Как получить ключ');
        expect(screen.getByTestId('key-help-help-button')).toBeInTheDocument();
        expect(screen.getByTestId('key-help-intro')).toHaveTextContent('действует 180 дней');
        expect(within(screen.getByTestId('key-help-strip')).getAllByRole('listitem')).toHaveLength(5);
        const steps = within(screen.getByTestId('key-help-list')).getAllByRole('listitem');
        expect(steps).toHaveLength(5);
        expect(steps[0]).toHaveTextContent('Интеграции по API');
        expect(steps[0]).toHaveTextContent('/api-integrations');
        expect(steps[4]).toHaveTextContent('Скопировать и закрыть');
    });

    it('draws every step of the second adapter, which makes its key of two values: no step is missing from the numbering', () => {
        render(KeyHelpSteps, { props: { lang: 'ru', code: SECOND_MARKETPLACE_CODE, id: 'key-help', open: true } });

        expect(screen.getByTestId('key-help-intro')).toHaveTextContent('3 месяца');
        const steps = within(screen.getByTestId('key-help-list')).getAllByRole('listitem');
        expect(steps).toHaveLength(8);
        expect(steps[2]).toHaveTextContent('Client ID');
        expect(steps[4]).toHaveTextContent('Posting FBS read-only');
        expect(steps[4]).toHaveTextContent('Admin read only');
        expect(steps[5]).toHaveTextContent('для личного пользования');
        expect(steps[7]).toHaveTextContent('Разрешённые сети');
    });

    it('draws the third adapter’s steps: one key for every shop of a cabinet, who may make it, how many there can be, and the levels to tick', () => {
        render(KeyHelpSteps, { props: { lang: 'ru', code: THIRD_MARKETPLACE_CODE, id: 'key-help', open: true } });

        expect(screen.getByTestId('key-help-intro')).toHaveTextContent('не имеет срока действия');
        const steps = within(screen.getByTestId('key-help-list')).getAllByRole('listitem');
        expect(steps).toHaveLength(5);
        expect(steps[0]).toHaveTextContent('Токены авторизации');
        expect(steps[1]).toHaveTextContent('владелец кабинета или менеджер кабинета');
        expect(steps[1]).toHaveTextContent('30 токенов');
        expect(steps[2]).toHaveTextContent('Создать новый токен');
        expect(steps[3]).toHaveTextContent('Просмотр информации о заказах');
        expect(steps[3]).toHaveTextContent('Просмотр товаров и карточек');
        // wyo only reads, so the steps ask for no level that changes orders (Plan 8a).
        expect(steps[3]).not.toHaveTextContent('Обработка заказов и учёт товаров');
        expect(steps[4]).toHaveTextContent('Api-Key-токен');
    });

    it('draws the steps and the introduction of an account’s second key when it is asked for the second key: its own family, not the first key’s', () => {
        render(KeyHelpSteps, {
            props: { lang: 'ru', code: SECOND_MARKETPLACE_CODE, id: 'second-help', open: true, second: true }
        });

        expect(screen.getByTestId('second-help-intro')).toHaveTextContent('состоит из двух значений');
        const steps = within(screen.getByTestId('second-help-list')).getAllByRole('listitem');
        expect(steps).toHaveLength(5);
        expect(steps[0]).toHaveTextContent('Страница ключей');
        expect(steps[4]).toHaveTextContent('Скопируйте два значения');
        expect(within(screen.getByTestId('second-help-strip')).getAllByRole('listitem')).toHaveLength(5);
    });

    it('draws nothing for an adapter whose steps the interface has no texts for', () => {
        const { container } = render(KeyHelpSteps, { props: { lang: 'ru', code: 'later-one', id: 'key-help' } });

        expect(container.querySelector('[data-test="key-help"]')).toBeNull();
    });
});
