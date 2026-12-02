<script lang="ts">
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import ProductCell from '$lib/components/orders/ProductCell.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { formatCount } from '$lib/i18n/format-number';
    import { formatDateTime } from '$lib/i18n/format-date';
    import type { TLocale } from '$lib/i18n/types';
    import MoneyAmount from './MoneyAmount.svelte';
    import SaleKindBadge from './SaleKindBadge.svelte';
    import SaleStageBadge from './SaleStageBadge.svelte';
    import { saleProductLine } from './profit-words';
    import type { TSale } from './types';

    /**
     * The tab «Продажи и возвраты»: each record a marketplace made — a sale, a return, a refusal before receipt — as it came, in the
     * order the wyo server gives (newest first). A row is the moment (the link that opens the record's details), the kind, the
     * product, the marketplace and the account, the units and the revenue and payout for them, and whether the amounts are final or preliminary (`SaleStageBadge`). An amount the marketplace did not
     * give is a dash, never a zero. The details of a record (every charge, the link to its order) are `SaleDetails`.
     */
    interface IProps {
        lang: TLocale;
        sales: TSale[];
        /** The address that opens a record's details. */
        hrefOf: (sale: TSale) => string;
        /** The text key said when there is no row. */
        emptyKey?: string;
        /** The list is `<dataTest>`; its rows `<dataTest>-row`, a cell `<dataTest>-<column>`, the product cell `<dataTest>-product-cell`. */
        dataTest?: string;
    }

    let { lang, sales, hrefOf, emptyKey = 'sales.empty', dataTest = 'sales-table' }: IProps = $props();

    interface ISaleRow extends IDataListRow {
        sale: TSale;
    }

    const COLUMNS: IDataListColumn<ISaleRow>[] = [
        { key: 'at', labelKey: 'sales.column.at', helpKey: 'sales.column.at.help', emphasis: 'primary' },
        { key: 'kind', labelKey: 'sales.column.kind', helpKey: 'sales.column.kind.help', custom: true },
        {
            key: 'product',
            labelKey: 'sales.column.product',
            helpKey: 'sales.column.product.help',
            emphasis: 'secondary',
            custom: true
        },
        { key: 'account', labelKey: 'sales.column.account', helpKey: 'sales.column.account.help' },
        { key: 'units', labelKey: 'sales.column.units', helpKey: 'sales.column.units.help', align: 'end' },
        { key: 'status', labelKey: 'sales.column.status', helpKey: 'sales.column.status.help' },
        { key: 'stage', labelKey: 'sales.column.stage', helpKey: 'sales.column.stage.help', custom: true },
        {
            key: 'revenue',
            labelKey: 'sales.column.revenue',
            helpKey: 'sales.column.revenue.help',
            align: 'end',
            custom: true
        },
        {
            key: 'payout',
            labelKey: 'sales.column.payout',
            helpKey: 'sales.column.payout.help',
            align: 'end',
            custom: true
        }
    ];

    const rows = $derived<ISaleRow[]>(
        sales.map((sale) => ({
            id: String(sale.id),
            sale,
            href: hrefOf(sale),
            cells: {
                at: formatDateTime(sale.at, lang),
                account: `${marketplaceName(sale.marketplace, lang)} · ${sale.accountName}`,
                units: formatCount(sale.units, lang),
                status: sale.status === '' ? null : sale.status
            }
        }))
    );
</script>

<DataList {lang} columns={COLUMNS} {rows} {emptyKey} legend cellTestIds {dataTest}>
    {#snippet cell(row: ISaleRow, column: IDataListColumn<ISaleRow>)}
        {#if column.key === 'kind'}
            <SaleKindBadge {lang} kind={row.sale.kind} rowKind={row.sale.rowKind} testId="{dataTest}-kind-badge" />
        {:else if column.key === 'stage'}
            <SaleStageBadge {lang} sale={row.sale} testId="{dataTest}-stage-badge" />
        {:else if column.key === 'product'}
            <ProductCell {lang} lines={[saleProductLine(row.sale)]} testId="{dataTest}-product-cell" />
        {:else}
            <MoneyAmount
                amount={column.key === 'revenue' ? row.sale.revenue : row.sale.payout}
                currency={row.sale.currency}
                {lang}
                workedOut={column.key === 'payout' && row.sale.payoutWorkedOut}
                testid="{dataTest}-{column.key}-amount"
            />
        {/if}
    {/snippet}
</DataList>
