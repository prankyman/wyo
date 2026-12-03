import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { myStockOf, purchaseDetailsOf } from '$test/support/purchase';
import { flushTicks, sendForm } from '$test/support/superform-answer';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { put: vi.fn() }
}));

import { api } from '$lib/api/api';
import MyStockForm from './MyStockForm.svelte';
import type { TMyStock } from './types';

const put = vi.mocked(api.put);
const PRODUCT = 'b:2040000000017';
const TODAY = '2026-11-20';

afterEach(() => put.mockReset());

function draw(mine: TMyStock | null = myStockOf(), onSaved = vi.fn(), today = TODAY): void {
    render(MyStockForm, { props: { lang: 'ru', productId: PRODUCT, mine: mine ?? undefined, today, onSaved } });
}

async function openSection(): Promise<void> {
    const section = screen.getByTestId('purchase-mine') as HTMLDetailsElement;
    section.open = true;
    await fireEvent(section, new Event('toggle'));
    await flushTicks();
}

/** «На моём складе»: the units the owner keeps where no marketplace sees them. */
describe('MyStockForm', () => {
    it('starts with the typed units and says which day they were typed on', async () => {
        draw();
        await openSection();

        expect(screen.getByTestId('purchase-mine-units-box')).toHaveValue('10');
        expect(screen.getByTestId('purchase-mine-entered')).toHaveTextContent('введено 05 нояб. 2026 г.');
        expect(screen.getByTestId('purchase-mine-entered')).not.toHaveTextContent('проверьте');
    });

    it('asks to check a number typed more than 30 days ago', async () => {
        draw(myStockOf({ setOn: '2026-10-20' }), vi.fn(), '2026-11-20');
        await openSection();

        expect(screen.getByTestId('purchase-mine-entered')).toHaveTextContent(
            'введено 20 окт. 2026 г. — проверьте, верно ли оно сейчас'
        );
    });

    it('does not ask to check a number typed exactly 30 days ago', async () => {
        draw(myStockOf({ setOn: '2026-10-21' }), vi.fn(), '2026-11-20');
        await openSection();

        expect(screen.getByTestId('purchase-mine-entered')).toHaveTextContent('введено 21 окт. 2026 г.');
        expect(screen.getByTestId('purchase-mine-entered')).not.toHaveTextContent('проверьте');
    });

    it('starts empty, with «не введено», when the owner typed none', async () => {
        draw(null);
        await openSection();

        expect(screen.getByTestId('purchase-mine-units-box')).toHaveValue('');
        expect(screen.getByTestId('purchase-mine-entered')).toHaveTextContent('не введено');
    });

    it('sends the typed units, keeps the box and tells the page', async () => {
        const kept = purchaseDetailsOf({ mine: myStockOf({ units: 25, setOn: TODAY }) });
        put.mockResolvedValue({ ok: true, data: kept });
        const onSaved = vi.fn();
        draw(myStockOf(), onSaved);
        await openSection();

        await fireEvent.input(screen.getByTestId('purchase-mine-units-box'), { target: { value: '25' } });
        await sendForm(screen.getByTestId('purchase-mine-form'));

        await waitFor(() => expect(onSaved).toHaveBeenCalledExactlyOnceWith(kept));
        expect(put).toHaveBeenCalledExactlyOnceWith(
            `/api/v1/purchase/products/${encodeURIComponent(PRODUCT)}/my-stock`,
            {
                units: 25
            }
        );
        expect(screen.getByTestId('purchase-mine-units-box')).toHaveValue('25');
    });

    it('removes the number when the box is sent empty', async () => {
        put.mockResolvedValue({ ok: true, data: purchaseDetailsOf({ mine: undefined }) });
        draw();
        await openSection();

        await fireEvent.input(screen.getByTestId('purchase-mine-units-box'), { target: { value: '' } });
        await sendForm(screen.getByTestId('purchase-mine-form'));

        await waitFor(() => expect(put).toHaveBeenCalledTimes(1));
        expect(put.mock.calls[0]?.[1]).toEqual({});
    });

    it('sends nothing for units that are not a whole number, and words the refusal', async () => {
        draw();
        await openSection();

        await fireEvent.input(screen.getByTestId('purchase-mine-units-box'), { target: { value: '2,5' } });
        await sendForm(screen.getByTestId('purchase-mine-form'));

        await waitFor(() =>
            expect(screen.getByTestId('purchase-mine-units-field')).toHaveTextContent('Здесь нужно целое число')
        );
        expect(put).not.toHaveBeenCalled();
    });

    it('follows the number when it changes somewhere else (an entry that arrived and was added to «На моём складе»), and the line under the box with it', async () => {
        const { rerender } = render(MyStockForm, {
            props: { lang: 'ru', productId: PRODUCT, mine: myStockOf(), today: TODAY, onSaved: vi.fn() }
        });
        await openSection();

        await rerender({ mine: myStockOf({ units: 75, setOn: '2026-11-20' }) });
        await flushTicks();

        expect(screen.getByTestId('purchase-mine-units-box')).toHaveValue('75');
        expect(screen.getByTestId('purchase-mine-entered')).toHaveTextContent('введено 20 нояб. 2026 г.');
    });

    it('keeps what the owner typed while the number the wyo server holds has not changed', async () => {
        const { rerender } = render(MyStockForm, {
            props: { lang: 'ru', productId: PRODUCT, mine: myStockOf(), today: TODAY, onSaved: vi.fn() }
        });
        await openSection();
        await fireEvent.input(screen.getByTestId('purchase-mine-units-box'), { target: { value: '99' } });

        await rerender({ mine: myStockOf() });
        await flushTicks();

        expect(screen.getByTestId('purchase-mine-units-box')).toHaveValue('99');
    });

    it('explains the number behind its «?»: where it counts and where it must not be typed, with an example', async () => {
        draw();
        await openSection();

        await fireEvent.click(screen.getByTestId('purchase-mine-help-button'));
        const help = screen.getByTestId('purchase-mine-help-tooltip');
        expect(help).toHaveTextContent(
            'на маркетплейсах 20 единиц, а в подсобке ещё 30: впишите 30, и wyo будет считать 50'
        );
        expect(help).toHaveTextContent('посчитаются дважды');
    });
});
