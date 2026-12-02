import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { costProductOf } from '$test/support/profit';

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
import CostPriceFile from './CostPriceFile.svelte';

const get = vi.mocked(api.get);
const post = vi.mocked(api.post);
const build = vi.mocked(buildSpreadsheet);
const save = vi.mocked(saveFile);
const readFile = vi.mocked(readSpreadsheetFile);
const PROPS = { lang: 'ru' as const, today: '2026-11-18' };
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

/** «Себестоимость из файла»: the table is downloaded, filled in the owner's spreadsheet program, loaded, and every line the wyo server refused is told. */
describe('CostPriceFile', () => {
    it('arrives closed, with its «?» saying what the section does', () => {
        render(CostPriceFile, { props: { ...PROPS, onImported: vi.fn() } });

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
            render(CostPriceFile, { props: { ...PROPS, onImported: vi.fn() } });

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
        render(CostPriceFile, { props: { ...PROPS, onImported: vi.fn() } });

        await fireEvent.click(screen.getByTestId('cost-file-download-xlsx'));

        await waitFor(() => expect(screen.getByTestId('cost-file-download-error')).toBeInTheDocument());
        expect(build).not.toHaveBeenCalled();
        expect(save).not.toHaveBeenCalled();
    });

    it('keeps «Загрузить» off until a file is chosen', async () => {
        render(CostPriceFile, { props: { ...PROPS, onImported: vi.fn() } });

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
        render(CostPriceFile, { props: { ...PROPS, onImported } });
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
        render(CostPriceFile, { props: { ...PROPS, onImported } });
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
        render(CostPriceFile, { props: { ...PROPS, onImported: vi.fn() } });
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
        render(CostPriceFile, { props: { ...PROPS, onImported } });
        await choose(FILE);

        await fireEvent.click(screen.getByTestId('cost-file-load'));

        await waitFor(() => expect(screen.getByTestId('cost-file-load-error')).toHaveTextContent('не поняла запрос'));
        expect(screen.getByTestId('cost-file-load')).toBeEnabled();
        expect(onImported).not.toHaveBeenCalled();
    });

    it('explains the steps: what the table holds, which columns to fill and what a day left empty means', () => {
        render(CostPriceFile, { props: { ...PROPS, onImported: vi.fn() } });

        expect(screen.getByTestId('cost-file-steps')).toHaveTextContent(
            'Заполните два столбца: «Себестоимость, ₽» и «Действует с»'
        );
        expect(screen.getByTestId('cost-file-steps')).toHaveTextContent('Пустая «Действует с» значит сегодня');
    });
});
