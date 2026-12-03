import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { COST_PRICE_VALUES_FILE } from '$lib/components/profit/cost-price-file';
import { PURCHASE_VALUES_FILE } from '$lib/components/purchase/purchase-values-file';
import { costProductOf } from '$test/support/profit';
import { purchaseListOf, purchaseRowOf } from '$test/support/purchase';

vi.mock('$lib/api/api', async (original) => ({
    ...(await original<typeof import('$lib/api/api')>()),
    api: { get: vi.fn(), post: vi.fn() }
}));
vi.mock('$lib/files/spreadsheet', async (original) => ({
    ...(await original<typeof import('$lib/files/spreadsheet')>()),
    buildSpreadsheet: vi.fn(),
    saveFile: vi.fn()
}));
vi.mock('$lib/files/spreadsheet-read', async (original) => ({
    ...(await original<typeof import('$lib/files/spreadsheet-read')>()),
    readSpreadsheetFile: vi.fn()
}));

import { api } from '$lib/api/api';
import { buildSpreadsheet, saveFile } from '$lib/files/spreadsheet';
import { readSpreadsheetFile } from '$lib/files/spreadsheet-read';
import ProductValuesFile from './ProductValuesFile.svelte';
import type { TCostPriceRow } from '$lib/components/profit/types';
import type { components } from '$lib/api/wyo-api';

/** The row of the purchase values file; each render names its file's row type, which `render` cannot infer from the props. */
type TPurchaseFileRow = components['schemas']['PurchaseFileRow'];

const get = vi.mocked(api.get);
const post = vi.mocked(api.post);
const build = vi.mocked(buildSpreadsheet);
const save = vi.mocked(saveFile);
const readFile = vi.mocked(readSpreadsheetFile);
const PROPS = { lang: 'ru' as const, today: '2026-11-18', config: COST_PRICE_VALUES_FILE };
/** The columns of a file the owner loads; the reader finds each by its name, so «Маркетплейсы» may be left out. */
const HEADER = ['Артикул', 'Название', 'Штрихкоды', 'Текущая себестоимость, ₽', 'Себестоимость, ₽', 'Действует с'];
/** The columns of the file wyo writes: every one the plan names, «Маркетплейсы» among them. */
const DOWNLOADED_HEADER = [
    'Артикул',
    'Название',
    'Штрихкоды',
    'Маркетплейсы',
    'Текущая себестоимость, ₽',
    'Себестоимость, ₽',
    'Действует с'
];
const FILE = new File(['x'], 'prices.xlsx');

afterEach(() => {
    for (const mock of [get, post, build, save, readFile]) mock.mockReset();
});

async function choose(file: File): Promise<void> {
    await fireEvent.change(screen.getByTestId('cost-file-picker'), { target: { files: [file] } });
}

