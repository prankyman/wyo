import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { FOURTH_MARKETPLACE_CODE, FOURTH_MARKETPLACE_NAME, MARKETPLACE_CODE } from '$test/support/marketplaces';
import { controlMarkOf, moneyFileLoadedOf, reportAccountOf, reportDocumentOf } from '$test/support/profit';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { post: vi.fn() }
}));

import { api, type TApiResult } from '$lib/api/api';
import type { TMoneyFileLoaded } from './types';
import MoneyFileUpload from './MoneyFileUpload.svelte';

const post = vi.mocked(api.post);

afterEach(() => {
    post.mockReset();
});

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');
const loaded = (answer: TMoneyFileLoaded = moneyFileLoadedOf()): TApiResult<unknown> => ({ ok: true, data: answer });
const refused = (code: string, params?: Record<string, unknown>): TApiResult<unknown> => ({
    ok: false,
    status: 422,
    refusal: { code, params }
});
const xlsx = (name: string) => new File([new Uint8Array([80, 75, 3, 4])], name);

const props = (change: Partial<Parameters<typeof render<typeof MoneyFileUpload>>[1]> = {}) => ({
    lang: 'ru' as const,
    accounts: [reportAccountOf()],
    onLoaded: vi.fn(),
    dataTest: 'up',
    ...change
});

async function choose(...files: File[]): Promise<void> {
    await fireEvent.change(screen.getByTestId('up-picker'), { target: { files } });
}

