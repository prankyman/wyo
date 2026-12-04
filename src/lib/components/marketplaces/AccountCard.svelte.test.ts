import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
    accountOf,
    FOURTH_MARKETPLACE,
    FOURTH_MARKETPLACE_CODE,
    FOURTH_MARKETPLACE_NAME,
    MARKETPLACE,
    moneyReadingOf,
    salesReadingOf,
    MARKETPLACE_NAME,
    PACKING_MARKETPLACE,
    SECOND_KEY_MARKETPLACE,
    SECOND_MARKETPLACE,
    SECOND_MARKETPLACE_CODE,
    secondKeyOf,
    SECOND_MARKETPLACE_NAME,
    THIRD_MARKETPLACE,
    THIRD_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { advertisingReadingOf, moneyFileLoadedOf } from '$test/support/profit';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), patch: vi.fn(), delete: vi.fn() }
}));

import { api } from '$lib/api/api';
import { meta } from '$lib/stores/meta.svelte';
import AccountCard from './AccountCard.svelte';

const get = vi.mocked(api.get);
const post = vi.mocked(api.post);
const del = vi.mocked(api.delete);

// The connection to a fulfilment centre is switched on, as its browser specs start it; the case of the switch off, as in every
// release, says so.
beforeEach(() => {
    meta.fulfilmentCentre = true;
});
afterEach(() => {
    get.mockReset();
    post.mockReset();
    del.mockReset();
    meta.reset();
});

const props = (change: Partial<Parameters<typeof accountOf>[0]> = {}) => ({
    lang: 'ru' as const,
    account: accountOf(change),
    marketplace: MARKETPLACE,
    onChanged: vi.fn(),
    onDeleted: vi.fn()
});

/** An account of the second adapter: its key has a field that is not secret, and its orders come with their own deadline. */
const secondProps = (change: Partial<Parameters<typeof accountOf>[0]> = {}) => ({
    ...props({
        marketplace: SECOND_MARKETPLACE_CODE,
        keyFields: [{ name: 'client_id', value: '1234567' }],
        ...change
    }),
    marketplace: SECOND_MARKETPLACE
});

/** An account of the third adapter: a cabinet of several shops whose marketplace sends notifications. */
const thirdProps = (change: Partial<Parameters<typeof accountOf>[0]> = {}) => ({
    ...props({
        marketplace: THIRD_MARKETPLACE_CODE,
        keyLast4: 'q7r8',
        keyType: undefined,
        keyExpiresAt: undefined,
        ...change
    }),
    marketplace: THIRD_MARKETPLACE
});

/** An account of the fourth adapter: it gives no list of the seller's warehouses, they are learned from its orders. */
const fourthProps = (change: Partial<Parameters<typeof accountOf>[0]> = {}) => ({
    ...props({
        marketplace: FOURTH_MARKETPLACE_CODE,
        keyLast4: 'm9n0',
        keyType: undefined,
        keyExpiresAt: undefined,
        ...change
    }),
    marketplace: FOURTH_MARKETPLACE
});

