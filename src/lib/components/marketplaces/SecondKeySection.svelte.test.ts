import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { accountOf, SECOND_KEY_MARKETPLACE, SECOND_KEY_SHOWN, secondKeyOf } from '$test/support/marketplaces';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { post: vi.fn(), put: vi.fn(), delete: vi.fn() }
}));

import { api } from '$lib/api/api';
import SecondKeySection from './SecondKeySection.svelte';

const del = vi.mocked(api.delete);

afterEach(() => {
    del.mockReset();
});

const props = (change: Parameters<typeof accountOf>[0] = {}) => ({
    lang: 'ru' as const,
    account: accountOf({ marketplace: SECOND_KEY_MARKETPLACE.code, ...change }),
    marketplace: SECOND_KEY_MARKETPLACE,
    onChanged: vi.fn()
});

/** An account's optional second key: what it is for, how to get it, its form, its state, replacing and removing it. */
describe('SecondKeySection', () => {
    it('invites to add the key when there is none: the marketplace’s own title and steps, the link to its page, the form and no removal', () => {
        render(SecondKeySection, { props: props() });

        expect(screen.getByTestId('account-7-second-key-heading-text')).toHaveTextContent('Ключ рекламного кабинета');
        expect(screen.getByTestId('account-7-second-key-state')).toHaveTextContent('Не добавлен');
        const link = screen.getByTestId('account-7-second-key-link');
        expect(link).toHaveTextContent('Открыть страницу ключей рекламного кабинета');
        expect(link.getAttribute('href')).toContain('/app/settings/api-keys?currentTab=performanceApi');
        expect(link).toHaveAttribute('target', '_blank');
        expect(
            within(screen.getByTestId('account-7-second-key-form-steps-list')).getAllByRole('listitem')
        ).toHaveLength(5);
        expect(screen.getByTestId('account-7-second-key-form-send')).toHaveTextContent('Сохранить');
        expect(screen.queryByTestId('account-7-second-key-facts')).toBeNull();
        expect(screen.queryByTestId('account-7-second-key-remove')).toBeNull();
    });

    it('shows a key the marketplace accepted: its field in full, only the last four characters of the secret, the time of the last check', () => {
        render(SecondKeySection, {
            props: props({ secondKey: secondKeyOf({ last4: 'q8w3' }) })
        });

        expect(screen.getByTestId('account-7-second-key-state')).toHaveTextContent('Принят');
        const facts = screen.getByTestId('account-7-second-key-facts');
        expect(facts).toHaveTextContent('Client ID рекламного кабинета');
        expect(facts).toHaveTextContent(SECOND_KEY_SHOWN);
        expect(screen.getByTestId('account-7-second-key-facts-key')).toHaveTextContent('заканчивается на q8w3');
        expect(screen.getByTestId('account-7-second-key-facts-lastCheck')).toHaveTextContent('18 нояб. 2026');
        expect(screen.queryByTestId('account-7-second-key-refusal')).toBeNull();
        expect(screen.queryByTestId('account-7-second-key-form')).toBeNull();
        expect(screen.getByTestId('account-7-second-key-replace-open')).toHaveTextContent('Заменить');
    });

    it('opens the same form from «Заменить» for a key it has', async () => {
        render(SecondKeySection, { props: props({ secondKey: secondKeyOf() }) });

        await fireEvent.click(screen.getByTestId('account-7-second-key-replace-open'));

        expect(screen.getByTestId('account-7-second-key-replace-form-send')).toHaveTextContent('Сохранить');
        expect(screen.getByTestId('account-7-second-key-replace-form-key-client_id')).toHaveValue(SECOND_KEY_SHOWN);
    });

    it.each([
        ['in the marketplace’s own words of its code', 'second_key_refused', 'ответил «invalid_client»'],
        ['in the general words when nobody has the code', 'never_seen', 'у wyo нет описания этого отказа']
    ])('says a refused key’s reason %s', (_case, code, words) => {
        render(SecondKeySection, {
            props: props({
                secondKey: secondKeyOf({
                    state: 'refused',
                    refusalCode: code,
                    refusalStatus: 401,
                    refusalText: 'invalid_client'
                })
            })
        });

        expect(screen.getByTestId('account-7-second-key-state')).toHaveTextContent('Не принят');
        expect(screen.getByTestId('account-7-second-key-refusal')).toHaveTextContent(words);
    });

    it('removes the key after the owner confirms it in a window that says what stays, and tells the page the account without it', async () => {
        const without = accountOf({ marketplace: SECOND_KEY_MARKETPLACE.code });
        del.mockResolvedValue({ ok: true, data: without });
        const shown = props({ secondKey: secondKeyOf() });
        render(SecondKeySection, { props: shown });

        await fireEvent.click(screen.getByTestId('account-7-second-key-remove'));
        expect(screen.getByTestId('account-7-second-key-remove-window')).toHaveTextContent('Магазин одежды');
        expect(screen.getByTestId('account-7-second-key-remove-window')).toHaveTextContent(
            'Расходы, которые wyo уже прочитала, останутся'
        );
        expect(del).not.toHaveBeenCalled();
        await fireEvent.click(screen.getByTestId('account-7-second-key-remove-window-confirm'));

        await waitFor(() => expect(shown.onChanged).toHaveBeenCalledExactlyOnceWith(without));
        expect(del).toHaveBeenCalledExactlyOnceWith('/api/v1/accounts/7/second-key');
        expect(screen.getByTestId('account-7-second-key-answer-saved')).toHaveTextContent('Ключ удалён');
    });

    it('says why a removal was refused and tells the page nothing', async () => {
        del.mockResolvedValue({ ok: false, status: 503, refusal: { code: 'network' } });
        const shown = props({ secondKey: secondKeyOf() });
        render(SecondKeySection, { props: shown });

        await fireEvent.click(screen.getByTestId('account-7-second-key-remove'));
        await fireEvent.click(screen.getByTestId('account-7-second-key-remove-window-confirm'));

        await waitFor(() => expect(screen.getByTestId('account-7-second-key-answer-error')).toBeInTheDocument());
        expect(shown.onChanged).not.toHaveBeenCalled();
    });
});
