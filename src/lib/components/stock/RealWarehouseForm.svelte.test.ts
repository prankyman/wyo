import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { MARKETPLACE, SECOND_MARKETPLACE } from '$test/support/marketplaces';
import { sendForm } from '$test/support/superform-answer';
import { placeOf, realWarehouseOf, secondPlaceOf } from '$test/support/stock';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { post: vi.fn(), put: vi.fn() }
}));

import { api } from '$lib/api/api';
import RealWarehouseForm from './RealWarehouseForm.svelte';

const post = vi.mocked(api.post);
const put = vi.mocked(api.put);
const OWN = placeOf({ id: 'own-1', own: true, warehouseName: 'Коледино', warehouse: '1' });
const FIRST = placeOf();
const SECOND = secondPlaceOf();
const PROPS = {
    lang: 'ru' as const,
    marketplaces: [MARKETPLACE, SECOND_MARKETPLACE],
    id: 'real-form'
};

afterEach(() => {
    post.mockReset();
    put.mockReset();
});

/** «Объединить склады» and «Изменить» of a real warehouse: its name and the places ticked. */
describe('RealWarehouseForm', () => {
    it('offers only the seller’s warehouses to tick, each with its marketplace, account and name, and none ticked', () => {
        render(RealWarehouseForm, { props: { ...PROPS, places: [OWN, FIRST, SECOND], onSaved: vi.fn() } });

        const places = screen.getAllByTestId('real-form-place');
        expect(places.map((place) => place.getAttribute('data-place-id'))).toEqual(['wh-7-501', 'oz-8-9']);
        expect(places[0]).toHaveTextContent('Магазин одежды');
        expect(places[0]).toHaveTextContent('Склад на Ленина');
        expect(places[1]).toHaveTextContent('Магазин платьев');
        expect(places[1]).toHaveTextContent('Основной');
        for (const box of screen.getAllByTestId('real-form-place-box')) expect(box).not.toBeChecked();
        expect(screen.getByTestId('real-form-send')).toHaveTextContent('Объединить');
    });

    it('sends the name and the ticked places to the add call, tells the page and empties itself for the next warehouse', async () => {
        post.mockResolvedValue({ ok: true, data: realWarehouseOf() });
        const onSaved = vi.fn();
        render(RealWarehouseForm, { props: { ...PROPS, places: [FIRST, SECOND], onSaved } });

        await fireEvent.input(screen.getByTestId('real-form-name'), { target: { value: 'Склад на Ленина' } });
        const boxes = screen.getAllByTestId('real-form-place-box');
        await fireEvent.click(boxes[0]);
        await fireEvent.click(boxes[1]);
        await sendForm(screen.getByTestId('real-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledOnce());
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/stock/real-warehouses', {
            name: 'Склад на Ленина',
            places: [
                { accountId: 7, warehouse: '501' },
                { accountId: 8, warehouse: '9' }
            ]
        });
        expect(screen.getByTestId('real-form-answer-saved')).toHaveTextContent('Склады объединены.');
        expect(screen.getByTestId('real-form-name')).toHaveValue('');
        for (const box of screen.getAllByTestId('real-form-place-box')) expect(box).not.toBeChecked();
    });

    it('refuses a name left empty and fewer than two ticks in the browser, before anything is sent', async () => {
        render(RealWarehouseForm, { props: { ...PROPS, places: [FIRST, SECOND], onSaved: vi.fn() } });

        await fireEvent.click(screen.getAllByTestId('real-form-place-box')[0]);
        await sendForm(screen.getByTestId('real-form'));

        await waitFor(() => expect(screen.getByTestId('real-form-name-field')).toHaveTextContent('нужно заполнить'));
        expect(screen.getByTestId('real-form-places-error')).toHaveTextContent('Отметьте не меньше двух складов');
        expect(post).not.toHaveBeenCalled();
    });

    it('shows a warehouse that is already in another real warehouse dimmed and unticked, with the name of that warehouse', () => {
        const taken = placeOf({ realId: 9, realName: 'Старый склад' });
        render(RealWarehouseForm, { props: { ...PROPS, places: [taken, SECOND], onSaved: vi.fn() } });

        const [first, second] = screen.getAllByTestId('real-form-place');
        expect(within(first).getByTestId('real-form-place-box')).toBeDisabled();
        expect(within(first).getByTestId('real-form-place-taken')).toHaveTextContent('уже входит в «Старый склад»');
        expect(within(second).getByTestId('real-form-place-box')).toBeEnabled();
        expect(within(second).queryByTestId('real-form-place-taken')).toBeNull();
    });

    it('starts a changing form from the warehouse’s name and its places ticked, lets its own places be ticked, sends them to the save call and keeps the values', async () => {
        put.mockResolvedValue({ ok: true, data: realWarehouseOf({ name: 'Основной' }) });
        const onSaved = vi.fn();
        const own = placeOf({ realId: 3, realName: 'Склад на Ленина' });
        const second = secondPlaceOf({ realId: 3, realName: 'Склад на Ленина' });
        render(RealWarehouseForm, {
            props: { ...PROPS, places: [own, second], warehouse: realWarehouseOf(), onSaved }
        });

        expect(screen.getByTestId('real-form-name')).toHaveValue('Склад на Ленина');
        for (const box of screen.getAllByTestId('real-form-place-box')) {
            expect(box).toBeChecked();
            expect(box).toBeEnabled();
        }
        expect(screen.getByTestId('real-form-send')).toHaveTextContent('Сохранить');
        await fireEvent.input(screen.getByTestId('real-form-name'), { target: { value: 'Основной' } });
        await sendForm(screen.getByTestId('real-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledOnce());
        expect(put).toHaveBeenCalledExactlyOnceWith('/api/v1/stock/real-warehouses/3', {
            name: 'Основной',
            places: [
                { accountId: 7, warehouse: '501' },
                { accountId: 8, warehouse: '9' }
            ]
        });
        expect(screen.getByTestId('real-form-answer-saved')).toHaveTextContent('Склад сохранён.');
        expect(screen.getByTestId('real-form-name')).toHaveValue('Основной');
    });

    it.each([
        ['exists', 409, 'уже входит в другой объединённый склад'],
        ['invalid', 422, 'не сохранила склад']
    ])(
        'words the wyo server’s refusal «%s» in the words of this form and keeps what was typed',
        async (code, status, words) => {
            post.mockResolvedValue({ ok: false, status, refusal: { code } });
            const onSaved = vi.fn();
            render(RealWarehouseForm, { props: { ...PROPS, places: [FIRST, SECOND], onSaved } });
            await fireEvent.input(screen.getByTestId('real-form-name'), { target: { value: 'Склад' } });
            for (const box of screen.getAllByTestId('real-form-place-box')) await fireEvent.click(box);

            await sendForm(screen.getByTestId('real-form'));

            await waitFor(() => expect(screen.getByTestId('real-form-answer-error')).toHaveTextContent(words));
            expect(onSaved).not.toHaveBeenCalled();
            expect(screen.getByTestId('real-form-name')).toHaveValue('Склад');
            for (const box of screen.getAllByTestId('real-form-place-box')) expect(box).toBeChecked();
        }
    );

    it('says why there is nothing to tick when the accounts list no seller’s warehouse', () => {
        render(RealWarehouseForm, { props: { ...PROPS, places: [OWN], onSaved: vi.fn() } });

        expect(screen.getByTestId('real-form-no-places')).toHaveTextContent('Складов, которые можно объединить, нет');
        expect(screen.queryByTestId('real-form-places')).toBeNull();
    });
});