/** The file of per-product values with the cost prices' columns, «Себестоимость из файла»: the table is downloaded, filled in the owner's spreadsheet program, loaded, and every line the wyo server refused is told. */
describe('ProductValuesFile with the cost prices', () => {
    it('arrives closed, with its «?» saying what the section does', () => {
        render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported: vi.fn() } });

        expect(screen.getByTestId('cost-file')).not.toHaveAttribute('open');
        expect(screen.getByTestId('cost-file-heading')).toHaveTextContent('Себестоимость из файла');
        expect(screen.getByTestId('cost-file-help-button')).toBeInTheDocument();
    });

    it.each([
        ['xlsx', 'wyo-cost-prices-2026-11-18'],
        ['csv', 'wyo-cost-prices-2026-11-18']
    ] as const)(
        'writes the table of every product in %s in the browser and offers it for saving',
        async (format, baseName) => {
            get.mockResolvedValue({ ok: true, data: { products: [costProductOf()] } });
            build.mockResolvedValue({ body: 'x', contentType: 'text/csv', filename: `${baseName}.${format}` });
            render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported: vi.fn() } });

            await fireEvent.click(screen.getByTestId(`cost-file-download-${format}`));

            await waitFor(() => expect(save).toHaveBeenCalledOnce());
            expect(get).toHaveBeenCalledExactlyOnceWith('/api/v1/cost-prices');
            const [calledFormat, header, rows, name, options] = build.mock.calls[0];
            expect(calledFormat).toBe(format);
            expect(header).toEqual(DOWNLOADED_HEADER);
            expect(rows).toHaveLength(1);
            expect(name).toBe(baseName);
            expect(options).toEqual({ delimiter: ';' });
        }
    );

    it('words the wyo server’s refusal when the products cannot be fetched, and writes nothing', async () => {
        get.mockResolvedValue({ ok: false, status: 500, refusal: { code: 'internal' } });
        render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported: vi.fn() } });

        await fireEvent.click(screen.getByTestId('cost-file-download-xlsx'));

        await waitFor(() => expect(screen.getByTestId('cost-file-download-error')).toBeInTheDocument());
        expect(build).not.toHaveBeenCalled();
        expect(save).not.toHaveBeenCalled();
    });

    it('keeps «Загрузить» off until a file is chosen', async () => {
        render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported: vi.fn() } });

        expect(screen.getByTestId('cost-file-load')).toBeDisabled();
        await choose(FILE);
        expect(screen.getByTestId('cost-file-load')).toBeEnabled();
    });

    it('reads the chosen file, sends its filled lines, tells how many were saved and changed, and tells the page', async () => {
        readFile.mockResolvedValue({
            ok: true,
            format: 'xlsx',
            header: HEADER,
            rows: [{ line: 2, cells: ['DRESS-RED-42', '', '2040000000017', '', '300', '2026-11-15'] }]
        });
        post.mockResolvedValue({ ok: true, data: { saved: 1, changed: 1, refused: [] } });
        const onImported = vi.fn();
        render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported } });
        await choose(FILE);

        await fireEvent.click(screen.getByTestId('cost-file-load'));

        await waitFor(() => expect(screen.getByTestId('cost-file-answer')).toBeInTheDocument());
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/cost-prices/import', {
            rows: [{ line: 2, barcodes: ['2040000000017'], article: 'DRESS-RED-42', price: '300', from: '2026-11-15' }]
        });
        expect(screen.getByTestId('cost-file-saved')).toHaveTextContent('Сохранено строк: 1');
        expect(screen.getByTestId('cost-file-saved')).toHaveTextContent('цена изменилась у 1');
        expect(screen.queryByTestId('cost-file-refused')).toBeNull();
        expect(onImported).toHaveBeenCalledOnce();
    });

    it('lists every line the wyo server refused with its line and its reason, and still tells the page what was saved', async () => {
        readFile.mockResolvedValue({
            ok: true,
            format: 'csv',
            header: HEADER,
            rows: [
                { line: 2, cells: ['', '', '999', '', '300', ''] },
                { line: 3, cells: ['HAT', '', '', '', 'много', ''] },
                { line: 4, cells: ['SHOE', '', '', '', '-5', ''] },
                { line: 5, cells: ['BAG', '', '', '', '10', '31.02.2026'] },
                { line: 6, cells: ['MIX', '', '', '', '10', ''] }
            ]
        });
        post.mockResolvedValue({
            ok: true,
            data: {
                saved: 0,
                changed: 0,
                refused: [
                    { line: 2, code: 'costPrice.row.notFound', barcode: '999' },
                    { line: 3, code: 'costPrice.row.notNumber', article: 'HAT' },
                    { line: 4, code: 'costPrice.row.negative', article: 'SHOE' },
                    { line: 5, code: 'costPrice.row.badDay', article: 'BAG' },
                    { line: 6, code: 'costPrice.row.twoProducts', article: 'MIX' }
                ]
            }
        });
        const onImported = vi.fn();
        render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported } });
        await choose(FILE);

        await fireEvent.click(screen.getByTestId('cost-file-load'));

        await waitFor(() => expect(screen.getByTestId('cost-file-refused')).toBeInTheDocument());
        const lines = within(screen.getByTestId('cost-file-refused')).getAllByTestId('cost-file-refused-line');
        expect(lines).toHaveLength(5);
        expect(lines[0]).toHaveTextContent('Строка 2');
        expect(lines[0]).toHaveTextContent('штрихкод 999');
        expect(lines[0]).toHaveTextContent('wyo не нашла такой товар');
        expect(lines[1]).toHaveTextContent('Строка 3');
        expect(lines[1]).toHaveTextContent('артикул HAT');
        expect(lines[1]).toHaveTextContent('не сумма в рублях');
        expect(lines[2]).toHaveTextContent('меньше нуля');
        expect(lines[3]).toHaveTextContent('такого дня нет');
        expect(lines[4]).toHaveTextContent('два разных товара');
        expect(screen.getByTestId('cost-file-saved')).toHaveTextContent('Сохранено строк: 0');
        expect(onImported).toHaveBeenCalledOnce();
    });

    it.each([
        ['a file the reader refuses', { ok: false, messageKey: 'files.read.badFormat' }, 'Не удалось открыть файл'],
        [
            'a file with no price column',
            { ok: true, format: 'csv', header: ['Артикул'], rows: [{ line: 2, cells: ['A'] }] },
            'нет столбца «Себестоимость, ₽»'
        ],
        ['a file with nothing filled', { ok: true, format: 'csv', header: HEADER, rows: [] }, 'не заполнен ни один']
    ] as const)('says why %s is no use, and sends nothing', async (_name, read, words) => {
        readFile.mockResolvedValue(read as Awaited<ReturnType<typeof readSpreadsheetFile>>);
        render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported: vi.fn() } });
        await choose(FILE);

        await fireEvent.click(screen.getByTestId('cost-file-load'));

        await waitFor(() => expect(screen.getByTestId('cost-file-load-error')).toHaveTextContent(words));
        expect(post).not.toHaveBeenCalled();
    });

    it('words the wyo server’s refusal of the whole call and keeps the chosen file for another try', async () => {
        readFile.mockResolvedValue({
            ok: true,
            format: 'csv',
            header: HEADER,
            rows: [{ line: 2, cells: ['A', '', '', '', '1', ''] }]
        });
        post.mockResolvedValue({ ok: false, status: 400, refusal: { code: 'bad_request' } });
        const onImported = vi.fn();
        render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported } });
        await choose(FILE);

        await fireEvent.click(screen.getByTestId('cost-file-load'));

        await waitFor(() => expect(screen.getByTestId('cost-file-load-error')).toHaveTextContent('не поняла запрос'));
        expect(screen.getByTestId('cost-file-load')).toBeEnabled();
        expect(onImported).not.toHaveBeenCalled();
    });

    it('explains the steps: what the table holds, which columns to fill and what a day left empty means', () => {
        render(ProductValuesFile<TCostPriceRow>, { props: { ...PROPS, onImported: vi.fn() } });

        expect(screen.getByTestId('cost-file-steps')).toHaveTextContent(
            'Заполните два столбца: «Себестоимость, ₽» и «Действует с»'
        );
        expect(screen.getByTestId('cost-file-steps')).toHaveTextContent('Пустая «Действует с» значит сегодня');
    });
});