/** One marketplace account on «Маркетплейсы»: what its key and its readings say, and what the owner can do with it. */
describe('AccountCard', () => {
    it('draws the marketplace, the name, the state and the facts, the key only by its last four characters', () => {
        render(AccountCard, {
            props: props({ lastRefusal: { code: 'key_refused', at: '2026-11-18T11:00:00', status: 401 } })
        });

        const card = screen.getByTestId('account-card');
        expect(card).toHaveAttribute('data-account-id', '7');
        expect(within(card).getByTestId('account-mark')).toHaveTextContent(MARKETPLACE_NAME);
        expect(within(card).getByTestId('account-name')).toHaveTextContent('Магазин одежды');
        expect(within(card).getByTestId('account-state')).toHaveTextContent('Работает');
        expect(within(card).getByTestId('account-facts-seller')).toHaveTextContent('ИП Иванов');
        expect(within(card).getByTestId('account-facts-key')).toHaveTextContent('заканчивается на a1b2');
        expect(within(card).getByTestId('account-facts-access')).toHaveTextContent('чтение и запись');
        expect(within(card).getByTestId('account-facts-expires')).toHaveTextContent('16 мая 2027');
        expect(within(card).getByTestId('account-facts-lastSuccess')).toHaveTextContent('18 нояб. 2026');
        expect(within(card).getByTestId('account-facts-lastRefusal')).toHaveTextContent(
            'Маркетплейс не принял этот ключ'
        );
        expect(within(card).getByTestId('account-facts-deadlineHours')).toHaveTextContent('48 ч после создания заказа');
        expect(within(card).getByTestId('account-replace-open')).toHaveTextContent('Заменить ключ');
        expect(within(card).getByTestId('account-change-open')).toHaveTextContent('Изменить');
        expect(within(card).queryByTestId('account-note-test')).toBeNull();
        expect(within(card).queryByTestId('account-delete')).toBeNull();
    });

    it('words the last refusal with the status the marketplace answered', () => {
        render(AccountCard, {
            props: props({ lastRefusal: { code: 'request_refused', at: '2026-11-18T11:00:00', status: 400 } })
        });

        const refusal = screen.getByTestId('account-facts-lastRefusal');
        expect(refusal).toHaveTextContent('Маркетплейс не принял один запрос wyo и ответил кодом 400.');
        expect(refusal).not.toHaveTextContent('{status}');
    });

    it('says that a test key reads only the sandbox, and what a missing category hides', () => {
        render(AccountCard, { props: props({ test: true, missingCategories: ['statistics', 'nobody_worded'] }) });

        expect(screen.getByTestId('account-note-test')).toHaveTextContent('только к песочнице маркетплейса');
        expect(screen.getByTestId('account-note-missing-statistics')).toHaveTextContent('нет категории «Статистика»');
        expect(screen.getByTestId('account-note-missing-nobody_worded')).toHaveTextContent(
            'нет категории «nobody_worded»'
        );
    });

    it('says in the marketplace’s own words what a token without the categories «Контент» and «Аналитика» hides from the page «Остатки»', () => {
        render(AccountCard, { props: props({ missingCategories: ['content', 'analytics'] }) });

        expect(screen.getByTestId('account-note-missing-content')).toHaveTextContent(
            'Без категории «Контент» wyo не видит товары и остатки ваших складов'
        );
        expect(screen.getByTestId('account-note-missing-analytics')).toHaveTextContent(
            'Без категории «Аналитика» wyo не видит остатки на складах'
        );
    });

    it.each([
        ['reads the sales of an account whose key lacks nothing they need', props(), 'Читаются раз в 30 минут'],
        [
            'reads the sales of a key that lacks only what other readings need',
            props({ missingCategories: ['content'] }),
            'Читаются раз в 30 минут'
        ],
        [
            'reads the sales partly of a key that lacks a category of them',
            props({ missingCategories: ['statistics'] }),
            'Читаются не полностью: что именно скрыто, написано ниже'
        ],
        [
            'reads no sales of a test key whose marketplace has no test mode for them',
            props({ test: true }),
            'Не читаются: почему, написано ниже'
        ]
    ])('draws the line «Продажи» with its «?»: wyo %s', (_case, cardProps, value) => {
        render(AccountCard, { props: cardProps });

        expect(screen.getByTestId('account-facts-sales')).toHaveTextContent(value);
        expect(screen.getByTestId('account-facts-sales-help-button').getAttribute('aria-label')).toContain(
            'wyo читает их у маркетплейса раз в 30 минут, только читает'
        );
    });

    it.each([
        ['reads no sales', { reads: false, read: false }, 'Не читаются: почему, написано ниже'],
        ['has read nothing yet', { read: false }, 'Ещё не прочитано: wyo читает продажи раз в 30 минут'],
        [
            'is still reading the past months',
            { historyDone: false, historyReadBackTo: '2026-05-10T12:00:00' },
            'wyo читает продажи за прошлые месяцы: прочитаны месяцы до мая 2026 года. Это займёт несколько часов, потому что маркетплейсы разрешают читать понемногу'
        ],
        ['has read everything', {}, 'Читаются раз в 30 минут']
    ])('says on the line «Продажи», from the account’s own reading, that wyo %s', (_case, reading, value) => {
        render(AccountCard, { props: props({ sales: salesReadingOf(reading) }) });

        expect(screen.getByTestId('account-facts-sales')).toHaveTextContent(value);
        expect(screen.queryByTestId('account-note-sales-history-stopped')).toBeNull();
    });

    it('quotes the marketplace’s own words when it refused the older sales, and says the new ones are read as usual', () => {
        render(AccountCard, {
            props: props({
                sales: salesReadingOf({
                    historyDone: false,
                    historyStoppedCode: 'too_old',
                    historyStoppedText: 'Данные старше 90 дней недоступны',
                    historyReadBackTo: '2026-05-10T12:00:00'
                })
            })
        });

        expect(screen.getByTestId('account-facts-sales')).toHaveTextContent('Читаются раз в 30 минут');
        expect(screen.getByTestId('account-note-sales-history-stopped')).toHaveTextContent(
            'Маркетплейс отказался отдать более старые продажи и ответил: «Данные старше 90 дней недоступны». Новые продажи wyo читает как обычно'
        );
    });

    it.each([
        ['has read nothing yet', props(), 'Ещё не прочитаны: wyo читает их раз в сутки'],
        [
            'reads no financial reports',
            props({ money: moneyReadingOf({ reads: false, readAt: undefined }) }),
            'Не читаются: почему, написано ниже'
        ],
        [
            'reads them partly, because the key lacks the category of them',
            props({ money: moneyReadingOf(), missingCategories: ['finance'] }),
            'Читаются не полностью: что именно скрыто, написано ниже'
        ],
        [
            'read the recent ones and is still reading the past months',
            props({ money: moneyReadingOf({ historyDone: false, historyLeft: 21 }) }),
            'Читаются раз в сутки, последний раз 18 нояб. 2026 г., 12:00. wyo ещё читает прошлые отчёты: остался 21 документ'
        ],
        [
            'is still reading the past months and has a few documents left',
            props({ money: moneyReadingOf({ historyDone: false, historyLeft: 3 }) }),
            'осталось 3 документа'
        ],
        [
            'has read everything',
            props({ money: moneyReadingOf() }),
            'Читаются раз в сутки, последний раз 18 нояб. 2026 г., 12:00'
        ]
    ])('draws the line «Финансовые отчёты» with its «?»: wyo %s', (_case, cardProps, value) => {
        render(AccountCard, { props: cardProps });

        expect(screen.getByTestId('account-facts-money')).toHaveTextContent(value);
        expect(screen.getByTestId('account-facts-money-help-button').getAttribute('aria-label')).toContain(
            'wyo читает их у маркетплейса раз в сутки, только читает'
        );
    });

    it('quotes the marketplace’s own words when it refused the older financial reports, and says the new ones are read as usual', () => {
        render(AccountCard, {
            props: props({
                money: moneyReadingOf({
                    historyDone: false,
                    historyStoppedCode: 'money.too_old',
                    historyStoppedText: 'Данные старше 90 дней недоступны'
                })
            })
        });

        expect(screen.getByTestId('account-facts-money')).toHaveTextContent('Читаются раз в сутки');
        expect(screen.getByTestId('account-note-money-history-stopped')).toHaveTextContent(
            'Маркетплейс отказался отдать более старые финансовые отчёты и ответил: «Данные старше 90 дней недоступны». Новые отчёты wyo читает как обычно'
        );
    });

    it('shows the note of a financial category the key lacks in the marketplace’s own words', () => {
        render(AccountCard, { props: props({ missingCategories: ['finance'] }) });

        expect(screen.getByTestId('account-note-missing-finance')).toHaveTextContent('Без категории «Финансы»');
    });

    describe('for a marketplace whose sales, money documents and advertising are not read', () => {
        const noReading = {
            sales: salesReadingOf({ marketplace: FOURTH_MARKETPLACE_CODE, reads: false, read: false }),
            money: moneyReadingOf({ marketplace: FOURTH_MARKETPLACE_CODE, reads: false }),
            advertising: advertisingReadingOf({ reads: false })
        };

        it('says why under the lines «Продажи», «Финансовые отчёты» and «Реклама», which point to it', () => {
            render(AccountCard, { props: fourthProps(noReading) });

            expect(screen.getByTestId('account-note-no-sales')).toHaveTextContent(
                'Продажи этого аккаунта wyo сейчас не читает'
            );
            expect(screen.getByTestId('account-note-no-sales')).toHaveTextContent(
                'прибыль по его заказам не считается'
            );
            expect(screen.getByTestId('account-facts-sales')).toHaveTextContent('Не читаются: почему, написано ниже');
            expect(screen.getByTestId('account-facts-money')).toHaveTextContent('Не читаются: почему, написано ниже');
            expect(screen.getByTestId('account-facts-advertising')).toHaveTextContent(
                'Не читается: почему, написано ниже'
            );
        });

        it('says nothing for a test account, which has its own notes', () => {
            render(AccountCard, { props: fourthProps({ ...noReading, test: true }) });

            expect(screen.queryByTestId('account-note-no-sales')).toBeNull();
        });

        it('says nothing when the sales are read', () => {
            render(AccountCard, {
                props: fourthProps({ sales: salesReadingOf({ marketplace: FOURTH_MARKETPLACE_CODE }) })
            });

            expect(screen.queryByTestId('account-note-no-sales')).toBeNull();
        });

        it('says nothing for a marketplace that has no such text', () => {
            render(AccountCard, { props: props({ sales: salesReadingOf({ reads: false, read: false }) }) });

            expect(screen.queryByTestId('account-note-no-sales')).toBeNull();
        });
    });

    it('says under the line «Продажи» that a test key shows no sales, and still says that it reads only the sandbox', () => {
        render(AccountCard, { props: props({ test: true }) });

        expect(screen.getByTestId('account-note-test-no-sales')).toHaveTextContent(
            `Тестовый ключ не показывает продажи: у ${MARKETPLACE_NAME} для них нет тестового режима.`
        );
        expect(screen.getByTestId('account-note-test')).toHaveTextContent('только к песочнице маркетплейса');
    });

    it('says «ещё не было» before the first reading, and names no seller, end day or refusal it does not know', () => {
        render(AccountCard, {
            props: props({
                lastSuccessAt: undefined,
                sellerName: undefined,
                keyExpiresAt: undefined,
                lastRefusal: undefined
            })
        });

        expect(screen.getByTestId('account-facts-lastSuccess')).toHaveTextContent('ещё не было');
        expect(screen.queryByTestId('account-facts-seller')).toBeNull();
        expect(screen.queryByTestId('account-facts-expires')).toBeNull();
        expect(screen.queryByTestId('account-facts-lastRefusal')).toBeNull();
    });

    it('checks the key at once and hands the page the account as it now stands', async () => {
        const checked = accountOf({ state: 'key_refused' });
        post.mockResolvedValue({ ok: true, data: checked });
        const shown = props();
        render(AccountCard, { props: shown });

        await fireEvent.click(screen.getByTestId('account-check'));

        await waitFor(() => expect(shown.onChanged).toHaveBeenCalledExactlyOnceWith(checked));
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/accounts/7/check', {});
        expect(screen.getByTestId('account-answer-saved')).toHaveTextContent('Ключ проверен');
    });

    it.each([
        ['switches a working account off', 'working', 'account-disable', '/api/v1/accounts/7/disable'],
        ['switches an account off by the owner on again', 'disabled', 'account-enable', '/api/v1/accounts/7/enable']
    ] as const)('%s', async (_case, state, button, path) => {
        post.mockResolvedValue({ ok: true, data: accountOf() });
        const shown = props({ state });
        render(AccountCard, { props: shown });

        await fireEvent.click(screen.getByTestId(button));

        await waitFor(() => expect(shown.onChanged).toHaveBeenCalledOnce());
        expect(post).toHaveBeenCalledExactlyOnceWith(path, {});
    });

    it('words a refusal of a press under the buttons', async () => {
        post.mockResolvedValue({ ok: false, status: 502, refusal: { code: 'no_connection' } });
        render(AccountCard, { props: props() });

        await fireEvent.click(screen.getByTestId('account-check'));

        await waitFor(() =>
            expect(screen.getByTestId('account-answer-error')).toHaveTextContent('не смогла связаться с маркетплейсом')
        );
    });

    it('deletes an account no order came from, after the owner confirms it in a window', async () => {
        del.mockResolvedValue({ ok: true, data: undefined });
        const shown = props({ hasOrders: false });
        render(AccountCard, { props: shown });

        await fireEvent.click(screen.getByTestId('account-delete'));
        expect(screen.getByTestId('account-delete-window')).toHaveTextContent('Удалить аккаунт «Магазин одежды»?');
        expect(del).not.toHaveBeenCalled();
        await fireEvent.click(screen.getByTestId('account-delete-window-confirm'));

        await waitFor(() => expect(shown.onDeleted).toHaveBeenCalledExactlyOnceWith(7));
        expect(del).toHaveBeenCalledExactlyOnceWith('/api/v1/accounts/7');
    });

    it('shows the fields of the key that are not secret in full with their names, beside the secret one’s last four characters', () => {
        render(AccountCard, { props: secondProps({ keyLast4: 'zz99' }) });

        expect(screen.getByTestId('account-mark')).toHaveTextContent(SECOND_MARKETPLACE_NAME);
        expect(screen.getByTestId('account-facts-key_client_id')).toHaveTextContent('1234567');
        expect(screen.getByTestId('account-facts-key_client_id-help-button')).toBeInTheDocument();
        expect(screen.getByText('Client ID')).toBeInTheDocument();
        expect(screen.getByTestId('account-facts-key')).toHaveTextContent('заканчивается на zz99');
    });

    it('claims no right of the key while the connection is switched off, for a marketplace the exchange writes to too', () => {
        meta.fulfilmentCentre = false;
        render(AccountCard, { props: props() });

        expect(screen.getByTestId('account-facts-key')).toBeInTheDocument();
        expect(screen.queryByTestId('account-facts-access')).toBeNull();
    });

    it('claims no right of the key for a marketplace that is only read, whose key does not say whether it may write', () => {
        render(AccountCard, { props: secondProps() });

        expect(screen.queryByTestId('account-facts-access')).toBeNull();
    });

    it('says that the key of a marketplace that takes part in the exchange only reads, and names the level to add in the marketplace’s own words', () => {
        render(AccountCard, {
            props: {
                ...secondProps({ readOnly: true, missingCategories: ['posting_fbs_write'] }),
                marketplace: PACKING_MARKETPLACE
            }
        });

        expect(screen.getByTestId('account-facts-access')).toHaveTextContent('только чтение');
        expect(screen.getByTestId('account-note-missing-posting_fbs_write')).toHaveTextContent(
            'нет уровня доступа «Posting FBS»'
        );
        expect(screen.getByTestId('account-note-missing-posting_fbs_write')).toHaveTextContent('Заменить ключ');
    });

    it('draws no fact of a key field for an account whose key has none that is not secret', () => {
        render(AccountCard, { props: props() });

        expect(screen.queryByTestId('account-facts-key_client_id')).toBeNull();
    });

    it('says in the marketplace’s own words what a key without a level of access hides, and has no note of a test key', () => {
        render(AccountCard, {
            props: secondProps({ missingCategories: ['posting_fbo', 'product', 'seller_info'] })
        });

        expect(screen.getByTestId('account-note-missing-posting_fbo')).toHaveTextContent(
            'нет уровня доступа «Posting FBO»'
        );
        expect(screen.getByTestId('account-note-missing-product')).toHaveTextContent(
            'нет уровня доступа «Product read-only»'
        );
        expect(screen.getByTestId('account-note-missing-seller_info')).toHaveTextContent('сведениям о вашей компании');
        expect(screen.queryByTestId('account-note-test')).toBeNull();
    });

    it('says in the marketplace’s own words what a key without access to the list of products and to the stock hides from the page «Остатки», and that the orders stay', () => {
        render(AccountCard, {
            props: secondProps({ missingCategories: ['product', 'product_list', 'stock_fbs', 'stock_fbo'] })
        });

        expect(screen.getByTestId('account-note-missing-product')).toHaveTextContent(
            'названия товаров на странице «Остатки»'
        );
        expect(screen.getByTestId('account-note-missing-product_list')).toHaveTextContent(
            'нет доступа к списку товаров'
        );
        expect(screen.getByTestId('account-note-missing-stock_fbs')).toHaveTextContent(
            'остаткам на складах, с которых вы сами отгружаете заказы'
        );
        expect(screen.getByTestId('account-note-missing-stock_fbo')).toHaveTextContent(
            `остаткам на складах ${SECOND_MARKETPLACE_NAME} (FBO)`
        );
        for (const category of ['product_list', 'stock_fbs', 'stock_fbo']) {
            expect(screen.getByTestId(`account-note-missing-${category}`)).toHaveTextContent(
                'Заказы это не затрагивает'
            );
            expect(screen.getByTestId(`account-note-missing-${category}`)).toHaveTextContent('Заменить ключ');
        }
    });

    it.each([
        [1, 'У аккаунта 1 склад, с которого'],
        [2, 'У аккаунта 2 склада, с которых'],
        [5, 'У аккаунта 5 складов, с которых']
    ] as const)(
        'says how many warehouses the seller delivers from itself, whose orders are not read: %i',
        (count, sentence) => {
            render(AccountCard, { props: secondProps({ sellerDeliversWarehouses: count }) });

            expect(screen.getByTestId('account-note-seller-delivers')).toHaveTextContent(sentence);
            expect(screen.getByTestId('account-note-seller-delivers')).toHaveTextContent(
                'адреса покупателей никогда не хранит'
            );
        }
    );

    it('says nothing of such warehouses when there are none', () => {
        render(AccountCard, { props: secondProps({ sellerDeliversWarehouses: undefined }) });

        expect(screen.queryByTestId('account-note-seller-delivers')).toBeNull();
    });

    it('shows the hours to hand an order over only for a marketplace that does not give each order its own deadline', () => {
        const { unmount } = render(AccountCard, { props: props() });
        expect(screen.getByTestId('account-facts-deadlineHours')).toHaveTextContent('48 ч после создания заказа');
        unmount();

        render(AccountCard, { props: secondProps() });
        expect(screen.queryByTestId('account-facts-deadlineHours')).toBeNull();
    });

    it('words the last refusal in the marketplace’s own words, and in the general ones for a code nobody described', () => {
        const { unmount } = render(AccountCard, {
            props: secondProps({ lastRefusal: { code: 'key_deactivated', at: '2026-11-18T11:00:00' } })
        });
        expect(screen.getByTestId('account-facts-lastRefusal')).toHaveTextContent('Api-key is deactivated');
        unmount();

        render(AccountCard, {
            props: secondProps({ lastRefusal: { code: 'never_heard_of_it', at: '2026-11-18T11:00:00' } })
        });
        expect(screen.getByTestId('account-facts-lastRefusal')).toHaveTextContent('у wyo нет описания этого отказа');
    });

    it.each([
        ['forbidden', `${FOURTH_MARKETPLACE_NAME} запретил этому токену часть чтения`],
        ['get_refused', `${FOURTH_MARKETPLACE_NAME} отказался отдать несколько заказов одним запросом`]
    ])(
        'quotes the marketplace’s own words of the last refusal «%s», and never prints the place of words that were not given',
        (code, start) => {
            const { unmount } = render(AccountCard, {
                props: fourthProps({
                    lastRefusal: { code, at: '2026-11-18T11:00:00', status: 403, words: 'Нет доступа к методу' }
                })
            });
            const given = screen.getByTestId('account-facts-lastRefusal');
            expect(given).toHaveTextContent(start);
            expect(given).toHaveTextContent('«Нет доступа к методу»');
            unmount();

            render(AccountCard, {
                props: fourthProps({ lastRefusal: { code, at: '2026-11-18T11:00:00', status: 403 } })
            });
            const notGiven = screen.getByTestId('account-facts-lastRefusal');
            expect(notGiven).toHaveTextContent(start);
            expect(notGiven).toHaveTextContent('не назвал причину');
            expect(notGiven.textContent).not.toContain('{');
        }
    );

    it('draws the list of shops under the facts when the account has shops, and none when it has none', () => {
        const shops = [
            { number: '21001', name: 'Одежда на Ленина', scheme: 'FBS', apiOff: false, inactive: false },
            { number: '21002', name: 'Склад курьеров', scheme: 'FBY', apiOff: true, inactive: false }
        ];
        const { unmount } = render(AccountCard, { props: thirdProps({ shops }) });

        expect(within(screen.getByTestId('account-card')).getByTestId('account-shops')).toBeInTheDocument();
        expect(screen.getByTestId('account-shops-api-off-21002')).toBeInTheDocument();
        unmount();

        render(AccountCard, { props: thirdProps() });
        expect(screen.queryByTestId('account-shops')).toBeNull();
    });

    describe('for a marketplace that gives no list of the seller’s warehouses', () => {
        const learnedWarehouses = [
            { number: '7001', name: 'Север', fromOrder: '2026-12-03T12:00:00' },
            { number: '7002', name: 'Одежда на Ленина', shop: '21001', fromOrder: '2026-12-04T09:30:00' }
        ];
        const shops = [
            { number: '21001', name: 'Одежда на Ленина', scheme: 'pickup', apiOff: false, inactive: false },
            { number: '21002', name: 'Склад курьеров', scheme: 'pickup', apiOff: false, inactive: true }
        ];

        it('draws the warehouses learned from orders and says why the list grows only with orders', () => {
            render(AccountCard, { props: fourthProps({ learnedWarehouses, shops }) });

            const list = within(screen.getByTestId('account-learned-warehouses')).getAllByRole('listitem');
            expect(list).toHaveLength(2);
            expect(list[0]).toHaveTextContent('Север');
            expect(screen.getByTestId('account-learned-warehouses-shop-7002')).toHaveTextContent(
                'Место магазина «Одежда на Ленина»'
            );
            expect(screen.getByTestId('account-note-learned-warehouses')).toHaveTextContent(
                'склад появляется в wyo после первого заказа с него'
            );
        });

        it('says it, and draws no list, while no warehouse has been learned', () => {
            render(AccountCard, { props: fourthProps() });

            expect(screen.getByTestId('account-note-learned-warehouses')).toBeInTheDocument();
            expect(screen.queryByTestId('account-learned-warehouses')).toBeNull();
        });

        it('gives the shop list what it needs to say that the stock of a shop waits for its first order', () => {
            render(AccountCard, { props: fourthProps({ learnedWarehouses, shops }) });

            expect(screen.queryByTestId('account-shops-stock-pending-21001')).toBeNull();
            expect(screen.getByTestId('account-shops-stock-pending-21002')).toBeInTheDocument();
            expect(screen.getByTestId('account-shops-inactive-21002')).toBeInTheDocument();
        });

        it('says which schemes it reads, in the marketplace’s own words', () => {
            render(AccountCard, { props: fourthProps() });

            expect(screen.getByTestId('account-note-schemes')).toHaveTextContent(
                'wyo читает заказы двух схем Мегамаркета'
            );
            expect(screen.getByTestId('account-mark')).toHaveTextContent(FOURTH_MARKETPLACE_NAME);
        });

        it('says in the marketplace’s own words what the missing list of shops hides, and that the orders stay', () => {
            render(AccountCard, { props: fourthProps({ missingCategories: ['shops'] }) });

            expect(screen.getByTestId('account-note-missing-shops')).toHaveTextContent(
                'не даёт этому токену список ваших магазинов'
            );
        });
    });

    it('draws neither the learned warehouses nor their notes for a marketplace that lists its warehouses itself', () => {
        render(AccountCard, {
            props: props({
                learnedWarehouses: [{ number: '7001', name: 'Север', fromOrder: '2026-12-03T12:00:00' }]
            })
        });

        expect(screen.queryByTestId('account-learned-warehouses')).toBeNull();
        expect(screen.queryByTestId('account-note-learned-warehouses')).toBeNull();
        expect(screen.queryByTestId('account-note-schemes')).toBeNull();
    });

    it('draws the notification address under the facts when the account has one, and none when it has none', () => {
        const { unmount } = render(AccountCard, {
            props: thirdProps({ notifications: { path: '/hooks/marketplace/k3x9Q2mZp7', state: 'waiting' } })
        });

        expect(screen.getByTestId('account-notifications-address')).toHaveTextContent(
            `${window.location.origin}/hooks/marketplace/k3x9Q2mZp7`
        );
        expect(screen.getByTestId('account-notifications-state')).toHaveTextContent('Уведомления не подключены');
        unmount();

        render(AccountCard, { props: thirdProps() });
        expect(screen.queryByTestId('account-notifications')).toBeNull();
    });

    it.each([
        [3, '3'],
        [1, '1']
    ] as const)(
        'counts the warehouses a courier takes orders from within hours, and says nothing when there are none: %i',
        (count, value) => {
            const { unmount } = render(AccountCard, { props: thirdProps({ expressWarehouses: count }) });

            expect(screen.getByTestId('account-facts-expressWarehouses')).toHaveTextContent(value);
            expect(screen.getByText('Складов Экспресс')).toBeInTheDocument();
            expect(screen.getByTestId('account-facts-expressWarehouses-help-button')).toBeInTheDocument();
            unmount();

            render(AccountCard, { props: thirdProps({ expressWarehouses: undefined }) });
            expect(screen.queryByTestId('account-facts-expressWarehouses')).toBeNull();
        }
    );

    it('says in the third marketplace’s own words what a key without the products level or the changing level hides, and why the key was refused', () => {
        render(AccountCard, {
            props: thirdProps({
                name: 'Кабинет',
                missingCategories: ['products', 'orders_write'],
                readOnly: true,
                lastRefusal: { code: 'key_revoked', at: '2026-11-18T11:00:00', status: 401 }
            })
        });

        expect(screen.getByTestId('account-mark')).toHaveTextContent(THIRD_MARKETPLACE_NAME);
        expect(screen.getByTestId('account-note-missing-products')).toHaveTextContent('Просмотр товаров и карточек');
        expect(screen.getByTestId('account-note-missing-products')).toHaveTextContent('штрихкоды');
        expect(screen.getByTestId('account-note-missing-products')).toHaveTextContent(
            'каталог товаров и остатки на складах'
        );
        expect(screen.getByTestId('account-note-missing-orders_write')).toHaveTextContent(
            'Обработка заказов и учёт товаров'
        );
        expect(screen.getByTestId('account-facts-lastRefusal')).toHaveTextContent('Api-Key token is revoked');
        expect(screen.queryByTestId('account-facts-access')).toBeNull();
        expect(screen.queryByTestId('account-facts-deadlineHours')).toBeNull();
    });

    describe('the advertising', () => {
        it.each([
            [
                'has read nothing yet',
                props({ advertising: advertisingReadingOf({ readAt: undefined }) }),
                'Ещё не прочитана'
            ],
            [
                'reads none apart from the money documents',
                props({ advertising: advertisingReadingOf({ reads: false, readAt: undefined }) }),
                'Отдельно не читается'
            ],
            [
                'cannot read it, because the key lacks the category of the promotion',
                props({ advertising: advertisingReadingOf(), missingCategories: ['promotion'] }),
                'Не читается: ключу не хватает категории, написано ниже'
            ],
            [
                'read the recent days and is still reading the past months',
                props({ advertising: advertisingReadingOf({ historyDone: false }) }),
                'wyo ещё читает прошлые дни'
            ],
            [
                'has read everything',
                props({ advertising: advertisingReadingOf({ historyDone: true, readAt: '2026-11-18T12:00:00' }) }),
                'Читается раз в сутки, последний раз 18 нояб. 2026'
            ]
        ])('draws the line «Реклама» with its «?»: wyo %s', (_case, cardProps, value) => {
            render(AccountCard, { props: cardProps });

            expect(screen.getByTestId('account-facts-advertising')).toHaveTextContent(value);
            expect(screen.getByTestId('account-facts-advertising-help-button').getAttribute('aria-label')).toContain(
                'wyo читает расходы по каждой рекламной кампании'
            );
        });

        it('draws no line for an answer that carries no reading of the advertising', () => {
            render(AccountCard, { props: props() });

            expect(screen.queryByTestId('account-facts-advertising')).toBeNull();
        });

        it('adds the marketplace’s own texts of its advertising to the «?» of the line', () => {
            render(AccountCard, { props: props({ advertising: advertisingReadingOf() }) });

            const help = screen.getByTestId('account-facts-advertising-help-button').getAttribute('aria-label');
            expect(help).toContain('Рекламу баннеров');
            expect(help).toContain(`Часть расходов ${MARKETPLACE_NAME} списывает с ваших бонусов и кэшбэка`);
        });

        it('draws no marketplace text in the «?» of a marketplace that wrote none', () => {
            render(AccountCard, { props: secondProps({ advertising: advertisingReadingOf() }) });

            const help = screen.getByTestId('account-facts-advertising-help-button').getAttribute('aria-label');
            expect(help).toContain('wyo читает расходы по каждой рекламной кампании');
            expect(help).not.toContain('Рекламу баннеров');
        });

        it('says that the advertising waits for the second key, by the title of that key', () => {
            render(AccountCard, {
                props: {
                    ...secondProps({ advertising: advertisingReadingOf({ needsSecondKey: true, readAt: undefined }) }),
                    marketplace: SECOND_KEY_MARKETPLACE
                }
            });

            expect(screen.getByTestId('account-facts-advertising')).toHaveTextContent(
                'нужен ключ «Ключ рекламного кабинета'
            );
        });

        it('says in the marketplace’s own words what a key without the category of the promotion hides', () => {
            render(AccountCard, { props: props({ missingCategories: ['promotion'] }) });

            expect(screen.getByTestId('account-note-missing-promotion')).toHaveTextContent(
                'Без категории «Продвижение» wyo не видит расходы на рекламу'
            );
        });

        it('quotes the marketplace’s refusal of the older days in the marketplace’s own words', () => {
            render(AccountCard, {
                props: props({
                    advertising: advertisingReadingOf({
                        historyStoppedCode: 'advertising.too_old',
                        historyStoppedText: 'Данные старше 90 дней недоступны'
                    })
                })
            });

            const note = screen.getByTestId('account-note-advertising-history-stopped');
            expect(note).toHaveTextContent('Данные старше 90 дней недоступны');
            expect(note).toHaveTextContent('история рекламы этого аккаунта в wyo начинается там');
        });

        it('quotes the marketplace’s refusal of the older days in the general words when the marketplace worded none', () => {
            render(AccountCard, {
                props: secondProps({
                    advertising: advertisingReadingOf({
                        historyStoppedCode: 'advertising.too_old',
                        historyStoppedText: 'Данные старше 90 дней недоступны'
                    })
                })
            });

            expect(screen.getByTestId('account-note-advertising-history-stopped')).toHaveTextContent(
                'Маркетплейс отказался отдать расходы на рекламу за более ранние дни и ответил: «Данные старше 90 дней недоступны»'
            );
        });
    });

    describe('the second key', () => {
        it('draws no section of it for a marketplace that has none', () => {
            render(AccountCard, { props: props() });

            expect(screen.queryByTestId('account-7-second-key')).toBeNull();
        });

        it('draws its section for a marketplace that has one', () => {
            render(AccountCard, { props: { ...secondProps(), marketplace: SECOND_KEY_MARKETPLACE } });

            expect(screen.getByTestId('account-7-second-key')).toBeInTheDocument();
        });

        it('tells the page the account its section answers with', async () => {
            const without = accountOf({ marketplace: SECOND_MARKETPLACE_CODE });
            del.mockResolvedValue({ ok: true, data: without });
            const shown = { ...secondProps({ secondKey: secondKeyOf() }), marketplace: SECOND_KEY_MARKETPLACE };
            render(AccountCard, { props: shown });

            await fireEvent.click(screen.getByTestId('account-7-second-key-remove'));
            await fireEvent.click(screen.getByTestId('account-7-second-key-remove-window-confirm'));

            await waitFor(() => expect(shown.onChanged).toHaveBeenCalledExactlyOnceWith(without));
        });
    });

    describe('an account whose marketplace gives its money only in a file the owner loads', () => {
        const fileProps = (money = {}) =>
            props({
                marketplace: FOURTH_MARKETPLACE_CODE,
                money: moneyReadingOf({
                    reads: false,
                    readAt: undefined,
                    loadsFile: true,
                    filesLoaded: 4,
                    lastFilePaid: '2024-11-26',
                    ...money
                })
            });

        it('says in «Финансовые отчёты» how many reports were loaded and for which payment the last one is, and offers the button for this one account', () => {
            render(AccountCard, { props: { ...fileProps(), marketplace: FOURTH_MARKETPLACE } });

            expect(screen.getByTestId('account-facts-money')).toHaveTextContent(
                'загружено 4, последний — за выплату 26.11.2024'
            );
            expect(screen.getByTestId('account-facts-money-help-button').getAttribute('aria-label')).toContain(
                'Этот маркетплейс не передаёт деньги через API'
            );
            expect(screen.getByTestId('account-upload-load')).toHaveTextContent('Загрузить финансовый отчёт');
            expect(screen.queryByTestId('account-upload-account')).toBeNull();
            expect(screen.queryByText(/Не читаются: почему/)).toBeNull();
        });

        it('says no report was loaded yet', () => {
            render(AccountCard, {
                props: {
                    ...fileProps({ filesLoaded: 0, lastFilePaid: undefined }),
                    marketplace: FOURTH_MARKETPLACE
                }
            });

            expect(screen.getByTestId('account-facts-money')).toHaveTextContent('ещё не загружено ни одного');
        });

        it('reads the account again after a report was loaded, so the line shows the new count, and gives it to the page', async () => {
            const onChanged = vi.fn();
            post.mockResolvedValue({ ok: true, data: moneyFileLoadedOf() });
            const updated = accountOf({
                marketplace: FOURTH_MARKETPLACE_CODE,
                money: moneyReadingOf({ filesLoaded: 5 })
            });
            get.mockResolvedValue({ ok: true, data: updated });
            render(AccountCard, { props: { ...fileProps(), marketplace: FOURTH_MARKETPLACE, onChanged } });

            await fireEvent.change(screen.getByTestId('account-upload-picker'), {
                target: { files: [new File([new Uint8Array([80, 75])], 'report.xlsx')] }
            });
            await fireEvent.click(screen.getByTestId('account-upload-load'));

            await waitFor(() => expect(onChanged).toHaveBeenCalledWith(updated));
            expect(post.mock.calls[0][0]).toBe('/api/v1/accounts/7/money/file');
            expect(get).toHaveBeenCalledWith('/api/v1/accounts/7');
        });

        it('offers no button to an account whose marketplace gives its money itself', () => {
            render(AccountCard, { props: props() });

            expect(screen.queryByTestId('account-upload')).toBeNull();
        });
    });
});
