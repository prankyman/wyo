import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { costProductOf } from '$test/support/profit';
import { sendForm } from '$test/support/superform-answer';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { put: vi.fn() }
}));

import { api } from '$lib/api/api';
import CostPriceForm from './CostPriceForm.svelte';

const put = vi.mocked(api.put);
const PROPS = { lang: 'ru' as const, today: '2026-11-18', id: 'cost' };

afterEach(() => put.mockReset());

/** The form that keeps one product's cost price of one unit and the day it starts on. */
describe('CostPriceForm', () => {
    it('starts from the price that counts today and from today, sends the typed roubles as exact kopecks, keeps the values and tells the page', async () => {
        const kept = costProductOf({ history: [{ from: '2026-11-18', price: 30050, source: 'typed' }] });
        put.mockResolvedValue({ ok: true, data: kept });
        const onSaved = vi.fn();
        render(CostPriceForm, { props: { ...PROPS, product: costProductOf(), onSaved } });

        expect(screen.getByTestId('cost-price')).toHaveValue('300');
        expect(screen.getByTestId('cost-from')).toHaveValue('2026-11-18');
        await fireEvent.input(screen.getByTestId('cost-price'), { target: { value: '300,5' } });
        await sendForm(screen.getByTestId('cost'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(kept));
        expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/cost-prices', {
            product: 'b:2040000000017',
            price: 30050,
            from: '2026-11-18'
        });
        expect(screen.getByTestId('cost-price')).toHaveValue('300,5');
        expect(screen.getByTestId('cost-answer-saved')).toHaveTextContent('Себестоимость сохранена');
    });

    it('asks for the price when the product has none yet, and sends nothing until it is a sum in roubles', async () => {
        render(CostPriceForm, { props: { ...PROPS, product: costProductOf({ history: [] }), onSaved: vi.fn() } });

        expect(screen.getByTestId('cost-price')).toHaveValue('');
        await sendForm(screen.getByTestId('cost'));
        await waitFor(() =>
            expect(screen.getByTestId('cost-price-field')).toHaveTextContent('Это поле нужно заполнить.')
        );

        await fireEvent.input(screen.getByTestId('cost-price'), { target: { value: '300,555' } });
        await sendForm(screen.getByTestId('cost'));
        await waitFor(() =>
            expect(screen.getByTestId('cost-price-field')).toHaveTextContent('Здесь нужна сумма в рублях')
        );
        expect(put).not.toHaveBeenCalled();
    });

    it('starts with an empty box for a product whose parts have different prices: wyo does not choose one of them', () => {
        render(CostPriceForm, {
            props: { ...PROPS, product: costProductOf({ history: [], different: [30000, 32000] }), onSaved: vi.fn() }
        });

        expect(screen.getByTestId('cost-price')).toHaveValue('');
    });

    it('takes the price of the latest day that has come, not one that starts later', () => {
        render(CostPriceForm, {
            props: {
                ...PROPS,
                product: costProductOf({
                    history: [
                        { from: '2026-11-01', price: 30000, source: 'typed' },
                        { from: '2026-12-01', price: 35000, source: 'typed' }
                    ]
                }),
                onSaved: vi.fn()
            }
        });

        expect(screen.getByTestId('cost-price')).toHaveValue('300');
    });

    it('words the wyo server’s refusal under the form and keeps what was typed', async () => {
        put.mockResolvedValue({ ok: false, status: 400, refusal: { code: 'bad_request' } });
        render(CostPriceForm, { props: { ...PROPS, product: costProductOf(), onSaved: vi.fn() } });

        await sendForm(screen.getByTestId('cost'));

        await waitFor(() => expect(screen.getByTestId('cost-answer-error')).toHaveTextContent('не поняла запрос'));
        expect(screen.getByTestId('cost-price')).toHaveValue('300');
    });

    it('explains both fields in «?» in the words of the plan, with an example', async () => {
        render(CostPriceForm, { props: { ...PROPS, product: costProductOf(), onSaved: vi.fn() } });

        await fireEvent.click(screen.getByTestId('cost-price-help-button'));
        expect(screen.getByTestId('cost-price-help-tooltip')).toHaveTextContent(
            'Сколько вам стоила одна единица этого товара: закупка, доставка до вас, упаковка — всё, что вы платите до отправки маркетплейсу. wyo умножает её на число проданных единиц. Например, при себестоимости 300 ₽ и 4 проданных единицах себестоимость продаж — 1 200 ₽'
        );
        await fireEvent.click(screen.getByTestId('cost-from-help-button'));
        expect(screen.getByTestId('cost-from-help-tooltip')).toHaveTextContent(
            'С этого дня wyo считает прибыль по новой цене; продажи до этого дня остаются по прежней. Первая цена товара действует и для всех продаж до неё, потому что более ранней цены нет'
        );
        expect(screen.getByTestId('cost-price-field')).toHaveTextContent('Себестоимость одной единицы товара, ₽');
        expect(screen.getByTestId('cost-from-field')).toHaveTextContent('Действует с');
    });

    it('says a product with neither a barcode nor an article cannot keep a price, and draws no form', () => {
        render(CostPriceForm, { props: { ...PROPS, product: costProductOf({ canKeep: false }), onSaved: vi.fn() } });

        expect(screen.getByTestId('cost-cannot-keep')).toHaveTextContent('нет ни штрихкода, ни артикула');
        expect(screen.queryByTestId('cost')).toBeNull();
    });
});
