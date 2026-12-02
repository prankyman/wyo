import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_NAME, SECOND_MARKETPLACE_CODE } from '$test/support/marketplaces';
import {
    controlMarkOf,
    moneyAccountOf,
    moneyDocumentListOf,
    moneyDocumentOf,
    moneyPeriodOf
} from '$test/support/profit';
import MoneyDocumentList from './MoneyDocumentList.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ');
const PROPS = { lang: 'ru' as const, dataTest: 'docs' };

/** «Отчёты маркетплейса»: the money documents each account's marketplace gave, with the time each was read and how it stands against the marketplace's own total. */
describe('MoneyDocumentList', () => {
    it('is a section closed on arrival that says what it holds, and opens onto the documents of each account', async () => {
        render(MoneyDocumentList, { props: { ...PROPS, list: moneyDocumentListOf() } });

        const section = screen.getByTestId('docs');
        expect(section).not.toHaveAttribute('open');
        expect(screen.getByTestId('docs-heading')).toHaveTextContent('Отчёты маркетплейса');
        await fireEvent.click(screen.getByTestId('docs-help-button'));
        expect(screen.getByTestId('docs-help-tooltip')).toHaveTextContent('wyo читает отчёты раз в сутки');
        expect(screen.getByTestId('docs-7-name')).toHaveTextContent(`${MARKETPLACE_NAME} · Магазин одежды`);
    });

    it('lists a document with its number, its span of days, the time it was read, the marketplace’s total, wyo’s sum and the mark', () => {
        render(MoneyDocumentList, {
            props: {
                ...PROPS,
                list: moneyDocumentListOf({
                    accounts: [
                        moneyAccountOf({
                            documents: [
                                moneyDocumentOf({
                                    control: 1234500,
                                    total: 1234400,
                                    mark: controlMarkOf({ state: 'differs', difference: -100 })
                                })
                            ]
                        })
                    ]
                })
            }
        });

        const table = within(screen.getByTestId('docs-7-documents-table'));
        expect(table.getByTestId('docs-7-documents-number')).toHaveTextContent('5001');
        expect(table.getByTestId('docs-7-documents-span')).toHaveTextContent('10 нояб. 2026 г. — 16 нояб. 2026 г.');
        expect(table.getByTestId('docs-7-documents-readAt')).toHaveTextContent('18 нояб. 2026 г.');
        expect(spaced(table.getByTestId('docs-7-documents-control-amount').textContent)).toBe('12 345,00 ₽');
        expect(spaced(table.getByTestId('docs-7-documents-total-amount').textContent)).toBe('12 344,00 ₽');
        expect(table.getByTestId('docs-7-documents-mark-badge')).toHaveTextContent('Не сходится на 1 ₽');
    });

    it('draws a dash for a document the marketplace gives no total for, and lists the months an account’s balance covers with the days read', () => {
        render(MoneyDocumentList, {
            props: {
                ...PROPS,
                list: moneyDocumentListOf({
                    accounts: [
                        moneyAccountOf({
                            accountId: 8,
                            accountName: 'Кабинет',
                            marketplace: SECOND_MARKETPLACE_CODE,
                            documents: [
                                moneyDocumentOf({
                                    number: '2026-10-31',
                                    from: '2026-10-31',
                                    to: '2026-10-31',
                                    control: undefined,
                                    mark: controlMarkOf({ state: 'none' })
                                })
                            ],
                            periods: [moneyPeriodOf({ documents: 17, mark: controlMarkOf({ state: 'partial' }) })]
                        })
                    ]
                })
            }
        });

        expect(
            within(screen.getByTestId('docs-8-documents-table')).getByTestId('docs-8-documents-control')
        ).toHaveTextContent('—');
        const periods = within(screen.getByTestId('docs-8-periods-table'));
        expect(periods.getByTestId('docs-8-periods-span')).toHaveTextContent('01 нояб. 2026 г. — 30 нояб. 2026 г.');
        expect(periods.getByTestId('docs-8-periods-days')).toHaveTextContent('17');
        expect(spaced(periods.getByTestId('docs-8-periods-control-amount').textContent)).toBe('50 000,00 ₽');
        expect(periods.getByTestId('docs-8-periods-mark-badge')).toHaveTextContent('Прочитаны не все дни');
    });

    it('counts a document whose days lie inside a listed month in that month’s row and does not list it again; a day outside every month is listed', () => {
        const day = (number: string) =>
            moneyDocumentOf({
                number,
                from: number,
                to: number,
                control: undefined,
                mark: controlMarkOf({ state: 'none' })
            });
        render(MoneyDocumentList, {
            props: {
                ...PROPS,
                list: moneyDocumentListOf({
                    accounts: [
                        moneyAccountOf({
                            accountId: 8,
                            marketplace: SECOND_MARKETPLACE_CODE,
                            documents: [day('2026-11-01'), day('2026-11-17')],
                            periods: [moneyPeriodOf({ documents: 2 })]
                        }),
                        moneyAccountOf({
                            accountId: 9,
                            marketplace: SECOND_MARKETPLACE_CODE,
                            documents: [day('2026-10-31'), day('2026-11-17')],
                            periods: [moneyPeriodOf({ documents: 1 })]
                        })
                    ]
                })
            }
        });

        expect(screen.queryByTestId('docs-8-documents-table')).toBeNull();
        expect(within(screen.getByTestId('docs-8-periods-table')).getByTestId('docs-8-periods-days')).toHaveTextContent(
            '2'
        );
        expect(screen.queryByTestId('docs-8-none')).toBeNull();
        const listed = within(screen.getByTestId('docs-9-documents-table')).getAllByTestId('docs-9-documents-number');
        expect(listed.map((cell) => cell.textContent?.trim())).toEqual(['2026-10-31']);
    });

    it('says an account has no document in the period, and says there is no document at all when no account has one', () => {
        const { unmount } = render(MoneyDocumentList, {
            props: {
                ...PROPS,
                list: moneyDocumentListOf({ accounts: [moneyAccountOf({ documents: [], periods: [] })] })
            }
        });
        expect(screen.getByTestId('docs-7-none')).toHaveTextContent(
            'Для аккаунта «Магазин одежды» отчётов за этот период нет'
        );
        unmount();

        render(MoneyDocumentList, { props: { ...PROPS, list: moneyDocumentListOf({ accounts: [] }) } });
        expect(screen.getByTestId('docs-empty')).toHaveTextContent('Финансовых отчётов пока нет');
    });

    it('says the list is loading while the wyo server has not answered', () => {
        render(MoneyDocumentList, { props: { ...PROPS, list: null } });

        expect(screen.getByTestId('docs-loading')).toHaveTextContent('Список отчётов загружается');
    });
});