/** The button «Загрузить финансовый отчёт»: the owner chooses the reports downloaded from the cabinet, wyo takes them one at a time. */
describe('MoneyFileUpload', () => {
    it('keeps the button off until a file is chosen, then sends the file alone to the account and says in full that it was loaded and that its sum agrees', async () => {
        post.mockResolvedValue(loaded());
        const onLoaded = vi.fn();
        render(MoneyFileUpload, { props: props({ onLoaded }) });

        // The block carries its own name, so a page finds the button, the picker and the answers inside it.
        expect(within(screen.getByTestId('up')).getByTestId('up-load')).toBeDisabled();
        expect(screen.queryByTestId('up-account')).toBeNull();
        expect(screen.getByTestId('up-load')).toHaveTextContent('Загрузить финансовый отчёт');

        await choose(xlsx('report.xlsx'));
        await fireEvent.click(screen.getByTestId('up-load'));

        await waitFor(() => expect(screen.getByTestId('up-answer-0')).toBeInTheDocument());
        expect(post).toHaveBeenCalledTimes(1);
        expect(post).toHaveBeenCalledWith('/api/v1/accounts/7/money/file', {
            name: 'report.xlsx',
            content: 'UEsDBA=='
        });
        expect(screen.getByTestId('up-answer-0-name')).toHaveTextContent('report.xlsx');
        expect(spaced(screen.getByTestId('up-answer-0-text').textContent)).toBe(
            'Отчёт № 001 от 11.09.2024 загружен: 6 786 заказов, перечислено 48 216 003,75 ₽'
        );
        expect(within(screen.getByTestId('up-answer-0')).getByTestId('up-answer-0-mark')).toHaveTextContent('Сходится');
        expect(onLoaded).toHaveBeenCalledTimes(1);
        expect(screen.queryByTestId('up-picker-list')).toBeNull();
    });

    it('says by how much a report’s sum differs from what its marketplace paid, and lists the kinds of rows wyo does not know and the orders it could not match', async () => {
        post.mockResolvedValue(
            loaded(
                moneyFileLoadedOf({
                    orders: 1,
                    unknown: ['Новая услуга', 'Ещё одна'],
                    document: reportDocumentOf({
                        mark: controlMarkOf({ state: 'differs', difference: 10000 }),
                        unmatched: [{ order: '804211150', how: 'no_account' }]
                    })
                })
            )
        );
        render(MoneyFileUpload, { props: props() });

        await choose(xlsx('report.xlsx'));
        await fireEvent.click(screen.getByTestId('up-load'));

        await waitFor(() => expect(screen.getByTestId('up-answer-0')).toBeInTheDocument());
        expect(spaced(screen.getByTestId('up-answer-0-text').textContent)).toContain('загружен: 1 заказ, перечислено');
        expect(screen.getByTestId('up-answer-0-mark')).toHaveTextContent('Не сходится на 100 ₽');
        expect(spaced(screen.getByTestId('up-answer-0-unknown').textContent)).toContain(
            `${FOURTH_MARKETPLACE_NAME} назвал строки, которых wyo не знает: Новая услуга, Ещё одна; они посчитаны в группе «Прочее»`
        );
        expect(spaced(screen.getByTestId('up-answer-0-unmatched').textContent)).toContain(
            'заказ 804211150 не найден в wyo — возможно, он из магазина, токен которого не добавлен'
        );
    });

    it('words a refusal of the file with the marketplace’s own text, names what is wrong and does not call the page to read again', async () => {
        post.mockResolvedValue(refused('report_no_column', { column: 'Долг продавца' }));
        const onLoaded = vi.fn();
        render(MoneyFileUpload, {
            props: props({ accounts: [reportAccountOf({ marketplace: FOURTH_MARKETPLACE_CODE })], onLoaded })
        });

        await choose(xlsx('report.xlsx'));
        await fireEvent.click(screen.getByTestId('up-load'));

        await waitFor(() => expect(screen.getByTestId('up-answer-0-refusal')).toBeInTheDocument());
        expect(spaced(screen.getByTestId('up-answer-0-refusal').textContent)).toContain(
            `В файле нет столбца «Долг продавца», который есть в финансовом отчёте ${FOURTH_MARKETPLACE_NAME}а`
        );
        expect(screen.queryByTestId('up-answer-0-text')).toBeNull();
        expect(onLoaded).not.toHaveBeenCalled();
    });

    it('sends the files one after another and answers each under its own name as soon as it is answered, then tells the page once', async () => {
        const first = Promise.withResolvers<TApiResult<unknown>>();
        post.mockReturnValueOnce(first.promise);
        post.mockResolvedValueOnce(refused('not_a_report'));
        const onLoaded = vi.fn();
        render(MoneyFileUpload, {
            props: props({ accounts: [reportAccountOf({ marketplace: FOURTH_MARKETPLACE_CODE })], onLoaded })
        });

        await choose(xlsx('one.xlsx'), xlsx('two.xlsx'));
        expect(within(screen.getByTestId('up-picker-list')).getAllByRole('listitem')).toHaveLength(2);
        await fireEvent.click(screen.getByTestId('up-load'));

        await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
        expect(post.mock.calls[0][1]).toMatchObject({ name: 'one.xlsx' });
        expect(screen.getByTestId('up-load')).toHaveAttribute('aria-busy', 'true');
        expect(screen.queryByTestId('up-answer-0')).toBeNull();

        first.resolve(loaded());
        await waitFor(() => expect(screen.getByTestId('up-answer-1-refusal')).toBeInTheDocument());

        expect(post).toHaveBeenCalledTimes(2);
        expect(post.mock.calls[1][1]).toMatchObject({ name: 'two.xlsx' });
        expect(screen.getByTestId('up-answer-0-name')).toHaveTextContent('one.xlsx');
        expect(screen.getByTestId('up-answer-0-text')).toBeInTheDocument();
        expect(screen.getByTestId('up-answer-1-name')).toHaveTextContent('two.xlsx');
        expect(spaced(screen.getByTestId('up-answer-1-refusal').textContent)).toContain(
            `Это не финансовый отчёт ${FOURTH_MARKETPLACE_NAME}а`
        );
        expect(onLoaded).toHaveBeenCalledTimes(1);
        expect(screen.getByTestId('up-load')).not.toHaveAttribute('aria-busy');
    });

    it('with several accounts asks «В аккаунт», starts at the first and sends to the one chosen', async () => {
        post.mockResolvedValue(loaded());
        render(MoneyFileUpload, {
            props: props({
                accounts: [reportAccountOf({ id: 7, name: 'Первый' }), reportAccountOf({ id: 9, name: 'Второй' })]
            })
        });

        const select = screen.getByTestId('up-account');
        expect(screen.getByText('В аккаунт')).toBeInTheDocument();
        expect(
            within(select)
                .getAllByRole('option')
                .map((option) => option.textContent)
        ).toEqual(['Первый', 'Второй']);
        expect(select).toHaveValue('7');

        await fireEvent.change(select, { target: { value: '9' } });
        await choose(xlsx('report.xlsx'));
        await fireEvent.click(screen.getByTestId('up-load'));

        await waitFor(() => expect(post).toHaveBeenCalledTimes(1));
        expect(post.mock.calls[0][0]).toBe('/api/v1/accounts/9/money/file');
    });

    it('opens the marketplace’s own words of where the report is, and offers none for a marketplace that has no such words', async () => {
        const { unmount } = render(MoneyFileUpload, {
            props: props({ accounts: [reportAccountOf({ marketplace: FOURTH_MARKETPLACE_CODE })] })
        });

        expect(screen.queryByTestId('up-where-text')).toBeNull();
        await fireEvent.click(screen.getByTestId('up-where'));
        expect(screen.getByTestId('up-where-text')).toHaveTextContent(
            `В кабинете ${FOURTH_MARKETPLACE_NAME}а откройте «Финансы» → «Финансовые отчёты»`
        );
        await fireEvent.click(screen.getByTestId('up-where'));
        expect(screen.queryByTestId('up-where-text')).toBeNull();
        unmount();

        render(MoneyFileUpload, { props: props({ accounts: [reportAccountOf({ marketplace: MARKETPLACE_CODE })] }) });
        expect(screen.queryByTestId('up-where')).toBeNull();
    });
});
