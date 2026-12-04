import { render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import {
    FOURTH_MARKETPLACE_CODE,
    FOURTH_MARKETPLACE_NAME,
    SECOND_MARKETPLACE_CODE,
    SECOND_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { coverageOf, totalsOf, uncountedOf } from '$test/support/profit';
import ProfitNotCounted from './ProfitNotCounted.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');

/** Profit that wyo does not count, and the records left out of the numbers: each says why and what the owner can do, in full. */
describe('ProfitNotCounted', () => {
    it('says in full why a card has no profit — how many products have no cost price and what that would do to the profit — and links to those products', () => {
        render(ProfitNotCounted, {
            props: {
                lang: 'ru',
                totals: uncountedOf(),
                productsHref: '/profit?tab=products&filter=withoutCost',
                dataTest: 'nc'
            }
        });

        expect(screen.getByTestId('nc-withoutCost')).toHaveTextContent(
            'Прибыль не посчитана: у 12 проданных товаров нет себестоимости. Без неё wyo пришлось бы считать эти товары бесплатными, и прибыль вышла бы больше настоящей. Укажите себестоимость — прибыль появится сразу'
        );
        expect(screen.getByTestId('nc-products-link')).toHaveTextContent('Показать товары без себестоимости');
        expect(screen.getByTestId('nc-products-link')).toHaveAttribute(
            'href',
            '/profit?tab=products&filter=withoutCost'
        );
        expect(screen.queryByTestId('nc-different')).toBeNull();
    });

    it('words a single product in the singular, and gives no link when the page gives none', () => {
        render(ProfitNotCounted, { props: { lang: 'ru', totals: uncountedOf({ withoutCost: 1 }), dataTest: 'nc' } });

        expect(screen.getByTestId('nc-withoutCost')).toHaveTextContent(
            'у 1 проданного товара нет себестоимости. Без неё wyo пришлось бы считать этот товар бесплатным'
        );
        expect(screen.queryByTestId('nc-products-link')).toBeNull();
    });

    it('gives each reason its own line when products lack a cost price and others have two different ones', () => {
        render(ProfitNotCounted, {
            props: {
                lang: 'ru',
                totals: uncountedOf({ withoutCost: 2, different: 3 }),
                productsHref: '/p',
                dataTest: 'nc'
            }
        });

        expect(screen.getByTestId('nc-withoutCost')).toHaveTextContent('у 2 проданных товаров нет себестоимости');
        expect(screen.getByTestId('nc-different')).toHaveTextContent(
            'Прибыль не посчитана: у 3 товаров две разные себестоимости. Так бывает, когда товары с разных маркетплейсов оказались одним товаром по общему штрихкоду'
        );
    });

    it('says what is left out of the numbers even when the profit is counted: no price yet, no payout yet, a return without its sale, another currency', () => {
        render(ProfitNotCounted, {
            props: {
                lang: 'ru',
                totals: totalsOf({
                    noRevenue: 1,
                    noPayout: 2,
                    noSale: 5,
                    otherCurrency: [
                        { currency: 'KZT', count: 2 },
                        { currency: 'BYN', count: 1 }
                    ]
                }),
                dataTest: 'nc'
            }
        });

        expect(screen.queryByTestId('nc-withoutCost')).toBeNull();
        expect(screen.getByTestId('nc-noRevenue')).toHaveTextContent('Не вошло в выручку: 1 запись');
        expect(screen.getByTestId('nc-noPayout')).toHaveTextContent(
            'Не вошло в выплату, себестоимость и прибыль: 2 записи'
        );
        expect(screen.getByTestId('nc-noSale')).toHaveTextContent(
            'Не вошло в суммы: 5 возвратов, продажа которых не прочитана'
        );
        const currencies = within(screen.getByTestId('nc-otherCurrency'));
        expect(spaced(currencies.getByTestId('nc-otherCurrency-KZT').textContent)).toContain(
            'Не вошло в итоги: 2 записи в валюте KZT. Маркетплейс не сообщает курс'
        );
        expect(currencies.getByTestId('nc-otherCurrency-BYN')).toHaveTextContent('1 запись в валюте BYN');
    });

    it('draws nothing at all when the profit is counted and nothing is left out', () => {
        const { container } = render(ProfitNotCounted, { props: { lang: 'ru', totals: totalsOf(), dataTest: 'nc' } });

        expect(screen.queryByTestId('nc')).toBeNull();
        expect(container.textContent?.trim()).toBe('');
    });

    it('is shorter on «Обзор», keeps the reason and links to where the cost price is typed, and leaves out the records left out', () => {
        render(ProfitNotCounted, {
            props: {
                lang: 'ru',
                totals: uncountedOf({ noPayout: 3 }),
                variant: 'short',
                fixHref: '/profit?tab=products&filter=withoutCost',
                dataTest: 'nc'
            }
        });

        expect(screen.getByTestId('nc-withoutCost')).toHaveTextContent(
            'Прибыль не посчитана: у 12 проданных товаров нет себестоимости, а без неё прибыль вышла бы больше настоящей'
        );
        expect(screen.getByTestId('nc-fix')).toHaveTextContent('Указать себестоимость');
        expect(screen.getByTestId('nc-fix')).toHaveAttribute('href', '/profit?tab=products&filter=withoutCost');
        expect(screen.queryByTestId('nc-noPayout')).toBeNull();
    });

    it('is shorter on «Обзор» for products with two cost prices too', () => {
        render(ProfitNotCounted, {
            props: {
                lang: 'ru',
                totals: uncountedOf({ withoutCost: 0, different: 2 }),
                variant: 'short',
                fixHref: '/p',
                dataTest: 'nc'
            }
        });

        expect(screen.getByTestId('nc-different')).toHaveTextContent(
            'Прибыль не посчитана: у 2 товаров две разные себестоимости, а без одной настоящей прибыль не посчитать'
        );
    });

    it('says «Не посчитана» in a product’s row with what to do, and the row’s own link when the page gives one', () => {
        render(ProfitNotCounted, {
            props: {
                lang: 'ru',
                totals: uncountedOf({ withoutCost: 1 }),
                variant: 'product',
                fixHref: '/profit?row=b%3A1',
                dataTest: 'nc'
            }
        });

        expect(screen.getByTestId('nc-none')).toHaveTextContent('Не посчитана');
        expect(screen.getByTestId('nc-fix')).toHaveTextContent('Нет себестоимости — укажите её');
        expect(screen.getByTestId('nc-fix')).toHaveAttribute('href', '/profit?row=b%3A1');
    });

    it('says «Нет себестоимости — укажите её» as plain words when the product’s own form is right there', () => {
        render(ProfitNotCounted, {
            props: { lang: 'ru', totals: uncountedOf({ withoutCost: 1 }), variant: 'product', dataTest: 'nc' }
        });

        expect(screen.getByTestId('nc-withoutCost')).toHaveTextContent('Нет себестоимости — укажите её');
        expect(screen.queryByTestId('nc-fix')).toBeNull();
    });

    it('names the two cost prices of a product that joined two products, in roubles', () => {
        render(ProfitNotCounted, {
            props: {
                lang: 'ru',
                totals: uncountedOf({ withoutCost: 0, different: 1 }),
                variant: 'product',
                differentPrices: [30000, 32000],
                dataTest: 'nc'
            }
        });

        expect(spaced(screen.getByTestId('nc-different').textContent)).toContain(
            'Не посчитана: у товара две разные себестоимости — 300 ₽ и 320 ₽. Так бывает'
        );
        expect(screen.getByTestId('nc-different')).toHaveTextContent('Укажите одну');
    });

    describe('a marketplace whose money comes only in a file the owner loads', () => {
        const waiting = (change = {}) =>
            uncountedOf({ withoutCost: 0, coverage: coverageOf({ counted: 0, uncovered: 12 }), ...change });

        it('says on the marketplace’s card, in the marketplace’s own words, that its profit needs the reports and which ones to load', () => {
            render(ProfitNotCounted, {
                props: { lang: 'ru', totals: waiting(), marketplace: FOURTH_MARKETPLACE_CODE, dataTest: 'nc' }
            });

            expect(spaced(screen.getByTestId('nc-noReport').textContent)).toBe(
                `Прибыль ${FOURTH_MARKETPLACE_NAME}а не посчитана: ${FOURTH_MARKETPLACE_NAME} не передаёт через API, сколько он удержал — комиссию, логистику, хранение, штрафы — и сколько заплатит вам. Это есть только в финансовом отчёте из кабинета ${FOURTH_MARKETPLACE_NAME}а. Загрузите финансовые отчёты за этот период — прибыль появится сразу`
            );
            expect(screen.queryByTestId('nc-withoutCost')).toBeNull();
        });

        it('says on the business card which marketplaces’ cards hold the button, and says it without names when none is given', () => {
            const { unmount } = render(ProfitNotCounted, {
                props: {
                    lang: 'ru',
                    totals: waiting(),
                    reportFrom: [FOURTH_MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE],
                    dataTest: 'nc'
                }
            });

            expect(spaced(screen.getByTestId('nc-noReport').textContent)).toContain(
                `Загрузите финансовые отчёты на карточках маркетплейсов: ${FOURTH_MARKETPLACE_NAME} и ${SECOND_MARKETPLACE_NAME}. На каждой из них есть кнопка «Загрузить финансовый отчёт»`
            );
            unmount();

            render(ProfitNotCounted, { props: { lang: 'ru', totals: waiting(), dataTest: 'nc' } });
            expect(spaced(screen.getByTestId('nc-noReport').textContent)).toContain(
                'на карточках маркетплейсов, у которых есть кнопка «Загрузить финансовый отчёт»'
            );
        });

        it('is one sentence with its reason on «Обзор»', () => {
            render(ProfitNotCounted, {
                props: {
                    lang: 'ru',
                    totals: waiting(),
                    variant: 'short',
                    marketplace: FOURTH_MARKETPLACE_CODE,
                    dataTest: 'nc'
                }
            });

            expect(spaced(screen.getByTestId('nc-noReport').textContent)).toBe(
                'Прибыль не посчитана: для этих продаж нет финансового отчёта маркетплейса, а без него wyo не знает удержаний и выплаты. Загрузите отчёт в разделе «Прибыль»: на карточке маркетплейса есть кнопка «Загрузить финансовый отчёт».'
            );
        });

        it.each([
            [
                'the profit is counted for some sales (the card then says how many, `ProfitCoverage`)',
                { profit: 5000, coverage: coverageOf() }
            ],
            ['the profit is absent for another reason and some sales are covered', { coverage: coverageOf() }],
            ['every sale is covered', { coverage: coverageOf({ uncovered: 0 }) }],
            ['the wyo server gives no coverage', { coverage: undefined }]
        ])('gives no «report» reason when %s', (_, change) => {
            render(ProfitNotCounted, {
                props: {
                    lang: 'ru',
                    totals: waiting({ withoutCost: 3, ...change }),
                    marketplace: FOURTH_MARKETPLACE_CODE,
                    dataTest: 'nc'
                }
            });

            expect(screen.queryByTestId('nc-noReport')).toBeNull();
        });

        it('gives the report reason beside the cost-price reason when both hold', () => {
            render(ProfitNotCounted, {
                props: {
                    lang: 'ru',
                    totals: waiting({ withoutCost: 3 }),
                    marketplace: FOURTH_MARKETPLACE_CODE,
                    dataTest: 'nc'
                }
            });

            expect(screen.getByTestId('nc-noReport')).toBeInTheDocument();
            expect(screen.getByTestId('nc-withoutCost')).toHaveTextContent('у 3 проданных товаров нет себестоимости');
        });
    });
});
