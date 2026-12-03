import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { purchaseListOf, purchaseRowOf } from '$test/support/purchase';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { get: vi.fn(), post: vi.fn() }
}));
vi.mock('$lib/files/spreadsheet', async (original) => ({
    ...(await original<typeof import('$lib/files/spreadsheet')>()),
    buildSpreadsheet: vi.fn(async (format: string, _header: unknown, _rows: unknown, name: string) => ({
        body: '',
        contentType: 'text/plain',
        filename: `${name}.${format}`
    })),
    saveFile: vi.fn()
}));

import { api } from '$lib/api/api';
import { buildSpreadsheet, saveFile } from '$lib/files/spreadsheet';
import PurchaseListFile from './PurchaseListFile.svelte';

const get = vi.mocked(api.get);
const post = vi.mocked(api.post);
const build = vi.mocked(buildSpreadsheet);
const save = vi.mocked(saveFile);

afterEach(() => {
    get.mockReset();
    post.mockReset();
    build.mockClear();
    save.mockClear();
});

const FILTER = { state: '', supplier: '', q: '' };

function draw(filter = FILTER, onMarked = vi.fn()): void {
    render(PurchaseListFile, { props: { lang: 'ru', today: '2026-12-03', filter, onMarked } });
}

/** «Список закупки»: the products to buy as a file written in the browser, and «Отметить всё как заказанное». */
describe('PurchaseListFile', () => {
    it('asks for every row of the list, not one page, and writes the products to buy as Excel, named by the day', async () => {
        get.mockResolvedValue({
            ok: true,
            data: purchaseListOf({ products: [purchaseRowOf(), purchaseRowOf({ id: 'x', buy: 0 })] })
        });
        draw();

        await fireEvent.click(screen.getByTestId('purchase-list-download-xlsx'));

        await waitFor(() => expect(save).toHaveBeenCalledTimes(1));
        expect(get).toHaveBeenCalledExactlyOnceWith('/api/v1/purchase');
        const [format, header, rows, name] = build.mock.calls[0]!;
        expect(format).toBe('xlsx');
        expect(header).toHaveLength(10);
        expect(rows).toHaveLength(1);
        expect(name).toBe('wyo-purchase-list-2026-12-03');
    });

    it('writes a CSV with the separator of the language, and the codes exactly as they are', async () => {
        get.mockResolvedValue({ ok: true, data: purchaseListOf() });
        draw();

        await fireEvent.click(screen.getByTestId('purchase-list-download-csv'));

        await waitFor(() => expect(build).toHaveBeenCalledTimes(1));
        expect(build.mock.calls[0]![0]).toBe('csv');
        expect(build.mock.calls[0]![4]).toEqual({ delimiter: ';', exactColumns: [1, 3] });
    });

    it('asks only for the products of the chosen supplier, state and search', async () => {
        get.mockResolvedValue({ ok: true, data: purchaseListOf() });
        draw({ state: 'due', supplier: 'Фабрика Север', q: 'DRESS' });

        await fireEvent.click(screen.getByTestId('purchase-list-download-csv'));

        await waitFor(() => expect(get).toHaveBeenCalledTimes(1));
        expect(get).toHaveBeenCalledWith(
            '/api/v1/purchase?state=due&supplier=%D0%A4%D0%B0%D0%B1%D1%80%D0%B8%D0%BA%D0%B0+%D0%A1%D0%B5%D0%B2%D0%B5%D1%80&q=DRESS'
        );
    });

    it('writes no file and says so when nothing is to be bought', async () => {
        get.mockResolvedValue({ ok: true, data: purchaseListOf({ products: [purchaseRowOf({ buy: 0 })] }) });
        draw();

        await fireEvent.click(screen.getByTestId('purchase-list-download-xlsx'));

        await waitFor(() =>
            expect(screen.getByTestId('purchase-list-answer-error')).toHaveTextContent(
                'В списке нет товаров, у которых «Купить» больше нуля'
            )
        );
        expect(save).not.toHaveBeenCalled();
    });

    it('words the wyo server’s refusal and writes no file', async () => {
        get.mockResolvedValue({ ok: false, status: 500, refusal: { code: 'internal' } });
        draw();

        await fireEvent.click(screen.getByTestId('purchase-list-download-xlsx'));

        await waitFor(() => expect(screen.getByTestId('purchase-list-answer-error')).toBeInTheDocument());
        expect(save).not.toHaveBeenCalled();
    });

    it('asks before «Отметить всё как заказанное», then records an entry for each product to buy and tells the page', async () => {
        get.mockResolvedValue({
            ok: true,
            data: purchaseListOf({
                products: [purchaseRowOf({ buy: 144, leadDays: 21 }), purchaseRowOf({ id: 'x', buy: 0 })]
            })
        });
        post.mockResolvedValue({ ok: true, data: { added: 1 } });
        const onMarked = vi.fn();
        draw(FILTER, onMarked);

        await fireEvent.click(screen.getByTestId('purchase-list-mark-all'));
        expect(post).not.toHaveBeenCalled();
        expect(screen.getByTestId('purchase-list-mark-all-window')).toHaveTextContent(
            'wyo запишет каждому товару списка'
        );
        await fireEvent.click(screen.getByTestId('purchase-list-mark-all-window-confirm'));

        await waitFor(() => expect(onMarked).toHaveBeenCalledTimes(1));
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/purchase/orders', {
            entries: [{ productId: 'b:2040000000017', units: 144, expectedOn: '2026-12-24' }]
        });
        expect(screen.getByTestId('purchase-list-answer-saved')).toHaveTextContent('Записан 1 заказ.');
    });

    it('does not record anything when the question is answered «Отмена»', async () => {
        draw();

        await fireEvent.click(screen.getByTestId('purchase-list-mark-all'));
        await fireEvent.click(screen.getByTestId('purchase-list-mark-all-window-cancel'));

        expect(post).not.toHaveBeenCalled();
        expect(get).not.toHaveBeenCalled();
    });

    it('records nothing and says so when there is nothing to buy', async () => {
        get.mockResolvedValue({ ok: true, data: purchaseListOf({ products: [] }) });
        const onMarked = vi.fn();
        draw(FILTER, onMarked);

        await fireEvent.click(screen.getByTestId('purchase-list-mark-all'));
        await fireEvent.click(screen.getByTestId('purchase-list-mark-all-window-confirm'));

        await waitFor(() => expect(screen.getByTestId('purchase-list-answer-error')).toBeInTheDocument());
        expect(post).not.toHaveBeenCalled();
        expect(onMarked).not.toHaveBeenCalled();
    });

    it('explains the block and its button behind their «?»', async () => {
        draw();

        await fireEvent.click(screen.getByTestId('purchase-list-help-button'));
        expect(screen.getByTestId('purchase-list-help-tooltip')).toHaveTextContent('в файле будут две строки');
        await fireEvent.click(screen.getByTestId('purchase-list-mark-all-help-button'));
        expect(screen.getByTestId('purchase-list-mark-all-help-tooltip')).toHaveTextContent(
            'wyo ничего не отправляет поставщику'
        );
    });
});
