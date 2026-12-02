<script lang="ts">
    import ProductCell from '$lib/components/orders/ProductCell.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { formatCount } from '$lib/i18n/format-number';
    import type { TLocale } from '$lib/i18n/types';
    import { stockColumnHelpKey, stockProductLine } from './stock-numbers';
    import type { TStockPlace, TStockPlaceRow } from './types';

    /**
     * The products of one place with their numbers: one table for every kind of place (`DataList`: a table on a computer, cards on
     * a phone). Its columns are the seller's article (the link that opens the row's details), the product (`ProductCell`: name,
     * size and first barcode) and one column for each kind of number the place gives (`StockPlace.columns`) — a number the place does
     * not give is no column of dashes — each with its «?» in the marketplace's own words (`stockColumnHelpKey`). A number the
     * marketplace did not give for a product is a dash; a zero is a 0, because the marketplace gave it.
     */
    interface IProps {
        lang: TLocale;
        place: TStockPlace;
        rows: TStockPlaceRow[];
        /** The address that opens a row's details. */
        hrefOf: (row: TStockPlaceRow) => string;
        /** The text key said when there is no row. */
        emptyKey?: string;
        /** The list is `<dataTest>`; its rows are `<dataTest>-row`, a cell `<dataTest>-<column>`, the product cell `<dataTest>-product-cell`. */
        dataTest?: string;
    }

    let { lang, place, rows, hrefOf, emptyKey = 'stock.empty.noProducts', dataTest = 'stock-table' }: IProps = $props();

    interface IStockRow extends IDataListRow {
        row: TStockPlaceRow;
    }

    const columns = $derived<IDataListColumn<IStockRow>[]>([
        {
            key: 'article',
            labelKey: 'stock.column.article',
            helpKey: 'stock.column.article.help',
            emphasis: 'primary'
        },
        {
            key: 'product',
            labelKey: 'stock.column.product',
            helpKey: 'stock.column.product.help',
            emphasis: 'secondary',
            custom: true
        },
        ...place.columns.map((column): IDataListColumn<IStockRow> => ({
            key: column,
            labelKey: `stock.column.${column}`,
            helpKey: stockColumnHelpKey(column, place.marketplace),
            align: 'end'
        }))
    ]);

    const listRows = $derived<IStockRow[]>(
        rows.map((row) => ({
            id: row.product.number,
            row,
            href: hrefOf(row),
            cells: {
                article: row.product.article === '' ? null : row.product.article,
                ...Object.fromEntries(
                    place.columns.map((column) => {
                        const count = row.numbers[column];
                        return [column, count === undefined ? null : formatCount(count, lang)];
                    })
                )
            },
            attributes: { 'data-product-number': row.product.number }
        }))
    );
</script>

<DataList {lang} {columns} rows={listRows} {emptyKey} legend cellTestIds {dataTest}>
    {#snippet cell(row: IStockRow)}
        <ProductCell
            {lang}
            lines={[stockProductLine(row.row.product, { withArticle: false })]}
            testId="{dataTest}-product-cell"
        />
    {/snippet}
</DataList>
