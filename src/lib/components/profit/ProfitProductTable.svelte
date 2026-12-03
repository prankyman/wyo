<script lang="ts">
    import ProductCell from '$lib/components/orders/ProductCell.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { formatCount } from '$lib/i18n/format-number';
    import type { TLocale } from '$lib/i18n/types';
    import MoneyAmount from './MoneyAmount.svelte';
    import ProfitNotCounted from './ProfitNotCounted.svelte';
    import { profitProductLines } from './profit-words';
    import type { TProfitProduct } from './types';

    /**
     * The tab «По товарам»: one row for a product however many marketplaces sell it, as the one matching rule joined the marketplace
     * products (a shared barcode, then the same article when neither has a barcode). A row is the product (`ProductCell`: the first
     * marketplace product with its article, as the table of «Остатки» shows it, and how many more were joined; no column of its own
     * for the article, so the table fits a 1280-pixel screen with a row's reason in it), the units sold and returned in the period,
     * the revenue, the payout, the
     * cost of what was sold, the advertising the marketplaces tied to it (Plan 12), the profit and the profit after tax. Where a profit is not counted the row says so and why
     * (`ProfitNotCounted`, `product`): the product has no cost price (its words open the row's details, where the price is typed) or
     * its parts had different ones. The whole row opens the details at `hrefOf`.
     */
    interface IProps {
        lang: TLocale;
        products: TProfitProduct[];
        /** The address that opens a product's details. */
        hrefOf: (item: TProfitProduct) => string;
        /** The text key said when there is no row. */
        emptyKey?: string;
        /** The list is `<dataTest>`; its rows `<dataTest>-row`, a cell `<dataTest>-<column>`, a reason `<dataTest>-nc-…`. */
        dataTest?: string;
    }

    let { lang, products, hrefOf, emptyKey = 'profit.products.empty', dataTest = 'profit-products' }: IProps = $props();

    interface IProductRow extends IDataListRow {
        item: TProfitProduct;
    }

    const COLUMNS: IDataListColumn<IProductRow>[] = [
        {
            key: 'product',
            labelKey: 'profit.products.column.product',
            helpKey: 'profit.products.column.product.help',
            emphasis: 'primary',
            custom: true
        },
        { key: 'sold', labelKey: 'profit.totals.sold', helpKey: 'profit.totals.sold.help', align: 'end' },
        { key: 'returned', labelKey: 'profit.totals.returned', helpKey: 'profit.totals.returned.help', align: 'end' },
        {
            key: 'revenue',
            labelKey: 'profit.totals.revenue',
            helpKey: 'profit.totals.revenue.help',
            align: 'end',
            custom: true
        },
        {
            key: 'payout',
            labelKey: 'profit.totals.payout',
            helpKey: 'profit.totals.payout.help',
            align: 'end',
            custom: true
        },
        {
            key: 'cost',
            labelKey: 'profit.totals.cost',
            helpKey: 'costPrice.form.price.help',
            align: 'end',
            custom: true
        },
        {
            key: 'advertising',
            labelKey: 'profit.products.column.advertising',
            helpKey: 'profit.products.column.advertising.help',
            align: 'end',
            custom: true
        },
        {
            key: 'profit',
            labelKey: 'profit.totals.profit',
            helpKey: 'profit.totals.profit.help',
            align: 'end',
            custom: true
        },
        {
            key: 'afterTax',
            labelKey: 'profit.totals.afterTax',
            helpKey: 'profit.totals.afterTax.help',
            align: 'end',
            custom: true
        }
    ];

    const rows = $derived<IProductRow[]>(
        products.map((item) => ({
            id: item.product.id,
            item,
            href: hrefOf(item),
            cells: {
                sold: formatCount(item.totals.sold, lang),
                returned: formatCount(item.totals.returned, lang)
            }
        }))
    );

    /** The amount a money column holds in a row. */
    function amountOf(row: IProductRow, key: string): number | undefined {
        const totals = row.item.totals;
        switch (key) {
            case 'revenue':
                return totals.revenue;
            case 'payout':
                return totals.payout;
            case 'cost':
                return totals.cost;
            case 'advertising':
                return totals.advertising.spent;
            case 'profit':
                return totals.profit;
            default:
                return totals.afterTax;
        }
    }
</script>

<DataList {lang} columns={COLUMNS} {rows} {emptyKey} legend cellTestIds {dataTest}>
    {#snippet cell(row: IProductRow, column: IDataListColumn<IProductRow>)}
        {#if column.key === 'product'}
            <ProductCell {lang} lines={profitProductLines(row.item)} testId="{dataTest}-product-cell" />
        {:else if column.key === 'profit' && row.item.totals.profit === undefined}
            <ProfitNotCounted
                {lang}
                totals={row.item.totals}
                variant="product"
                fixHref={row.href}
                differentPrices={row.item.product.different}
                dataTest="{dataTest}-nc"
            />
        {:else}
            <MoneyAmount
                amount={amountOf(row, column.key)}
                {lang}
                workedOut={column.key === 'payout' && row.item.totals.payoutWorkedOut}
                testid="{dataTest}-{column.key}-amount"
            />
        {/if}
    {/snippet}
</DataList>
