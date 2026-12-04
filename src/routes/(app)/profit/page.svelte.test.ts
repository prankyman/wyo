import { fireEvent, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
    accountOf,
    FOURTH_MARKETPLACE_CODE,
    FOURTH_MARKETPLACE_NAME,
    MARKETPLACE,
    MARKETPLACE_CODE,
    MARKETPLACE_NAME,
    moneyReadingOf,
    SECOND_MARKETPLACE,
    SECOND_MARKETPLACE_CODE,
    SECOND_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { renderPageWith } from '$test/support/render-page';
import { page, resetPage, setPageUrl } from '$test/support/page-state.svelte';
import {
    advertisingReadingOf,
    campaignListOf,
    campaignOf,
    costProductOf,
    coverageOf,
    moneyAccountOf,
    moneyFileLoadedOf,
    moneyDocumentListOf,
    profitAnswerOf,
    profitProductOf,
    readingOf,
    reportDocumentOf,
    saleOf,
    totalsOf,
    uncountedOf
} from '$test/support/profit';
import type {
    TAdvertisingCampaignList,
    TMoneyDocumentList,
    TProfitAnswer,
    TProfitProduct,
    TProfitProductList,
    TSale,
    TSaleList
} from '$lib/components/profit/types';
import type { TProfitFilter } from '$lib/validation/list-filters';

vi.mock('$app/state', async () => {
    const state = await import('$test/support/page-state.svelte');
    return { page: state.page, navigating: state.navigating };
});
vi.mock('$app/navigation', async () => (await import('$test/support/navigation')).navigationModule);
// The page reads the API itself only for the campaigns of a product a press opened; every other call is the load's.
vi.mock('$lib/api/api', async (original) => {
    const actual = await original<typeof import('$lib/api/api')>();
    return { ...actual, api: { ...actual.api, get: vi.fn(), post: vi.fn(), delete: vi.fn() } };
});

import { api } from '$lib/api/api';
import { invalidateAll } from '$app/navigation';
import Page from './+page.svelte';

const get = vi.mocked(api.get);

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();

/** The data the page's load hands it; each test changes only what it is about. */
function pageData(
    change: {
        tab?: 'marketplaces' | 'products' | 'sales';
        filter?: Partial<TProfitFilter>;
        profit?: TProfitAnswer | null;
        documents?: TMoneyDocumentList | null;
        campaigns?: TAdvertisingCampaignList | null;
        accounts?: ReturnType<typeof accountOf>[];
        products?: TProfitProductList | null;
        sales?: TSaleList | null;
        opened?: TProfitProduct | TSale | null;
        refusal?: string | null;
    } = {}
) {
    return {
        tab: change.tab ?? 'marketplaces',
        filter: { from: '', to: '', q: '', filter: '', kind: '', ...change.filter },
        profit: change.profit === undefined ? profitAnswerOf() : change.profit,
        documents: change.documents === undefined ? moneyDocumentListOf() : change.documents,
        campaigns: change.campaigns === undefined ? campaignListOf() : change.campaigns,
        accounts: change.accounts ?? [accountOf()],
        marketplaces: [MARKETPLACE, SECOND_MARKETPLACE],
        products: change.products ?? null,
        sales: change.sales ?? null,
        opened: change.opened ?? null,
        refusal: change.refusal ?? null
    };
}

const PRODUCTS = (products: TProfitProduct[], total = products.length): TProfitProductList => ({
    products,
    total,
    page: 1,
    pageSize: 50,
    chargeNames: []
});
const SALES = (sales: TSale[], total = sales.length): TSaleList => ({ sales, total, page: 1, pageSize: 50 });

beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 10, 18, 12));
    setPageUrl('/profit');
});
afterEach(() => {
    vi.useRealTimers();
    resetPage();
    get.mockReset();
    vi.mocked(api.post).mockReset();
    vi.mocked(api.delete).mockReset();
});

