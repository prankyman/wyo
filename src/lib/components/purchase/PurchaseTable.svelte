<script lang="ts">
    import ProductCell from '$lib/components/orders/ProductCell.svelte';
    import MoneyAmount from '$lib/components/profit/MoneyAmount.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import PurchaseStateBadge from './PurchaseStateBadge.svelte';
    import {
        lastsText,
        NO_NUMBER,
        onTheWayText,
        orderByText,
        purchaseProductLine,
        speedText,
        unitsText
    } from './purchase-words';
    import type { TPurchaseRow } from './types';

    /**
     * The list of «Закупка»: one row for a product however many marketplaces sell it. A row is the product (`ProductCell`), its state
     * (`PurchaseStateBadge`), the speed of sales a day, what the seller has now, what is on its way to the marketplaces' warehouses,
     * what is ordered from a supplier, how many days it lasts, the day to order by, how many units to buy, what that costs at the
     * cost price and the warehouse that runs out first. Every heading has its «?». A number wyo cannot count is a dash, never a 0;
     * the reason is in the row's details. On a phone a row is a card with the same facts. The whole row opens the details at `hrefOf`.
     */
    interface IProps {
        lang: TLocale;
        products: TPurchaseRow[];
        /** Today's day, `YYYY-MM-DD`, in the owner's zone: «Заказать до» says «сегодня» for it. */
        today: string;
        /** The address that opens a product's details. */
        hrefOf: (row: TPurchaseRow) => string;
        /** The text key said when there is no row. */
        emptyKey?: string;
        /** The list is `<dataTest>`; its rows `<dataTest>-row`, a cell `<dataTest>-<column>`. */
        dataTest?: string;
    }

    let {
        lang,
        products,
        today,
        hrefOf,
        emptyKey = 'purchase.table.empty',
        dataTest = 'purchase-products'
    }: IProps = $props();

    interface IPurchaseRow extends IDataListRow {
        row: TPurchaseRow;
    }

    /** A column with its heading and its «?»: both are texts `purchase.column.<key>` and `purchase.column.<key>.help`. */
    const column = (key: string, rest: Partial<IDataListColumn<IPurchaseRow>> = {}): IDataListColumn<IPurchaseRow> => ({
        key,
        labelKey: `purchase.column.${key}`,
        helpKey: `purchase.column.${key}.help`,
        ...rest
    });

    const COLUMNS: IDataListColumn<IPurchaseRow>[] = [
        column('product', { emphasis: 'primary', custom: true }),
        column('state', { emphasis: 'secondary', custom: true }),
        column('speed', { align: 'end' }),
        column('have', { align: 'end' }),
        column('onTheWay', { align: 'end' }),
        column('ordered', { align: 'end', custom: true }),
        column('lasts', { align: 'end' }),
        column('orderBy', { align: 'end' }),
        column('buy', { align: 'end' }),
        column('sum', { align: 'end', custom: true }),
        column('earliest', { align: 'end' })
    ];

    /** A product with no speed or one the owner does not buy has nothing to buy: a dash, not a 0 that would say «buy nothing». */
    const hasBuy = (row: TPurchaseRow) => row.state !== 'noSales' && row.state !== 'notBought';

    const rows = $derived<IPurchaseRow[]>(
        products.map((row) => ({
            id: row.id,
            row,
            href: hrefOf(row),
            muted: row.state === 'notBought',
            cells: {
                speed: speedText(row.sales, lang),
                have: unitsText(row.have, lang),
                onTheWay: onTheWayText(row.onTheWay, lang),
                lasts: lastsText(row.lasts, lang),
                orderBy: orderByText(row.orderBy, today, lang),
                buy: hasBuy(row) ? formatCount(row.buy, lang) : NO_NUMBER,
                earliest: row.earliest
                    ? t('purchase.earliest.value', lang, {
                          name: row.earliest.name,
                          lasts: lastsText(row.earliest.lasts, lang)
                      })
                    : NO_NUMBER
            }
        }))
    );
</script>

<DataList {lang} columns={COLUMNS} {rows} {emptyKey} legend cellTestIds {dataTest}>
    {#snippet cell(item: IPurchaseRow, col: IDataListColumn<IPurchaseRow>)}
        {#if col.key === 'product'}
            <ProductCell {lang} lines={[purchaseProductLine(item.row)]} testId="{dataTest}-product-cell" />
        {:else if col.key === 'state'}
            <PurchaseStateBadge {lang} row={item.row} testId="{dataTest}-state-badge" />
        {:else if col.key === 'ordered'}
            <span>{formatCount(item.row.ordered, lang)}</span>
            {#if item.row.late > 0}
                <span class="block text-xs text-stop-800" data-test="{dataTest}-late">
                    {tPlural('purchase.table.late', item.row.late, lang)}
                </span>
            {/if}
        {:else if item.row.sum !== undefined}
            <MoneyAmount amount={item.row.sum} workedOut {lang} testid="{dataTest}-sum-amount" />
        {:else if item.row.buy > 0 && hasBuy(item.row)}
            <span class="text-xs text-ink-600" data-test="{dataTest}-no-price">{t('purchase.noPrice.short', lang)}</span
            >
        {:else}
            {NO_NUMBER}
        {/if}
    {/snippet}
</DataList>