const PURCHASE_PROPS = { lang: 'ru' as const, today: '2026-12-03', config: PURCHASE_VALUES_FILE };
/** The columns of the file wyo writes for the purchase values: the two that find the product and the seven values. */
const PURCHASE_HEADER = [
    'Штрихкод',
    'Артикул',
    'Срок поставки',
    'Запас на',
    'Страховой запас',
    'Кратность',
    'Поставщик',
    'На моём складе',
    'Не закупаю'
];
const PURCHASE_FILE = new File(['x'], 'purchase.xlsx');

async function choosePurchase(file: File): Promise<void> {
    await fireEvent.change(screen.getByTestId('purchase-file-picker'), { target: { files: [file] } });
}

/** The same component with the purchase values' columns, «Значения закупки из файла»: its own table, its own reading and its own saving call. */
describe('ProductValuesFile with the purchase values', () => {
    it('arrives closed, with its own name and its «?», on the test ids of its own', () => {
        render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported: vi.fn() } });

        expect(screen.getByTestId('purchase-file')).not.toHaveAttribute('open');
        expect(screen.getByTestId('purchase-file-heading')).toHaveTextContent('Значения закупки из файла');
        expect(screen.getByTestId('purchase-file-help-button')).toBeInTheDocument();
        expect(screen.queryByTestId('cost-file')).toBeNull();
    });

    it.each(['xlsx', 'csv'] as const)(
        'writes the table of every product in %s from the two lists of the wyo server, the counted ones and «Не закупаю»',
        async (format) => {
            get.mockImplementation(async (path: string) =>
                path === '/api/v1/purchase'
                    ? { ok: true, data: purchaseListOf() }
                    : {
                          ok: true,
                          data: purchaseListOf({
                              products: [
                                  purchaseRowOf({
                                      article: 'HAT',
                                      barcodes: [],
                                      state: 'notBought',
                                      notBoughtBy: 'owner'
                                  })
                              ]
                          })
                      }
            );
            build.mockResolvedValue({
                body: 'x',
                contentType: 'text/csv',
                filename: `wyo-purchase-values-2026-12-03.${format}`
            });
            render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported: vi.fn() } });

            await fireEvent.click(screen.getByTestId(`purchase-file-download-${format}`));

            await waitFor(() => expect(save).toHaveBeenCalledOnce());
            expect(get.mock.calls.map(([path]) => path).sort()).toEqual([
                '/api/v1/purchase',
                '/api/v1/purchase?state=notBought'
            ]);
            const [calledFormat, header, rows, name, options] = build.mock.calls[0];
            expect(calledFormat).toBe(format);
            expect(header).toEqual(PURCHASE_HEADER);
            expect(rows.map((line) => line[1])).toEqual(['DRESS-RED-42', 'HAT']);
            expect(name).toBe('wyo-purchase-values-2026-12-03');
            expect(options).toEqual({ delimiter: ';' });
        }
    );

    it('words the wyo server’s refusal when the products cannot be fetched, and writes nothing', async () => {
        get.mockResolvedValue({ ok: false, status: 500, refusal: { code: 'internal' } });
        render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported: vi.fn() } });

        await fireEvent.click(screen.getByTestId('purchase-file-download-xlsx'));

        await waitFor(() => expect(screen.getByTestId('purchase-file-download-error')).toBeInTheDocument());
        expect(build).not.toHaveBeenCalled();
        expect(save).not.toHaveBeenCalled();
    });

    it('keeps «Загрузить» off until a file is chosen', async () => {
        render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported: vi.fn() } });

        expect(screen.getByTestId('purchase-file-load')).toBeDisabled();
        await choosePurchase(PURCHASE_FILE);
        expect(screen.getByTestId('purchase-file-load')).toBeEnabled();
    });

    it('reads the chosen file, sends its filled lines to the purchase call, tells how many were saved and changed, and tells the page', async () => {
        readFile.mockResolvedValue({
            ok: true,
            format: 'xlsx',
            header: PURCHASE_HEADER,
            rows: [{ line: 2, cells: ['2040000000017', 'DRESS-RED-42', '21', '', '', '12', 'Фабрика Север', '30', ''] }]
        });
        post.mockResolvedValue({ ok: true, data: { saved: 1, changed: 1, refused: [] } });
        const onImported = vi.fn();
        render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported } });
        await choosePurchase(PURCHASE_FILE);

        await fireEvent.click(screen.getByTestId('purchase-file-load'));

        await waitFor(() => expect(screen.getByTestId('purchase-file-answer')).toBeInTheDocument());
        expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/purchase/file', {
            rows: [
                {
                    line: 2,
                    barcodes: ['2040000000017'],
                    article: 'DRESS-RED-42',
                    leadDays: '21',
                    coverDays: '',
                    safetyDays: '',
                    pack: '12',
                    supplier: 'Фабрика Север',
                    myStock: '30',
                    notBought: ''
                }
            ]
        });
        expect(screen.getByTestId('purchase-file-saved')).toHaveTextContent('Сохранено строк: 1');
        expect(screen.getByTestId('purchase-file-saved')).toHaveTextContent('значения изменились у 1');
        expect(screen.queryByTestId('purchase-file-refused')).toBeNull();
        expect(onImported).toHaveBeenCalledOnce();
    });

    it('lists every line the wyo server refused with its line and its reason in the purchase file’s words, and still tells the page what was saved', async () => {
        readFile.mockResolvedValue({
            ok: true,
            format: 'csv',
            header: PURCHASE_HEADER,
            rows: [
                { line: 2, cells: ['999', '', '14', '', '', '', '', '', ''] },
                { line: 3, cells: ['', 'HAT', 'много', '', '', '', '', '', ''] },
                { line: 4, cells: ['', 'SHOE', '1000', '', '', '', '', '', ''] },
                { line: 5, cells: ['', 'BAG', '', '', '', '', '', '', 'возможно'] },
                { line: 6, cells: ['', 'MIX', '14', '', '', '', '', '', ''] }
            ]
        });
        post.mockResolvedValue({
            ok: true,
            data: {
                saved: 0,
                changed: 0,
                refused: [
                    { line: 2, code: 'costPrice.row.notFound', barcode: '999' },
                    { line: 3, code: 'purchase.row.notNumber', article: 'HAT' },
                    { line: 4, code: 'purchase.row.outOfRange', article: 'SHOE' },
                    { line: 5, code: 'purchase.row.notYesNo', article: 'BAG' },
                    { line: 6, code: 'costPrice.row.twoProducts', article: 'MIX' }
                ]
            }
        });
        const onImported = vi.fn();
        render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported } });
        await choosePurchase(PURCHASE_FILE);

        await fireEvent.click(screen.getByTestId('purchase-file-load'));

        await waitFor(() => expect(screen.getByTestId('purchase-file-refused')).toBeInTheDocument());
        const lines = within(screen.getByTestId('purchase-file-refused')).getAllByTestId('purchase-file-refused-line');
        expect(lines).toHaveLength(5);
        expect(lines[0]).toHaveTextContent('Строка 2');
        expect(lines[0]).toHaveTextContent('штрихкод 999');
        expect(lines[0]).toHaveTextContent('wyo не нашла такой товар');
        expect(lines[1]).toHaveTextContent('артикул HAT');
        expect(lines[1]).toHaveTextContent('не целое число');
        expect(lines[2]).toHaveTextContent('вне допустимых границ');
        expect(lines[3]).toHaveTextContent('не «да» и не «нет»');
        expect(lines[4]).toHaveTextContent('два разных товара');
        expect(lines[4]).not.toHaveTextContent('цен');
        expect(screen.getByTestId('purchase-file-saved')).toHaveTextContent('Сохранено строк: 0');
        expect(onImported).toHaveBeenCalledOnce();
    });

    it.each([
        ['a file the reader refuses', { ok: false, messageKey: 'files.read.badFormat' }, 'Не удалось открыть файл'],
        [
            'a file with no «Штрихкод» and no «Артикул» column',
            { ok: true, format: 'csv', header: ['Поставщик'], rows: [{ line: 2, cells: ['Х'] }] },
            'нет ни столбца «Штрихкод», ни столбца «Артикул»'
        ],
        [
            'a file with no column of values',
            { ok: true, format: 'csv', header: ['Штрихкод', 'Артикул'], rows: [{ line: 2, cells: ['1', 'A'] }] },
            'нет ни одного столбца со значениями'
        ],
        [
            'a file with nothing filled',
            { ok: true, format: 'csv', header: PURCHASE_HEADER, rows: [] },
            'не заполнена ни одна ячейка'
        ]
    ] as const)('says why %s is no use, and sends nothing', async (_name, read, words) => {
        readFile.mockResolvedValue(read as Awaited<ReturnType<typeof readSpreadsheetFile>>);
        render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported: vi.fn() } });
        await choosePurchase(PURCHASE_FILE);

        await fireEvent.click(screen.getByTestId('purchase-file-load'));

        await waitFor(() => expect(screen.getByTestId('purchase-file-load-error')).toHaveTextContent(words));
        expect(post).not.toHaveBeenCalled();
    });

    it('words the wyo server’s refusal of the whole call and keeps the chosen file for another try', async () => {
        readFile.mockResolvedValue({
            ok: true,
            format: 'csv',
            header: PURCHASE_HEADER,
            rows: [{ line: 2, cells: ['', 'A', '14', '', '', '', '', '', ''] }]
        });
        post.mockResolvedValue({ ok: false, status: 400, refusal: { code: 'bad_request' } });
        const onImported = vi.fn();
        render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported } });
        await choosePurchase(PURCHASE_FILE);

        await fireEvent.click(screen.getByTestId('purchase-file-load'));

        await waitFor(() =>
            expect(screen.getByTestId('purchase-file-load-error')).toHaveTextContent('не поняла запрос')
        );
        expect(screen.getByTestId('purchase-file-load')).toBeEnabled();
        expect(onImported).not.toHaveBeenCalled();
    });

    it('explains the steps: what the table holds, what an empty cell and a minus mean', () => {
        render(ProductValuesFile<TPurchaseFileRow>, { props: { ...PURCHASE_PROPS, onImported: vi.fn() } });

        expect(screen.getByTestId('purchase-file-steps')).toHaveTextContent(
            'Пустая ячейка оставляет значение как есть, «-» возвращает значение к умолчанию'
        );
        expect(screen.getByTestId('purchase-file-steps').querySelectorAll('li')).toHaveLength(3);
    });
});