describe('«Прибыль»', () => {
    it('draws its heading with one «?», the intro of the plan, «Обновить продажи», the period and the three tabs with the first open', () => {
        renderPageWith(Page, pageData());

        expect(screen.getByTestId('profit-heading')).toHaveTextContent('Прибыль');
        expect(screen.getAllByTestId('profit-help-button')).toHaveLength(1);
        expect(screen.getByTestId('profit-intro')).toHaveTextContent(
            'Здесь видно, сколько вы продали, сколько маркетплейсы вам перечислят и сколько вы заработали после себестоимости товара и налога. wyo только читает продажи у маркетплейсов и ничего у них не меняет.'
        );
        expect(screen.getByTestId('sales-refresh')).toHaveTextContent('Обновить продажи');
        expect(screen.getByTestId('profit-period-tab-month30')).toHaveClass('active');
        expect(screen.getByTestId('profit-tab-tab-marketplaces')).toHaveAttribute('aria-current', 'page');
        expect(screen.getByTestId('profit-tab-tab-marketplaces')).toHaveAttribute('href', '/profit');
        expect(screen.getByTestId('profit-tab-tab-products')).toHaveAttribute('href', '/profit?tab=products');
        expect(screen.getByTestId('profit-tab-tab-sales')).toHaveAttribute('href', '/profit?tab=sales');
    });

    it('draws a card for the whole business and one for each marketplace, each linking to the products without a cost price', () => {
        renderPageWith(
            Page,
            pageData({
                profit: profitAnswerOf({
                    business: uncountedOf({ withoutCost: 2 }),
                    marketplaces: [
                        { marketplace: MARKETPLACE_CODE, totals: uncountedOf({ withoutCost: 2 }), accounts: [] },
                        { marketplace: SECOND_MARKETPLACE_CODE, totals: totalsOf(), accounts: [] }
                    ]
                })
            })
        );

        const cards = within(screen.getByTestId('profit-cards'));
        expect(cards.getByTestId('profit-business-name')).toHaveTextContent('Весь бизнес');
        expect(cards.getByTestId(`profit-marketplace-${MARKETPLACE_CODE}-name`)).toHaveTextContent(MARKETPLACE_NAME);
        expect(cards.getByTestId(`profit-marketplace-${SECOND_MARKETPLACE_CODE}-name`)).toBeInTheDocument();
        expect(cards.getByTestId('profit-business-not-counted-products-link')).toHaveAttribute(
            'href',
            '/profit?tab=products&filter=withoutCost'
        );
    });

    it('draws «Рекламные кампании» and «Отчёты маркетплейса» under the cards of «По маркетплейсам»', () => {
        renderPageWith(Page, pageData());

        expect(screen.getByTestId('profit-campaigns-heading')).toHaveTextContent('Рекламные кампании');
        expect(screen.getByTestId('profit-documents')).not.toHaveAttribute('open');
        expect(screen.getByTestId('profit-documents-7-name')).toHaveTextContent(`${MARKETPLACE_NAME} · Магазин одежды`);
    });

    it.each([
        [
            'every amount is final',
            { preliminary: false, final: true },
            'profit-stage-final',
            'Все суммы за этот период окончательные'
        ],
        [
            'some amounts are final and some preliminary',
            { preliminary: true, final: true },
            'profit-stage-partly',
            'Часть сумм предварительная: маркетплейс ещё не прислал финансовый отчёт за последние дни'
        ]
    ])('says above the cards, when %s, which it is', (_case, stage, testId, words) => {
        renderPageWith(Page, pageData({ profit: profitAnswerOf({ business: totalsOf(stage) }) }));

        expect(screen.getByTestId(testId)).toHaveTextContent(words);
    });

    it('says nothing of the stage above the cards when every amount is preliminary', () => {
        renderPageWith(Page, pageData());

        expect(screen.queryByTestId('profit-stage-final')).toBeNull();
        expect(screen.queryByTestId('profit-stage-partly')).toBeNull();
    });

    it('says what to do when no account is added, with the link to «Маркетплейсы», and draws neither the period nor the tabs', () => {
        renderPageWith(Page, pageData({ accounts: [], profit: null }));

        expect(screen.getByTestId('profit-empty-no-accounts')).toHaveTextContent('не добавлен ни один аккаунт');
        expect(screen.getByTestId('profit-open-marketplaces')).toHaveAttribute('href', '/marketplaces');
        expect(screen.queryByTestId('profit-tab-tab-sales')).toBeNull();
        expect(screen.queryByTestId('profit-period')).toBeNull();
        expect(screen.getByTestId('sales-refresh')).toBeDisabled();
    });

    it('says nothing is read yet, and when wyo reads, when an account reads sales but none was read', () => {
        renderPageWith(
            Page,
            pageData({ profit: profitAnswerOf({ readings: [readingOf({ read: false, historyDone: false })] }) })
        );

        expect(screen.getByTestId('profit-empty-not-read')).toHaveTextContent(
            'Ещё не прочитано: wyo читает продажи раз в 30 минут, или нажмите «Обновить продажи»'
        );
        expect(screen.queryByTestId('profit-cards')).toBeNull();
        expect(screen.queryByTestId('profit-note-notRead-7')).toBeNull();
    });

    it('says the period has no sales, and what to try, when the numbers are all empty', () => {
        renderPageWith(
            Page,
            pageData({
                profit: profitAnswerOf({
                    business: totalsOf({ sold: 0, returned: 0, refused: 0, revenue: 0, payout: 0, cost: 0, profit: 0 }),
                    marketplaces: []
                })
            })
        );

        expect(screen.getByTestId('profit-empty-period')).toHaveTextContent('За этот период продаж нет');
        expect(screen.queryByTestId('profit-cards')).toBeNull();
    });

    it('says the history is still being read, with the month reached, an account’s reading a marketplace stopped, and an account that reads no sales', () => {
        renderPageWith(
            Page,
            pageData({
                profit: profitAnswerOf({
                    readings: [
                        readingOf({ accountId: 7, historyDone: false, historyReadBackTo: '2026-05-10T12:00:00' }),
                        readingOf({
                            accountId: 8,
                            accountName: 'Магазин платьев',
                            historyDone: false,
                            historyStoppedCode: 'limited',
                            historyStoppedText: 'Слишком много запросов'
                        }),
                        readingOf({ accountId: 9, accountName: 'Пробный', reads: false, read: false })
                    ]
                })
            })
        );

        // The month in the words of the account's card, and one full stop after the year.
        expect(screen.getByTestId('profit-note-history-7')).toHaveTextContent(
            'прочитаны месяцы до мая 2026 года. Это займёт'
        );
        expect(screen.getByTestId('profit-note-history-7')).toHaveTextContent('Это займёт несколько часов');
        expect(screen.getByTestId('profit-note-stopped-8')).toHaveTextContent('Магазин платьев');
        expect(screen.getByTestId('profit-note-stopped-8')).toHaveTextContent('Слишком много запросов');
        expect(screen.getByTestId('profit-note-noReads-9')).toHaveTextContent('Пробный');
        expect(screen.getByTestId('profit-note-noReads-9')).toHaveTextContent('не читает продажи');
    });

    it('names an account whose sales are not read yet while others are read', () => {
        renderPageWith(
            Page,
            pageData({
                profit: profitAnswerOf({
                    readings: [readingOf(), readingOf({ accountId: 8, accountName: 'Магазин платьев', read: false })]
                })
            })
        );

        expect(screen.getByTestId('profit-note-notRead-8')).toHaveTextContent(
            'Продажи аккаунта «Магазин платьев» ещё не прочитаны'
        );
        expect(screen.getByTestId('profit-cards')).toBeInTheDocument();
    });

    it('says what the key of an account lacks for its sales, in the card’s words, in place of «not read yet», which no reading would end', () => {
        renderPageWith(
            Page,
            pageData({
                accounts: [
                    accountOf(),
                    accountOf({ id: 8, name: 'Магазин без статистики', missingCategories: ['content', 'statistics'] })
                ],
                profit: profitAnswerOf({
                    readings: [
                        readingOf(),
                        readingOf({ accountId: 8, accountName: 'Магазин без статистики', read: false })
                    ]
                })
            })
        );

        const missing = screen.getByTestId('profit-note-missing-8');
        expect(missing).toHaveTextContent('Аккаунт «Магазин без статистики».');
        expect(missing).toHaveTextContent('У ключа нет категории «Статистика»');
        expect(missing).not.toHaveTextContent('Контент');
        expect(missing).toHaveTextContent('Кнопка «Заменить ключ» — на карточке аккаунта на странице «Маркетплейсы».');
        expect(screen.queryByTestId('profit-note-notRead-8')).toBeNull();
        expect(screen.queryByTestId('profit-note-missing-7')).toBeNull();
    });

    it('says, for each account, what its money documents are doing: not read yet, being read back, stopped by the marketplace, not read at all', () => {
        renderPageWith(
            Page,
            pageData({
                profit: profitAnswerOf({
                    readings: [
                        readingOf(),
                        readingOf({ accountId: 8, accountName: 'Второй' }),
                        readingOf({ accountId: 9, accountName: 'Третий' }),
                        readingOf({ accountId: 10, accountName: 'Пробный' })
                    ],
                    moneyReadings: [
                        moneyReadingOf({ readAt: undefined, historyBegun: false }),
                        moneyReadingOf({ accountId: 8, accountName: 'Второй', historyDone: false, historyLeft: 5 }),
                        moneyReadingOf({
                            accountId: 9,
                            accountName: 'Третий',
                            historyDone: false,
                            historyStoppedCode: 'money.too_old',
                            historyStoppedText: 'Только за 90 дней'
                        }),
                        moneyReadingOf({ accountId: 10, accountName: 'Пробный', reads: false, readAt: undefined })
                    ]
                })
            })
        );

        expect(screen.getByTestId('profit-note-moneyNotRead-7')).toHaveTextContent(
            'Финансовые отчёты аккаунта «Магазин одежды» ещё не прочитаны'
        );
        expect(screen.getByTestId('profit-note-moneyHistory-8')).toHaveTextContent('осталось прочитать 5 документов');
        expect(screen.getByTestId('profit-note-moneyStopped-9')).toHaveTextContent(
            'маркетплейс ответил «Только за 90 дней»'
        );
        expect(screen.getByTestId('profit-note-noMoneyReads-10')).toHaveTextContent(
            'Аккаунт «Пробный» не читает финансовые отчёты'
        );
    });

    it('says what the key lacks for the money documents in the card’s words, in the one note beside what it lacks for the sales', () => {
        renderPageWith(
            Page,
            pageData({
                accounts: [accountOf({ missingCategories: ['statistics', 'finance'] })],
                profit: profitAnswerOf({ readings: [readingOf()], moneyReadings: [moneyReadingOf()] })
            })
        );

        const missing = screen.getByTestId('profit-note-missing-7');
        expect(missing).toHaveTextContent('У ключа нет категории «Статистика»');
        expect(missing).toHaveTextContent('Без категории «Финансы»');
        expect(screen.queryByTestId('profit-note-moneyNotRead-7')).toBeNull();
    });

    it('says what the key lacks for the advertising in the card’s words, in the same note, when the account reads advertising', () => {
        renderPageWith(
            Page,
            pageData({
                accounts: [accountOf({ missingCategories: ['promotion'] })],
                profit: profitAnswerOf({ readings: [readingOf()], advertisingReadings: [advertisingReadingOf()] })
            })
        );

        expect(screen.getByTestId('profit-note-missing-7')).toHaveTextContent('Без категории «Продвижение»');
    });

    it('names a category the money documents and the advertising both need once, in the one note', () => {
        renderPageWith(
            Page,
            pageData({
                accounts: [accountOf({ missingCategories: ['finance'] })],
                profit: profitAnswerOf({
                    readings: [readingOf()],
                    moneyReadings: [moneyReadingOf()],
                    advertisingReadings: [advertisingReadingOf({ categories: ['finance'] })]
                })
            })
        );

        const text = screen.getByTestId('profit-note-missing-7').textContent ?? '';
        expect(text.split('Без категории «Финансы»')).toHaveLength(2);
    });

    it('says, for an account whose advertising waits for its second key, where to add it, and nothing for one that reads it', () => {
        renderPageWith(
            Page,
            pageData({
                profit: profitAnswerOf({
                    advertisingReadings: [
                        advertisingReadingOf({
                            accountId: 8,
                            accountName: 'Магазин платьев',
                            marketplace: SECOND_MARKETPLACE_CODE,
                            needsSecondKey: true
                        }),
                        advertisingReadingOf()
                    ]
                })
            })
        );

        // The marketplace's own words, after the account's name.
        const note = screen.getByTestId('profit-note-needsSecondKey-8');
        expect(note).toHaveTextContent('Аккаунт «Магазин платьев».');
        expect(note).toHaveTextContent(
            `Чтобы видеть рекламу ${SECOND_MARKETPLACE_NAME} по товарам, добавьте ключ рекламного кабинета`
        );
        expect(screen.getByTestId('profit-note-needsSecondKey-8-link')).toHaveAttribute('href', '/marketplaces');
        expect(screen.queryByTestId('profit-note-needsSecondKey-7')).toBeNull();
    });

    it('says it in the shared words for a marketplace that has none of its own', () => {
        renderPageWith(
            Page,
            pageData({
                profit: profitAnswerOf({ advertisingReadings: [advertisingReadingOf({ needsSecondKey: true })] })
            })
        );

        expect(screen.getByTestId('profit-note-needsSecondKey-7')).toHaveTextContent(
            'Аккаунт «Магазин одежды». Чтобы видеть рекламу по товарам, добавьте ключ рекламного кабинета на карточке аккаунта'
        );
    });

    it('words the wyo server’s refusal and offers to try again', () => {
        renderPageWith(Page, pageData({ refusal: 'internal', profit: null }));

        expect(screen.getByTestId('profit-refusal')).toHaveAttribute('role', 'alert');
        expect(screen.getByTestId('profit-retry')).toBeInTheDocument();
        expect(screen.queryByTestId('profit-cards')).toBeNull();
    });

    describe('a marketplace whose money comes in a file the owner loads', () => {
        const FILE_ACCOUNT = { accountId: 7, accountName: 'Магазин одежды' };
        const answer = (
            totals = uncountedOf({ withoutCost: 0, coverage: coverageOf({ counted: 0, uncovered: 12 }) })
        ) =>
            profitAnswerOf({
                business: totals,
                marketplaces: [
                    {
                        marketplace: FOURTH_MARKETPLACE_CODE,
                        totals,
                        accounts: [{ ...FILE_ACCOUNT, totals }]
                    },
                    {
                        marketplace: MARKETPLACE_CODE,
                        totals: totalsOf(),
                        accounts: [{ accountId: 9, accountName: 'Другой', totals: totalsOf() }]
                    }
                ],
                readings: [readingOf({ marketplace: FOURTH_MARKETPLACE_CODE })],
                moneyReadings: [
                    moneyReadingOf({
                        marketplace: FOURTH_MARKETPLACE_CODE,
                        reads: false,
                        readAt: undefined,
                        historyBegun: false,
                        loadsFile: true,
                        filesLoaded: 0
                    }),
                    moneyReadingOf({ accountId: 9, accountName: 'Другой' })
                ]
            });

        it('gives the card of that marketplace the button, the returns note and the steps, and the business card the names of the cards that hold the button, and no card of another marketplace anything', () => {
            renderPageWith(Page, pageData({ profit: answer() }));

            const card = within(screen.getByTestId(`profit-marketplace-${FOURTH_MARKETPLACE_CODE}`));
            expect(card.getByTestId(`profit-marketplace-${FOURTH_MARKETPLACE_CODE}-upload-load`)).toBeInTheDocument();
            expect(card.getByTestId(`profit-marketplace-${FOURTH_MARKETPLACE_CODE}-returns`)).toBeInTheDocument();
            expect(card.getByTestId(`profit-marketplace-${FOURTH_MARKETPLACE_CODE}-howto`)).toBeInTheDocument();
            expect(
                spaced(
                    card.getByTestId(`profit-marketplace-${FOURTH_MARKETPLACE_CODE}-not-counted-noReport`).textContent
                )
            ).toContain(`Прибыль ${FOURTH_MARKETPLACE_NAME}а не посчитана`);
            expect(
                spaced(
                    within(screen.getByTestId('profit-business')).getByTestId('profit-business-not-counted-noReport')
                        .textContent
                )
            ).toContain(`на карточках маркетплейсов: ${FOURTH_MARKETPLACE_NAME}.`);
            expect(within(screen.getByTestId('profit-business')).queryByTestId('profit-business-upload')).toBeNull();
            expect(screen.queryByTestId(`profit-marketplace-${MARKETPLACE_CODE}-upload`)).toBeNull();
            expect(screen.queryByTestId(`profit-marketplace-${MARKETPLACE_CODE}-returns`)).toBeNull();
        });

        it('does not say that the account’s money documents are not read: for it a report is a file the owner loads, and the section of loaded reports says to load one', () => {
            renderPageWith(
                Page,
                pageData({
                    profit: answer(),
                    documents: moneyDocumentListOf({
                        accounts: [
                            moneyAccountOf({ ...FILE_ACCOUNT, marketplace: FOURTH_MARKETPLACE_CODE, documents: [] })
                        ]
                    })
                })
            );

            expect(screen.queryByTestId('profit-note-noMoneyReads-7')).toBeNull();
            expect(screen.queryByTestId('profit-note-moneyNotRead-7')).toBeNull();
            expect(screen.getByTestId('profit-documents-7-none')).toHaveTextContent(
                'не загружено ни одного финансового отчёта'
            );
        });

        it('reads the page’s numbers again after a report is loaded', async () => {
            const loaded = vi.mocked(api.post);
            renderPageWith(Page, pageData({ profit: answer() }));
            vi.mocked(invalidateAll).mockClear();
            loaded.mockResolvedValue({ ok: true, data: moneyFileLoadedOf() });

            await fireEvent.change(screen.getByTestId(`profit-marketplace-${FOURTH_MARKETPLACE_CODE}-upload-picker`), {
                target: { files: [new File([new Uint8Array([80, 75])], 'report.xlsx')] }
            });
            await fireEvent.click(screen.getByTestId(`profit-marketplace-${FOURTH_MARKETPLACE_CODE}-upload-load`));

            await waitFor(() => expect(invalidateAll).toHaveBeenCalledTimes(1));
            expect(loaded).toHaveBeenCalledWith(
                '/api/v1/accounts/7/money/file',
                expect.objectContaining({ name: 'report.xlsx' })
            );
        });

        it('reads the page’s numbers again after a loaded report is removed', async () => {
            vi.mocked(api.delete).mockResolvedValue({ ok: true, data: undefined });
            renderPageWith(
                Page,
                pageData({
                    profit: answer(),
                    documents: moneyDocumentListOf({
                        accounts: [
                            moneyAccountOf({
                                ...FILE_ACCOUNT,
                                marketplace: FOURTH_MARKETPLACE_CODE,
                                documents: [reportDocumentOf()]
                            })
                        ]
                    })
                })
            );
            vi.mocked(invalidateAll).mockClear();

            await fireEvent.click(
                within(screen.getByTestId('profit-documents-7-files-table')).getByTestId(
                    'profit-documents-7-files-remove'
                )
            );
            await fireEvent.click(screen.getByTestId('profit-documents-remove-window-confirm'));

            await waitFor(() => expect(invalidateAll).toHaveBeenCalledTimes(1));
            expect(api.delete).toHaveBeenCalledTimes(1);
        });
    });

    describe('the tab «По товарам»', () => {
        const RED = profitProductOf();
        const HAT = profitProductOf({
            product: costProductOf({ id: 'a:HAT', article: 'HAT', name: 'Шапка', barcodes: [], history: [] }),
            totals: uncountedOf({ withoutCost: 1 })
        });

        beforeEach(() => setPageUrl('/profit?tab=products'));

        it('draws «Себестоимость из файла» closed, the search folded with the list, and a row for each product linked to its details, and the pages', () => {
            renderPageWith(Page, pageData({ tab: 'products', products: PRODUCTS([RED, HAT], 120) }));

            expect(screen.getByTestId('profit-tab-tab-products')).toHaveAttribute('aria-current', 'page');
            expect(screen.getByTestId('cost-file')).not.toHaveAttribute('open');
            expect(screen.queryByTestId('profit-documents')).toBeNull();
            expect((screen.getByTestId('profit-filter') as HTMLDetailsElement).open).toBe(false);
            expect(screen.getByTestId('profit-filter-products')).toBeInTheDocument();
            expect(screen.queryByTestId('profit-filter-kind')).toBeNull();
            const rows = within(screen.getByTestId('profit-products-table')).getAllByTestId('profit-products-row');
            expect(rows).toHaveLength(2);
            expect(within(rows[1]).getByTestId('profit-products-link')).toHaveAttribute(
                'href',
                '/profit?tab=products&row=a%3AHAT'
            );
            expect(screen.getByTestId('profit-pagination')).toHaveTextContent('Показано 1–50 из 120');
        });

        it('says the search found nothing, in words of the filters, when a filter is in use and no product matches', () => {
            setPageUrl('/profit?tab=products&q=ZZZ');
            renderPageWith(Page, pageData({ tab: 'products', filter: { q: 'ZZZ' }, products: PRODUCTS([]) }));

            expect(screen.getByTestId('profit-empty-filtered')).toHaveTextContent('По фильтру ничего не найдено');
            expect(screen.getByTestId('profit-empty-filtered')).toHaveTextContent('Поиск: ZZZ');
            expect(screen.queryByTestId('profit-pagination')).toBeNull();
        });

        it('reads the campaigns of a product a press opened, for the period, because a press does not load the page again', async () => {
            get.mockResolvedValue({
                ok: true,
                data: campaignListOf({ campaigns: [campaignOf({ name: 'Осенние платья', attributed: 20010 })] })
            });
            renderPageWith(
                Page,
                pageData({
                    tab: 'products',
                    filter: { from: '2026-11-01', to: '2026-11-18' },
                    products: PRODUCTS([RED]),
                    campaigns: null
                })
            );

            page.state = { details: { param: 'row', id: RED.product.id, value: RED } };

            const list = await screen.findByTestId('profit-details-product-campaigns-table');
            expect(list).toHaveTextContent('Осенние платья');
            expect(get).toHaveBeenCalledTimes(1);
            expect(get).toHaveBeenCalledWith(
                `/api/v1/advertising/campaigns?from=2026-11-01&to=2026-11-18&product=${encodeURIComponent(RED.product.id)}`
            );
        });

        it('opens the details of the product the address names: its numbers, the cost-price form and the earlier prices', () => {
            setPageUrl('/profit?tab=products&row=b%3A2040000000017');
            renderPageWith(Page, pageData({ tab: 'products', products: PRODUCTS([RED]), opened: RED }));

            const panel = within(screen.getByTestId('profit-details-content'));
            expect(screen.getByTestId('profit-details-panel')).toBeInTheDocument();
            expect(panel.getByTestId('profit-details-product-cost')).toBeInTheDocument();
            expect(panel.getByTestId('profit-details-product-history')).toBeInTheDocument();
            expect(panel.getByTestId('profit-details-product-campaigns')).toBeInTheDocument();
        });
    });

    describe('the tab «Продажи и возвраты»', () => {
        const SALE = saleOf();
        const RETURN = saleOf({ id: 42, number: 'R1', kind: 'return', units: 1, revenue: -100000, payout: -88000 });

        beforeEach(() => setPageUrl('/profit?tab=sales'));

        it('draws the search with the kind, a row for each record linked to its details, and the pages', () => {
            renderPageWith(Page, pageData({ tab: 'sales', sales: SALES([RETURN, SALE], 120) }));

            expect(screen.getByTestId('profit-tab-tab-sales')).toHaveAttribute('aria-current', 'page');
            expect(screen.getByTestId('profit-filter-kind')).toBeInTheDocument();
            expect(screen.queryByTestId('profit-filter-products')).toBeNull();
            expect(screen.queryByTestId('cost-file')).toBeNull();
            const rows = within(screen.getByTestId('profit-sales-table')).getAllByTestId('profit-sales-row');
            expect(rows).toHaveLength(2);
            expect(within(rows[0]).getByTestId('profit-sales-kind')).toHaveTextContent('Возврат');
            expect(within(rows[1]).getByTestId('profit-sales-link')).toHaveAttribute(
                'href',
                '/profit?tab=sales&row=41'
            );
            expect(screen.getByTestId('profit-pagination')).toHaveTextContent('Показано 1–50 из 120');
        });

        it('says there is no record in the period, and what to do, when the list is empty and no filter is in use', () => {
            renderPageWith(Page, pageData({ tab: 'sales', sales: SALES([]) }));

            expect(screen.getByTestId('profit-sales-empty')).toHaveTextContent('Записей о продажах за этот период нет');
        });

        it('opens the details of the record the address names, with its amounts and the link to its order', () => {
            setPageUrl('/profit?tab=sales&row=41');
            renderPageWith(Page, pageData({ tab: 'sales', sales: SALES([SALE]), opened: SALE }));

            const panel = within(screen.getByTestId('profit-details-content'));
            expect(spaced(panel.getByTestId('profit-details-sale-facts-payout').textContent)).toBe('1 760,00 ₽');
            expect(panel.getByTestId('profit-details-sale-order')).toHaveAttribute('href', '/orders?order=5');
        });
    });
});
