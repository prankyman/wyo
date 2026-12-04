import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { MARKETPLACE_NAME, SECOND_MARKETPLACE_CODE, THIRD_MARKETPLACE_CODE } from '$test/support/marketplaces';
import { saleOf } from '$test/support/profit';
import SaleDetails from './SaleDetails.svelte';

const spaced = (text: string | null) => (text ?? '').replace(/\s/g, ' ').trim();
const PROPS = { lang: 'ru' as const, dataTest: 'sale' };

/** What a row of «Продажи и возвраты» opens: every amount of the record, the marketplace’s own words, and the link to its order. */
describe('SaleDetails', () => {
    it('lists the record: its kind, the marketplace and account, its number, the product, the moment, the units and every amount in roubles', () => {
        render(SaleDetails, {
            props: {
                ...PROPS,
                sale: saleOf({
                    buyerPrice: 220000,
                    charges: [{ kind: 'Комиссия', amount: 24000 }],
                    shown: [{ kind: 'Скидка маркетплейса', amount: 20000 }]
                })
            }
        });

        expect(screen.getByTestId('sale-kind')).toHaveTextContent('Продажа');
        expect(screen.getByTestId('sale-facts-account')).toHaveTextContent(`${MARKETPLACE_NAME} · Магазин одежды`);
        expect(screen.getByTestId('sale-facts-number')).toHaveTextContent('S9001');
        expect(screen.getByTestId('sale-facts-article')).toHaveTextContent('DRESS-RED-42');
        expect(screen.getByTestId('sale-facts-at')).toHaveTextContent('17 нояб. 2026');
        expect(screen.getByTestId('sale-facts-units')).toHaveTextContent('2');
        expect(spaced(screen.getByTestId('sale-facts-buyerPrice').textContent)).toBe('2 200,00 ₽');
        expect(spaced(screen.getByTestId('sale-facts-revenue').textContent)).toBe('2 000,00 ₽');
        expect(spaced(screen.getByTestId('sale-facts-charges-breakdown-other-amount').textContent)).toBe('240,00 ₽');
        expect(screen.getByTestId('sale-facts-charges-breakdown-other-kinds-Комиссия')).toBeInTheDocument();
        expect(spaced(screen.getByTestId('sale-facts-shown-0').textContent)).toBe('200,00 ₽');
        expect(spaced(screen.getByTestId('sale-facts-payout').textContent)).toBe('1 760,00 ₽');
        expect(screen.getByTestId('sale-facts-status')).toHaveTextContent('sale');
    });

    it('words a charge in the marketplace’s own texts when it has them for it', async () => {
        render(SaleDetails, {
            props: {
                ...PROPS,
                sale: saleOf({ marketplace: THIRD_MARKETPLACE_CODE, charges: [{ kind: 'FEE', amount: 24000 }] })
            }
        });

        const kind = 'sale-facts-charges-breakdown-other-kinds-FEE';
        expect(screen.getByTestId('sale-facts')).toHaveTextContent('Размещение товара на Маркете');
        await fireEvent.click(screen.getByTestId(`${kind}-help-button`));
        expect(screen.getByTestId(`${kind}-help-tooltip`)).toHaveTextContent('плата, которую');
    });

    it('groups the charges by kind and words a numbered kind with the marketplace’s own name when the wyo server gave it', () => {
        render(SaleDetails, {
            props: {
                ...PROPS,
                chargeNames: [
                    { marketplace: SECOND_MARKETPLACE_CODE, number: '42', name: 'Логистика', description: 'Плата.' }
                ],
                sale: saleOf({
                    marketplace: SECOND_MARKETPLACE_CODE,
                    final: true,
                    charges: [
                        { kind: '42', amount: 8000, group: 'delivery' },
                        { kind: 'commission', amount: 12000, group: 'commission' }
                    ]
                })
            }
        });

        expect(screen.getByTestId('sale-facts-charges-breakdown-delivery-kinds-42')).toHaveTextContent('Логистика');
        expect(spaced(screen.getByTestId('sale-facts-charges-breakdown-total-amount').textContent)).toBe('200,00 ₽');
    });

    it('leaves out an amount the marketplace did not give, and marks a payout wyo worked out', () => {
        render(SaleDetails, {
            props: { ...PROPS, sale: saleOf({ revenue: undefined, payout: 176000, payoutWorkedOut: true }) }
        });

        expect(screen.queryByTestId('sale-facts-buyerPrice')).toBeNull();
        expect(screen.getByTestId('sale-facts-revenue')).toHaveTextContent('—');
        expect(screen.getByTestId('sale-facts-payout-amount-worked-out')).toBeInTheDocument();
    });

    it('marks the money a document gave for the whole order and wyo split between the order’s products by their prices', async () => {
        const { unmount } = render(SaleDetails, { props: { ...PROPS, sale: saleOf({ split: true }) } });
        expect(screen.getByTestId('sale-split')).toHaveTextContent('Разделено wyo по ценам товаров в заказе');
        await fireEvent.click(screen.getByTestId('sale-split-help-button'));
        expect(screen.getByTestId('sale-split-help-tooltip')).toHaveTextContent('пропорционально их ценам');
        unmount();

        render(SaleDetails, { props: { ...PROPS, sale: saleOf() } });
        expect(screen.queryByTestId('sale-split')).toBeNull();
    });

    it('links the record to its order on «Заказы» when the order is known, and says so when it is not', () => {
        const { unmount } = render(SaleDetails, { props: { ...PROPS, sale: saleOf({ orderId: 5 }) } });
        expect(screen.getByTestId('sale-order')).toHaveAttribute('href', '/orders?order=5');
        expect(screen.getByTestId('sale-order')).toHaveTextContent('Открыть заказ ORD-77');
        unmount();

        render(SaleDetails, { props: { ...PROPS, sale: saleOf({ orderId: undefined }) } });
        expect(screen.queryByTestId('sale-order')).toBeNull();
        expect(screen.getByTestId('sale-no-order')).toHaveTextContent('wyo не нашла заказ ORD-77');
    });

    it('says what stage the record is at: waiting for the marketplace’s report, preliminary, or final', () => {
        const { unmount } = render(SaleDetails, { props: { ...PROPS, sale: saleOf({ waiting: true }) } });
        expect(screen.getByTestId('sale-stage')).toHaveTextContent('Суммы ещё не пришли');
        unmount();
        const second = render(SaleDetails, { props: { ...PROPS, sale: saleOf({ final: true }) } });
        expect(screen.getByTestId('sale-stage')).toHaveTextContent('Суммы окончательные');
        second.unmount();
        render(SaleDetails, { props: { ...PROPS, sale: saleOf() } });
        expect(screen.getByTestId('sale-stage')).toHaveTextContent('Суммы предварительные');
    });

    it('lists a row of a money document in the marketplace’s own words and says it is counted nowhere', () => {
        render(SaleDetails, { props: { ...PROPS, sale: saleOf({ rowKind: 'Прочие операции', waiting: true }) } });

        expect(screen.getByTestId('sale-kind')).toHaveTextContent('Прочие операции');
        expect(screen.getByTestId('sale-stage')).toHaveTextContent(
            'не считает ни в выручку, ни в выплату, ни в прибыль'
        );
    });

    it('marks a test record and explains each figure in its «?»', async () => {
        render(SaleDetails, { props: { ...PROPS, sale: saleOf({ test: true }) } });

        expect(screen.getByTestId('sale-test')).toBeInTheDocument();
        await fireEvent.click(screen.getByTestId('sale-facts-payout-help-button'));
        expect(screen.getByTestId('sale-facts-payout-help-tooltip')).toHaveTextContent(
            'Сколько маркетплейс переводит вам за запись'
        );
    });
});
