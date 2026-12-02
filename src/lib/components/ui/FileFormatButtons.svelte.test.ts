import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import FileFormatButtons from './FileFormatButtons.svelte';

/** The CSV and Excel downloads of a template or an export: the pages test only where they lead. */
const FORMATS: { format: 'csv' | 'xlsx'; label: string }[] = [
    { format: 'csv', label: 'Шаблон CSV' },
    { format: 'xlsx', label: 'Шаблон Excel' }
];
const hrefOf = (format: string) => `/api/v1/cost-prices/template?format=${format}`;

describe('FileFormatButtons', () => {
    it('offers one download per format, in order, each named by its format', () => {
        render(FileFormatButtons, { props: { formats: FORMATS, hrefOf, dataTest: 'cost-template' } });

        for (const [format, label] of [
            ['csv', 'Шаблон CSV'],
            ['xlsx', 'Шаблон Excel']
        ]) {
            const link = screen.getByTestId(`cost-template-${format}`);
            expect(link).toHaveAttribute('href', `/api/v1/cost-prices/template?format=${format}`);
            expect(link).toHaveAttribute('download');
            expect(link).toHaveTextContent(label);
        }
        expect(screen.getByTestId('cost-template-csv').parentElement).toHaveClass('flex', 'flex-wrap', 'gap-2');
    });

    it('draws plain links in the look of an export menu, opened in place when asked', () => {
        render(FileFormatButtons, {
            props: { formats: FORMATS, hrefOf, dataTest: 'sales-export', linkClass: 'menu-item', download: false }
        });
        const link = screen.getByTestId('sales-export-xlsx');

        expect(link.tagName).toBe('A');
        expect(link).toHaveClass('menu-item');
        expect(link).not.toHaveAttribute('download');
    });

    it('draws buttons that call the page’s handler with the chosen format and follow no link', async () => {
        const onChoose = vi.fn();
        render(FileFormatButtons, { props: { formats: FORMATS, onChoose, dataTest: 'cost-file' } });
        const csv = screen.getByTestId('cost-file-csv');

        expect(csv.tagName).toBe('BUTTON');
        expect(csv).not.toHaveAttribute('href');
        expect(csv).toHaveTextContent('Шаблон CSV');
        await fireEvent.click(csv);
        await fireEvent.click(screen.getByTestId('cost-file-xlsx'));

        expect(onChoose.mock.calls).toEqual([['csv'], ['xlsx']]);
    });

    it('draws the handler’s buttons in the look of an export menu, and lets the handler win over a link', async () => {
        const onChoose = vi.fn();
        render(FileFormatButtons, {
            props: { formats: FORMATS, hrefOf, onChoose, dataTest: 'sales-export', linkClass: 'menu-item' }
        });
        const xlsx = screen.getByTestId('sales-export-xlsx');

        expect(xlsx.tagName).toBe('BUTTON');
        expect(xlsx).toHaveClass('menu-item');
        expect(xlsx).not.toHaveAttribute('href');
        await fireEvent.click(xlsx);
        expect(onChoose).toHaveBeenCalledExactlyOnceWith('xlsx');
    });
});
