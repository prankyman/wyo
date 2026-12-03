<script lang="ts">
    import MarketplaceMark from '$lib/components/marketplaces/MarketplaceMark.svelte';
    import type { TMarketplace } from '$lib/components/marketplaces/types';
    import ProductCell from '$lib/components/orders/ProductCell.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { formatCount } from '$lib/i18n/format-number';
    import type { TLocale } from '$lib/i18n/types';
    import StockNumbers from './StockNumbers.svelte';
    import StockRealNumbers from './StockRealNumbers.svelte';
    import { stockPlaceName, stockProductLine } from './stock-numbers';
    import type { TStockMatchedProduct } from './types';

    /**
     * The view «По товарам»: one row for a product however many marketplaces and places hold it, as the one matching rule joined
     * the marketplace products (a shared barcode, then the same article when neither has a barcode). A row is the product
     * (`ProductCell`: the first marketplace product and how many more the rule joined), every place that holds it — its marketplace,
     * account and place with the numbers the marketplace gave there (`StockNumbers`) — and the units «Доступно» in all places together (a
     * dash when no place gives that number). The product column's «?» says how the products of different marketplaces become one.
     * A real warehouse the product is in — seller's warehouses of several marketplaces that the owner joined into one — is shown
     * under the places with the number wyo counts once for it (`StockRealNumbers`); the units «Доступно всего» count it, and a
     * group of warehouses that shares one stock, once.
     */
    interface IProps {
        lang: TLocale;
        products: TStockMatchedProduct[];
        /** The adapters, for the colour mark of each place's marketplace. */
        marketplaces: TMarketplace[];
        /** The text key said when there is no row. */
        emptyKey?: string;
        /** The list is `<dataTest>`; its rows `<dataTest>-row`, a place `<dataTest>-place`, its numbers `<dataTest>-numbers-<kind>`. */
        dataTest?: string;
    }

    let {
        lang,
        products,
        marketplaces,
        emptyKey = 'stock.empty.noProductsAnywhere',
        dataTest = 'stock-products'
    }: IProps = $props();

    interface IProductRow extends IDataListRow {
        matched: TStockMatchedProduct;
    }

    const COLUMNS: IDataListColumn<IProductRow>[] = [
        {
            key: 'product',
            labelKey: 'stock.products.column.product',
            helpKey: 'stock.products.column.product.help',
            emphasis: 'primary',
            custom: true
        },
        {
            key: 'places',
            labelKey: 'stock.products.column.places',
            helpKey: 'stock.products.column.places.help',
            custom: true
        },
        {
            key: 'available',
            labelKey: 'stock.products.column.available',
            helpKey: 'stock.products.column.available.help',
            align: 'end'
        }
    ];

    const rows = $derived<IProductRow[]>(
        products.map((matched) => ({
            id: `${matched.products[0].marketplace}:${matched.products[0].accountId}:${matched.products[0].number}`,
            matched,
            cells: { available: matched.available === undefined ? null : formatCount(matched.available, lang) }
        }))
    );

    const markOf = (code: string) => marketplaces.find((marketplace) => marketplace.code === code)?.mark;
</script>

<DataList {lang} columns={COLUMNS} {rows} {emptyKey} legend cellTestIds {dataTest}>
    {#snippet cell(row: IProductRow, column: IDataListColumn<IProductRow>)}
        {#if column.key === 'product'}
            <ProductCell
                {lang}
                lines={row.matched.products.map((product) => stockProductLine(product))}
                testId="{dataTest}-product-cell"
            />
        {:else}
            <Stack>
                {#each row.matched.places as { place, numbers } (place.id)}
                    <div data-test="{dataTest}-place" data-place-id={place.id}>
                        <Stack>
                            <span class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-sm text-ink-800">
                                <MarketplaceMark {lang} code={place.marketplace} mark={markOf(place.marketplace)} />
                                <span class="min-w-0 break-words">{place.accountName}</span>
                                <span class="min-w-0 font-medium break-words">{stockPlaceName(place, lang)}</span>
                            </span>
                            <StockNumbers
                                {lang}
                                marketplace={place.marketplace}
                                {numbers}
                                dataTest="{dataTest}-numbers"
                            />
                        </Stack>
                    </div>
                {/each}
                {#each row.matched.reals ?? [] as real (real.id)}
                    <StockRealNumbers {lang} {real} dataTest="{dataTest}-real" />
                {/each}
            </Stack>
        {/if}
    {/snippet}
</DataList>
