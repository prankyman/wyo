import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
    accountOf,
    MARKETPLACE,
    SECOND_KEY_MARKETPLACE,
    SECOND_KEY_SHOWN,
    SECOND_MARKETPLACE,
    secondKeyOf
} from '$test/support/marketplaces';
import { sendForm } from '$test/support/superform-answer';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { post: vi.fn(), put: vi.fn() }
}));

import { api } from '$lib/api/api';
import KeyForm from './KeyForm.svelte';

const post = vi.mocked(api.post);
const put = vi.mocked(api.put);
const TOKEN = 'eyJhbGciOiJFUzI1NiJ9.secret-part-of-the-token.zz99';

afterEach(() => {
    post.mockReset();
    put.mockReset();
});

/** The key form of an adapter: its boxes are drawn from the adapter's `keyFields`, a secret one as a secret box. */
describe('KeyForm', () => {
    it('adds an account: the name and the adapter’s boxes, the secret one hidden as it is typed, sent with the adapter’s code', async () => {
        const added = accountOf({ keyLast4: 'zz99' });
        post.mockResolvedValue({ ok: true, data: added });
        const onSaved = vi.fn();
        render(KeyForm, { props: { lang: 'ru', marketplace: MARKETPLACE, id: 'account-add-form', onSaved } });

        expect(screen.getByTestId('account-add-form-steps')).toBeInTheDocument();
        const secret = screen.getByTestId('account-add-form-key-token');
        expect(secret).toHaveAttribute('type', 'password');
        expect(secret).toHaveAttribute('autocomplete', 'off');
        expect(screen.getByTestId('account-add-form-key-token-field')).toHaveTextContent('Токен');
        await fireEvent.input(screen.getByTestId('account-add-form-name'), { target: { value: 'Магазин одежды' } });
        await fireEvent.input(secret, { target: { value: TOKEN } });
        await sendForm(screen.getByTestId('account-add-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(added));
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/accounts', {
            marketplace: MARKETPLACE.code,
            name: 'Магазин одежды',
            key: { token: TOKEN }
        });
        expect(screen.getByTestId('account-add-form-answer-saved')).toHaveTextContent('Аккаунт добавлен');
        expect(screen.getByTestId('account-add-form-name')).toHaveValue('');
        expect(secret).toHaveValue('');
    });

    it('keeps everything typed when the wyo server refuses the key, and says why under the secret box in the accounts’ words', async () => {
        post.mockResolvedValue({
            ok: false,
            status: 422,
            refusal: { code: 'invalid', issues: [{ path: 'key.token', code: 'key_type_not_accepted' }] }
        });
        render(KeyForm, { props: { lang: 'ru', marketplace: MARKETPLACE, id: 'account-add-form', onSaved: vi.fn() } });
        await fireEvent.input(screen.getByTestId('account-add-form-name'), { target: { value: 'Магазин' } });
        await fireEvent.input(screen.getByTestId('account-add-form-key-token'), { target: { value: TOKEN } });

        await sendForm(screen.getByTestId('account-add-form'));

        await waitFor(() =>
            expect(screen.getByTestId('account-add-form-key-token-field')).toHaveTextContent('нужен Персональный ключ')
        );
        expect(screen.getByTestId('account-add-form-name')).toHaveValue('Магазин');
        expect(screen.getByTestId('account-add-form-key-token')).toHaveValue(TOKEN);
    });

    it('stops an empty form in the browser before anything is sent', async () => {
        render(KeyForm, { props: { lang: 'ru', marketplace: MARKETPLACE, id: 'account-add-form', onSaved: vi.fn() } });

        await sendForm(screen.getByTestId('account-add-form'));

        await waitFor(() =>
            expect(screen.getByTestId('account-add-form-key-token-field')).toHaveTextContent(
                'Это поле нужно заполнить.'
            )
        );
        expect(post).not.toHaveBeenCalled();
    });

    it('replaces the key of an account: names only the last four characters of the stored one, sends the key and empties its box', async () => {
        const account = accountOf();
        put.mockResolvedValue({ ok: true, data: { ...account, keyLast4: 'zz99' } });
        const onSaved = vi.fn();
        render(KeyForm, { props: { lang: 'ru', marketplace: MARKETPLACE, account, id: 'account-7-replace', onSaved } });

        expect(screen.getByTestId('account-7-replace-current')).toHaveTextContent('заканчивается на a1b2');
        expect(screen.queryByTestId('account-7-replace-name')).toBeNull();
        expect((screen.getByTestId('account-7-replace-steps') as HTMLDetailsElement).open).toBe(false);
        await fireEvent.input(screen.getByTestId('account-7-replace-key-token'), { target: { value: TOKEN } });
        await sendForm(screen.getByTestId('account-7-replace'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledOnce());
        expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/accounts/7/key', { key: { token: TOKEN } });
        expect(screen.getByTestId('account-7-replace-key-token')).toHaveValue('');
    });

    it('draws a field that is not secret as an ordinary box with the digit keyboard and the secret one hidden, and sends both', async () => {
        const added = accountOf({ keyLast4: 'zz99', keyFields: [{ name: 'client_id', value: '1234567' }] });
        post.mockResolvedValue({ ok: true, data: added });
        const onSaved = vi.fn();
        render(KeyForm, { props: { lang: 'ru', marketplace: SECOND_MARKETPLACE, id: 'account-add-form', onSaved } });

        const open = screen.getByTestId('account-add-form-key-client_id');
        const secret = screen.getByTestId('account-add-form-key-api_key');
        expect(open).toHaveAttribute('type', 'text');
        expect(open).toHaveAttribute('inputmode', 'numeric');
        expect(secret).toHaveAttribute('type', 'password');
        expect(secret).not.toHaveAttribute('inputmode');
        expect(screen.getByTestId('account-add-form-key-client_id-field')).toHaveTextContent('Client ID');
        expect(screen.getByTestId('account-add-form-key-api_key-field')).toHaveTextContent('API-ключ');
        await fireEvent.input(screen.getByTestId('account-add-form-name'), { target: { value: 'Второй магазин' } });
        await fireEvent.input(open, { target: { value: '1234567' } });
        await fireEvent.input(secret, { target: { value: TOKEN } });
        await sendForm(screen.getByTestId('account-add-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(added));
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/accounts', {
            marketplace: SECOND_MARKETPLACE.code,
            name: 'Второй магазин',
            key: { client_id: '1234567', api_key: TOKEN }
        });
        expect(open).toHaveValue('');
        expect(secret).toHaveValue('');
    });

    it('replaces the key of such an account: the box that is not secret starts with the stored value and keeps it, the secret box empties', async () => {
        const account = accountOf({
            marketplace: SECOND_MARKETPLACE.code,
            keyFields: [{ name: 'client_id', value: '1234567' }]
        });
        put.mockResolvedValue({ ok: true, data: { ...account, keyLast4: 'zz99' } });
        const onSaved = vi.fn();
        render(KeyForm, {
            props: { lang: 'ru', marketplace: SECOND_MARKETPLACE, account, id: 'account-7-replace', onSaved }
        });

        expect(screen.getByTestId('account-7-replace-key-client_id')).toHaveValue('1234567');
        expect(screen.getByTestId('account-7-replace-key-api_key')).toHaveValue('');
        await fireEvent.input(screen.getByTestId('account-7-replace-key-api_key'), { target: { value: TOKEN } });
        await sendForm(screen.getByTestId('account-7-replace'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledOnce());
        expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/accounts/7/key', {
            key: { client_id: '1234567', api_key: TOKEN }
        });
        expect(screen.getByTestId('account-7-replace-key-client_id')).toHaveValue('1234567');
        expect(screen.getByTestId('account-7-replace-key-api_key')).toHaveValue('');
    });

    it('words a refusal in the marketplace’s own sentence with the access level it names, under the box it lies on', async () => {
        post.mockResolvedValue({
            ok: false,
            status: 422,
            refusal: {
                code: 'invalid',
                params: { level: 'Posting FBS read-only' },
                issues: [{ path: 'key.api_key', code: 'access_level_missing' }]
            }
        });
        render(KeyForm, {
            props: { lang: 'ru', marketplace: SECOND_MARKETPLACE, id: 'account-add-form', onSaved: vi.fn() }
        });
        await fireEvent.input(screen.getByTestId('account-add-form-name'), { target: { value: 'Второй магазин' } });
        await fireEvent.input(screen.getByTestId('account-add-form-key-client_id'), { target: { value: '1234567' } });
        await fireEvent.input(screen.getByTestId('account-add-form-key-api_key'), { target: { value: TOKEN } });

        await sendForm(screen.getByTestId('account-add-form'));

        await waitFor(() =>
            expect(screen.getByTestId('account-add-form-key-api_key-field')).toHaveTextContent(
                'нет уровня доступа «Posting FBS read-only»'
            )
        );
        expect(screen.getByTestId('account-add-form-key-api_key-field')).not.toHaveTextContent('{level}');
    });
    describe('the account’s second key', () => {
        const SECRET = 'wLk2-the-secret-of-the-second-key-9Tz1';

        it('saves it from the second key’s own boxes and texts, under the account, with no name box, and empties the secret box', async () => {
            const account = accountOf({ marketplace: SECOND_KEY_MARKETPLACE.code });
            const saved = { ...account, secondKey: secondKeyOf() };
            put.mockResolvedValue({ ok: true, data: saved });
            const onSaved = vi.fn();
            render(KeyForm, {
                props: {
                    lang: 'ru',
                    marketplace: SECOND_KEY_MARKETPLACE,
                    account,
                    second: true,
                    id: 'account-7-second',
                    onSaved
                }
            });

            expect(screen.queryByTestId('account-7-second-name')).toBeNull();
            expect(screen.queryByTestId('account-7-second-current')).toBeNull();
            expect((screen.getByTestId('account-7-second-steps') as HTMLDetailsElement).open).toBe(true);
            expect(screen.getByTestId('account-7-second-steps-intro')).toHaveTextContent('состоит из двух значений');
            expect(screen.getByTestId('account-7-second-key-client_id-field')).toHaveTextContent(
                'Client ID рекламного кабинета'
            );
            expect(screen.getByTestId('account-7-second-key-client_secret')).toHaveAttribute('type', 'password');
            expect(screen.getByTestId('account-7-second-key-client_id')).toHaveAttribute('type', 'text');
            expect(screen.getByTestId('account-7-second-send')).toHaveTextContent('Сохранить');
            await fireEvent.input(screen.getByTestId('account-7-second-key-client_id'), {
                target: { value: SECOND_KEY_SHOWN }
            });
            await fireEvent.input(screen.getByTestId('account-7-second-key-client_secret'), {
                target: { value: SECRET }
            });
            await sendForm(screen.getByTestId('account-7-second'));

            await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(saved));
            expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/accounts/7/second-key', {
                key: { client_id: SECOND_KEY_SHOWN, client_secret: SECRET }
            });
            expect(post).not.toHaveBeenCalled();
            expect(screen.getByTestId('account-7-second-answer-saved')).toHaveTextContent('Ключ проверен и сохранён');
            expect(screen.getByTestId('account-7-second-key-client_secret')).toHaveValue('');
        });

        it('lays a refusal that lies on `second.<field>` under that box in the marketplace’s words, keeping everything typed', async () => {
            put.mockResolvedValue({
                ok: false,
                status: 422,
                refusal: {
                    code: 'invalid',
                    params: { text: 'invalid_client' },
                    issues: [{ path: 'second.client_secret', code: 'second_key_refused' }]
                }
            });
            render(KeyForm, {
                props: {
                    lang: 'ru',
                    marketplace: SECOND_KEY_MARKETPLACE,
                    account: accountOf({ marketplace: SECOND_KEY_MARKETPLACE.code }),
                    second: true,
                    id: 'account-7-second',
                    onSaved: vi.fn()
                }
            });
            await fireEvent.input(screen.getByTestId('account-7-second-key-client_id'), { target: { value: '1@x' } });
            await fireEvent.input(screen.getByTestId('account-7-second-key-client_secret'), {
                target: { value: SECRET }
            });

            await sendForm(screen.getByTestId('account-7-second'));

            await waitFor(() =>
                expect(screen.getByTestId('account-7-second-key-client_secret-field')).toHaveTextContent(
                    'ответил «invalid_client»'
                )
            );
            expect(screen.getByTestId('account-7-second-key-client_secret-field')).not.toHaveTextContent('{text}');
            expect(screen.getByTestId('account-7-second-key-client_id')).toHaveValue('1@x');
            expect(screen.getByTestId('account-7-second-key-client_secret')).toHaveValue(SECRET);
        });

        it('replaces the key: the box that is not secret starts with the shown value, the steps are folded and no secret is shown', async () => {
            const account = accountOf({
                marketplace: SECOND_KEY_MARKETPLACE.code,
                secondKey: secondKeyOf()
            });
            render(KeyForm, {
                props: {
                    lang: 'ru',
                    marketplace: SECOND_KEY_MARKETPLACE,
                    account,
                    second: true,
                    id: 'account-7-second',
                    onSaved: vi.fn()
                }
            });

            expect(screen.getByTestId('account-7-second-key-client_id')).toHaveValue(SECOND_KEY_SHOWN);
            expect(screen.getByTestId('account-7-second-key-client_secret')).toHaveValue('');
            expect((screen.getByTestId('account-7-second-steps') as HTMLDetailsElement).open).toBe(false);
        });
    });
});
