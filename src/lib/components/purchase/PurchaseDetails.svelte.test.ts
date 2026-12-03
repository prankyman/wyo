import { fireEvent, render, screen, within } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { MARKETPLACE_CODE, MARKETPLACE_NAME } from '$test/support/marketplaces';
import {
    deliveryOf,
    myStockOf,
    purchaseDetailsOf,
    purchaseRowOf,
    salesOf,
    settingsViewOf
} from '$test/support/purchase';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { put: vi.fn(), post: vi.fn(), delete: vi.fn() }
}));

import PurchaseDetails from './PurchaseDetails.svelte';
import type { TPurchaseDetails } from './types';

function draw(details: TPurchaseDetails = purchaseDetailsOf(), onChanged = vi.fn()): void {
    render(PurchaseDetails, { props: { lang: 'ru', details, today: '2026-12-03', onChanged } });
}

const fact = (key: string) => screen.getByTestId(`purchase-details-facts-${key}`);

/** What a row of «Закупка» opens: every number with how wyo counted it, the warehouses, and the owner's own numbers and forms. */
describe('PurchaseDetails', () => {
    it('shows the state of the product with its «?»', () => {
        draw();

        expect(screen.getByTestId('purchase-details-state')).toHaveTextContent('Пора заказать');
    });

    it('writes every number of the row with the way it was counted, for the dress that is due', () => {
        draw();

        expect(fact('speed')).toHaveTextContent(
            'За 30 дней заказано единиц товара: 96, из них отменено: 6; дней без остатка: 3. Считается так: (96 − 6) ÷ 27 = 3,3 в день.'
        );
        expect(fact('have')).toHaveTextContent('30 у маркетплейсов + 10 на моём складе = 40');
        expect(fact('onTheWay')).toHaveTextContent('0 — ни одна поставка этого товара не едет на склады маркетплейсов');
        expect(fact('ordered')).toHaveTextContent(
            '20 — записи «Заказано у поставщика», которые ещё не закрыты кнопкой «Пришло»'
        );
        expect(fact('total')).toHaveTextContent('40 + 0 + 20 = 60');
        expect(fact('lasts')).toHaveTextContent('12 дней: «Есть сейчас» (40), поделённое на скорость продаж');
        expect(fact('orderBy')).toHaveTextContent('сегодня: сегодня + (всего с заказанным ÷ продаж в день');
        expect(fact('buy')).toHaveTextContent(
            '144: продаж в день × (срок поставки 21 + запас на 30 + страховой запас 7) − всего с заказанным (60), с округлением вверх до целой единицы и до кратности 12'
        );
        expect(fact('sum').textContent?.replace(/\s/g, ' ')).toContain(
            '43 200,00 ₽: «Купить» (144) × себестоимость одной единицы (300,00 ₽)'
        );
    });

    it('writes «В пути» with the planned units and the deliveries long on their way, and lists every delivery', () => {
        draw(
            purchaseDetailsOf({
                product: purchaseRowOf({ onTheWay: 30, planned: 40, long: 1, total: 90 }),
                deliveries: [deliveryOf(), deliveryOf({ number: '2', counts: 'planned', units: 40, planned: 40 })]
            })
        );

        expect(fact('onTheWay')).toHaveTextContent(
            '30 едут на склады маркетплейсов и ещё не приняты; ещё 40 запланировано, но не отправлено, — не считается; 1 поставка давно в пути — не считается'
        );
        expect(fact('total')).toHaveTextContent('40 + 30 + 20 = 90');
        expect(screen.getByTestId('purchase-details-deliveries-item-0')).toHaveTextContent('Поставка № 4560123');
        expect(screen.getByTestId('purchase-details-deliveries-item-1-counts')).toHaveTextContent('Запланировано');
    });

    it('says «не видно» with the reason for a marketplace whose key hides the goods on their way, never 0', () => {
        const hidden = [{ accountName: 'Магазин одежды', marketplace: MARKETPLACE_CODE, category: 'supplies' }];
        draw(purchaseDetailsOf({ product: purchaseRowOf({ onTheWay: 0, hidden }) }));

        expect(fact('onTheWay')).toHaveTextContent(`не видно: ${MARKETPLACE_NAME}, Магазин одежды`);
        expect(fact('onTheWay')).not.toHaveTextContent(/^\s*0/);
        expect(
            fact('onTheWay'),
            'nothing was counted, so the mark of a counted number is not there'
        ).not.toHaveTextContent('посчитано wyo');
        expect(screen.getByTestId('purchase-details-hidden-0')).toHaveTextContent('Без категории «Поставки»');
    });

    it('marks which numbers wyo counted and which the owner typed', () => {
        draw();

        expect(fact('speed')).toHaveTextContent('посчитано wyo');
        expect(fact('buy')).toHaveTextContent('посчитано wyo');
        expect(fact('ordered')).toHaveTextContent('ваши данные');
    });

    it('says only the owner’s units when no marketplace gave «Доступно»', () => {
        draw(purchaseDetailsOf({ product: purchaseRowOf({ marketplaces: undefined, mine: 10, have: 10, total: 30 }) }));

        expect(fact('have')).toHaveTextContent(
            '10 на моём складе = 10. Ни один маркетплейс не назвал число «Доступно»'
        );
    });

    it('says why there is no speed, and writes a dash for what depends on it', () => {
        draw(
            purchaseDetailsOf({
                product: purchaseRowOf({
                    state: 'noSales',
                    urgent: false,
                    sales: salesOf({ ordered: 0, cancelled: 0, units: 0, why: 'noSales' }),
                    lasts: undefined,
                    orderBy: undefined,
                    buy: 0,
                    sum: undefined
                })
            })
        );

        expect(fact('speed')).toHaveTextContent('За 30 дней не заказано ни одной единицы товара, которую не отменили');
        expect(fact('lasts')).toHaveTextContent('—');
        expect(fact('orderBy')).toHaveTextContent('—');
        expect(fact('buy')).toHaveTextContent('—');
        expect(fact('sum')).toHaveTextContent('—');
    });

    it('says nothing is to be bought when the stock covers the delivery, the cover and the safety stock', () => {
        draw(purchaseDetailsOf({ product: purchaseRowOf({ state: 'enough', urgent: false, buy: 0, sum: undefined }) }));

        expect(fact('buy')).toHaveTextContent('0: покупать не нужно');
    });

    it('says that the cost price is missing, and where to type it, when there is none', () => {
        draw(purchaseDetailsOf({ product: purchaseRowOf({ price: undefined, sum: undefined }) }));

        expect(fact('sum')).toHaveTextContent('нет себестоимости — укажите её на странице «Прибыль»');
        expect(fact('sum')).not.toHaveTextContent('посчитано');
    });

    it('says the record of stock began on a later day, so the days before count as days with stock', () => {
        draw();

        expect(screen.getByTestId('purchase-details-since')).toHaveTextContent(
            'wyo ведёт историю остатков с 20 нояб. 2026 г.: дни до этого считаются днями с остатком'
        );
    });

    it('says there is no record of stock yet when it did not begin', () => {
        draw(purchaseDetailsOf({ since: undefined }));

        expect(screen.getByTestId('purchase-details-since')).toHaveTextContent('wyo ещё не вела историю остатков');
    });

    it('says nothing about the record of stock when it covers the whole period', () => {
        draw(purchaseDetailsOf({ since: '2026-11-03' }));

        expect(screen.queryByTestId('purchase-details-since')).toBeNull();
    });

    it('draws the warehouses and the owner’s three blocks: settings, «На моём складе» and «Заказано у поставщика»', () => {
        draw();

        expect(
            within(screen.getByTestId('purchase-details-places-table')).getByTestId('purchase-details-places-row')
        ).toHaveTextContent('Коледино');
        expect(screen.getByTestId('purchase-settings')).toBeInTheDocument();
        expect(screen.getByTestId('purchase-mine')).toBeInTheDocument();
        expect(screen.getByTestId('purchase-orders-title')).toBeInTheDocument();
    });

    it('starts the settings from what the product keeps and the stock from what the owner typed', () => {
        draw(
            purchaseDetailsOf({
                settings: settingsViewOf({ leadDays: { value: 30, own: true } }),
                mine: myStockOf({ units: 77 })
            })
        );

        expect(screen.getByTestId('purchase-settings-leadDays-box')).toHaveValue('30');
        expect(screen.getByTestId('purchase-mine-units-box')).toHaveValue('77');
    });

    it('offers no form for a product with neither a barcode nor an article, and says what to do', () => {
        draw(purchaseDetailsOf({ hasKeys: false }));

        expect(screen.getByTestId('purchase-details-no-keys')).toHaveTextContent('нет ни штрихкода, ни артикула');
        expect(screen.queryByTestId('purchase-settings')).toBeNull();
        expect(screen.queryByTestId('purchase-mine')).toBeNull();
        expect(screen.queryByTestId('purchase-orders-title')).toBeNull();
        expect(fact('speed')).toBeInTheDocument();
    });

    it('explains the numbers behind the «?» of their heading and every fact', async () => {
        draw();

        await fireEvent.click(screen.getByTestId('purchase-details-numbers-help-button'));
        expect(screen.getByTestId('purchase-details-numbers-help-tooltip')).toHaveTextContent('«посчитано wyo»');
        await fireEvent.click(screen.getByTestId('purchase-details-facts-total-help-button'));
        expect(screen.getByTestId('purchase-details-facts-total-help-tooltip')).toHaveTextContent('40 + 20 = 60');
    });
});
