import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import {
    FOURTH_MARKETPLACE_CODE,
    FOURTH_MARKETPLACE_NAME,
    MARKETPLACE_CODE,
    MARKETPLACE_NAME,
    SECOND_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_CODE,
    THIRD_MARKETPLACE_NAME
} from '$test/support/marketplaces';
import { coverageOf, reportAccountOf, totalsOf, uncountedOf } from '$test/support/profit';
import ProfitTotals from './ProfitTotals.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');
const PROPS = { lang: 'ru' as const, taxRate: 0, taxBase: 'revenue' as const, dataTest: 'card' };

/** One card of numbers: a marketplace's, or the whole business's, for the period. */
describe('ProfitTotals', () => {
    it('names the marketplace and draws every number of its period: sold, returned, revenue, payout, cost, profit — each in roubles', () => {
        render(ProfitTotals, {
            props: {
                ...PROPS,
                marketplace: MARKETPLACE_CODE,
                mark: 'plum',
                countedBy: [MARKETPLACE_CODE],
                totals: totalsOf()
            }
        });

        expect(screen.getByTestId('card-name')).toHaveTextContent(MARKETPLACE_NAME);
        expect(screen.getByTestId('card-facts-sold')).toHaveTextContent('4');
        expect(screen.getByTestId('card-facts-returned')).toHaveTextContent('1');
        expect(spaced(screen.getByTestId('card-facts-revenue').textContent)).toBe('1 000,00 ₽');
        expect(spaced(screen.getByTestId('card-facts-payout').textContent)).toBe('880,00 ₽');
        expect(spaced(screen.getByTestId('card-facts-cost').textContent)).toBe('300,00 ₽');
        expect(spaced(screen.getByTestId('card-facts-profit').textContent)).toBe('580,00 ₽');
        expect(screen.queryByTestId('card-facts-refused')).toBeNull();
        expect(screen.queryByTestId('card-not-counted')).toBeNull();
    });

    it('says «Предварительно» with its «?» in the words of the plan while an amount is a quick one, and says nothing once the numbers are final', async () => {
        const { unmount } = render(ProfitTotals, {
            props: { ...PROPS, countedBy: [], totals: totalsOf({ preliminary: true }) }
        });

        expect(screen.getByTestId('card-preliminary')).toHaveTextContent('Предварительно');
        await fireEvent.click(screen.getByTestId('card-preliminary-help-button'));
        expect(screen.getByTestId('card-preliminary-help-tooltip')).toHaveTextContent(
            'Так маркетплейс показывает продажу сразу после неё. Позже он уточняет суммы в своём финансовом отчёте и добавляет расходы, которых здесь нет: доставку, хранение, штрафы. Поэтому прибыль здесь может быть больше настоящей.'
        );
        unmount();

        render(ProfitTotals, { props: { ...PROPS, countedBy: [], totals: totalsOf({ preliminary: false }) } });
        expect(screen.queryByTestId('card-preliminary')).toBeNull();
    });

    it('lists the charges kept inside the payout by group, each group opening onto the marketplace’s own words, and the units refused before receipt when there are some', async () => {
        render(ProfitTotals, {
            props: {
                ...PROPS,
                marketplace: THIRD_MARKETPLACE_CODE,
                countedBy: [THIRD_MARKETPLACE_CODE],
                totals: totalsOf({
                    refused: 2,
                    charges: [
                        { kind: 'FEE', amount: 9000, group: 'commission' },
                        { kind: 'AGENCY', amount: 3000, group: 'commission' }
                    ]
                })
            }
        });

        const breakdown = within(screen.getByTestId('card-facts-charges'));
        expect(spaced(breakdown.getByTestId('card-facts-charges-breakdown-commission-amount').textContent)).toBe(
            '120,00 ₽'
        );
        expect(breakdown.getByText('Размещение товара на Маркете')).toBeInTheDocument();
        expect(breakdown.getByText('Приём платежа покупателя')).toBeInTheDocument();
        await fireEvent.click(screen.getByTestId('card-facts-charges-breakdown-commission-kinds-FEE-help-button'));
        expect(screen.getByTestId('card-facts-charges-breakdown-commission-kinds-FEE-help-tooltip')).toHaveTextContent(
            `плата, которую ${THIRD_MARKETPLACE_NAME} удерживает`
        );
        expect(screen.getByTestId('card-facts-refused')).toHaveTextContent('2');
        expect(screen.queryByTestId('card-facts-withheld')).toBeNull();
    });

    it('lists the charges beyond the payout, with the part that belongs to no product, and words a numbered kind with the marketplace’s own name', () => {
        render(ProfitTotals, {
            props: {
                ...PROPS,
                marketplace: SECOND_MARKETPLACE_CODE,
                countedBy: [SECOND_MARKETPLACE_CODE],
                chargeNames: [
                    { marketplace: SECOND_MARKETPLACE_CODE, number: '42', name: 'Логистика', description: 'Плата.' }
                ],
                totals: totalsOf({
                    final: true,
                    beyond: [{ kind: '42', amount: 50000, group: 'delivery' }],
                    beyondTotal: 50000,
                    withoutProduct: 20000
                })
            }
        });

        expect(screen.getByTestId('card-facts-beyond')).toHaveTextContent('Логистика');
        expect(spaced(screen.getByTestId('card-facts-beyond-breakdown-without-product-amount').textContent)).toBe(
            '200,00 ₽'
        );
    });

    it.each([
        ['final', { preliminary: false, final: true }, 'Окончательно'],
        ['partly', { preliminary: true, final: true }, 'Частично предварительно']
    ])('marks a card «%s» when its amounts come from the money documents, with its «?»', async (key, stage, words) => {
        render(ProfitTotals, { props: { ...PROPS, countedBy: [], totals: totalsOf(stage) } });

        expect(screen.getByTestId(`card-${key}`)).toHaveTextContent(words);
        expect(screen.queryByTestId('card-preliminary')).toBeNull();
        await fireEvent.click(screen.getByTestId(`card-${key}-help-button`));
        expect(screen.getByTestId(`card-${key}-help-tooltip`)).toHaveTextContent('финансов');
    });

    it('shows what the marketplace kept as the price minus the payout, marked as wyo’s, when the marketplace names no charge', () => {
        render(ProfitTotals, { props: { ...PROPS, countedBy: [MARKETPLACE_CODE], totals: totalsOf({ charges: [] }) } });

        expect(spaced(screen.getByTestId('card-facts-withheld-amount').textContent)).toContain('120,00 ₽');
        expect(screen.getByTestId('card-facts-withheld-amount-worked-out')).toHaveTextContent('посчитано wyo');
    });

    it('does not work the difference out while some records have no payout yet, because their price would be counted as kept', () => {
        render(ProfitTotals, { props: { ...PROPS, countedBy: [], totals: totalsOf({ charges: [], noPayout: 1 }) } });

        expect(screen.queryByTestId('card-facts-withheld')).toBeNull();
    });

    it('draws «Что учтено» of each marketplace named, from the marketplace’s own text of what its quick reading holds', () => {
        render(ProfitTotals, {
            props: {
                ...PROPS,
                countedBy: [MARKETPLACE_CODE, SECOND_MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE],
                totals: totalsOf()
            }
        });

        const counted = within(screen.getByTestId('card-counted'));
        expect(counted.getByTestId(`card-counted-${MARKETPLACE_CODE}`)).toHaveTextContent(
            'приходят позже, в недельном отчёте о реализации'
        );
        expect(counted.getByTestId(`card-counted-${SECOND_MARKETPLACE_CODE}`)).toHaveTextContent(
            'В списке отправлений учтены цена, комиссия и выплата'
        );
        expect(counted.getByTestId(`card-counted-${THIRD_MARKETPLACE_CODE}`)).toHaveTextContent(
            'В списке заказов учтены цена и удержания каждого заказа'
        );
    });

    it('is «Весь бизнес» when no marketplace is named', () => {
        render(ProfitTotals, { props: { ...PROPS, countedBy: [], totals: totalsOf() } });

        expect(screen.getByTestId('card-name')).toHaveTextContent('Весь бизнес');
        expect(screen.queryByTestId('card-mark')).toBeNull();
    });

    it('draws the tax and the profit after tax when a rate is set, and says where the rate is set when it is not', () => {
        const { unmount } = render(ProfitTotals, {
            props: { ...PROPS, taxRate: 600, countedBy: [], totals: totalsOf({ tax: 6000, afterTax: 52000 }) }
        });

        expect(spaced(screen.getByTestId('card-facts-tax-amount').textContent)).toContain('60,00 ₽');
        expect(spaced(screen.getByTestId('card-facts-afterTax-amount').textContent)).toContain('520,00 ₽');
        unmount();

        render(ProfitTotals, {
            props: { ...PROPS, taxRate: 0, countedBy: [], totals: totalsOf({ tax: undefined, afterTax: 58000 }) }
        });
        expect(screen.getByTestId('card-facts-tax')).toHaveTextContent(
            'Ставка налога не задана. Её можно указать в разделе «Настройки»'
        );
        expect(spaced(screen.getByTestId('card-facts-afterTax-amount').textContent)).toContain('580,00 ₽');
    });

    it('draws no profit, tax or profit after tax, and says why and what to do instead, when a product has no cost price', () => {
        render(ProfitTotals, {
            props: {
                ...PROPS,
                countedBy: [],
                taxRate: 600,
                totals: uncountedOf(),
                productsHref: '/profit?tab=products&filter=withoutCost'
            }
        });

        expect(screen.queryByTestId('card-facts-profit')).toBeNull();
        expect(screen.queryByTestId('card-facts-tax')).toBeNull();
        expect(screen.queryByTestId('card-facts-afterTax')).toBeNull();
        expect(screen.getByTestId('card-facts-payout')).toBeInTheDocument();
        expect(screen.getByTestId('card-not-counted-withoutCost')).toHaveTextContent(
            'Прибыль не посчитана: у 12 проданных товаров'
        );
        expect(screen.getByTestId('card-not-counted-products-link')).toHaveAttribute(
            'href',
            '/profit?tab=products&filter=withoutCost'
        );
    });

    describe('a marketplace whose money comes in a file the owner loads', () => {
        const FILE = {
            ...PROPS,
            marketplace: FOURTH_MARKETPLACE_CODE,
            countedBy: [FOURTH_MARKETPLACE_CODE],
            reportAccounts: [reportAccountOf()],
            onLoaded: () => {}
        };
        const waiting = uncountedOf({ withoutCost: 0, coverage: coverageOf({ counted: 0, uncovered: 12 }) });

        it('says why its profit is not counted, offers the button that loads a report, the returns note and the closed steps to an exact profit', () => {
            render(ProfitTotals, { props: { ...FILE, totals: waiting } });

            expect(spaced(screen.getByTestId('card-not-counted-noReport').textContent)).toContain(
                `${FOURTH_MARKETPLACE_NAME} не передаёт через API`
            );
            expect(screen.queryByTestId('card-coverage')).toBeNull();
            expect(screen.getByTestId('card-upload-load')).toHaveTextContent('Загрузить финансовый отчёт');
            expect(screen.getByTestId('card-returns')).toHaveTextContent(
                `${FOURTH_MARKETPLACE_NAME} не сообщает о возвратах через API — возврат появится, когда его покажет финансовый отчёт.`
            );
            const howTo = screen.getByTestId('card-howto');
            expect(howTo).not.toHaveAttribute('open');
            expect(screen.getByTestId('card-howto-heading')).toHaveTextContent(
                `Как получить точную прибыль ${FOURTH_MARKETPLACE_NAME}а`
            );
            expect(within(howTo).getByTestId('card-howto-steps-1')).toHaveTextContent(
                'Укажите себестоимость каждого товара.'
            );
            expect(spaced(within(howTo).getByTestId('card-howto-steps-2').textContent)).toContain(
                `После каждой выплаты ${FOURTH_MARKETPLACE_NAME}а скачайте финансовый отчёт в кабинете и загрузите его сюда`
            );
            expect(within(howTo).getByTestId('card-howto-steps-3')).toHaveTextContent(
                'Рекламу wyo читает сам. Без отчёта wyo знает выручку и цены, но не знает удержаний и выплаты.'
            );
        });

        it('says how many sales the profit is counted for when some are covered, and keeps the button', () => {
            render(ProfitTotals, { props: { ...FILE, totals: totalsOf({ coverage: coverageOf() }) } });

            expect(spaced(screen.getByTestId('card-coverage-text').textContent)).toBe(
                'Посчитано по 340 продажам из 352: для 12 продаж с 20 ноября ещё нет финансового отчёта'
            );
            expect(screen.queryByTestId('card-not-counted-noReport')).toBeNull();
            expect(screen.getByTestId('card-upload-load')).toBeInTheDocument();
        });

        it('is decided by the accounts the page gives and never by the marketplace’s name: with no account that loads a file the card has no button, no steps and no returns note', () => {
            render(ProfitTotals, { props: { ...FILE, reportAccounts: [], totals: totalsOf() } });

            expect(screen.queryByTestId('card-upload')).toBeNull();
            expect(screen.queryByTestId('card-howto')).toBeNull();
            expect(screen.queryByTestId('card-returns')).toBeNull();
        });

        it('on the business card says how many sales are covered and which marketplaces’ cards hold the button, and has no button of its own', () => {
            render(ProfitTotals, {
                props: {
                    ...PROPS,
                    countedBy: [FOURTH_MARKETPLACE_CODE],
                    reportFrom: [FOURTH_MARKETPLACE_CODE],
                    totals: uncountedOf({ withoutCost: 0, coverage: coverageOf({ counted: 0, uncovered: 3 }) })
                }
            });

            expect(spaced(screen.getByTestId('card-not-counted-noReport').textContent)).toContain(
                `на карточках маркетплейсов: ${FOURTH_MARKETPLACE_NAME}. На каждой из них есть кнопка «Загрузить финансовый отчёт»`
            );
            expect(screen.queryByTestId('card-upload')).toBeNull();
        });
    });
});
