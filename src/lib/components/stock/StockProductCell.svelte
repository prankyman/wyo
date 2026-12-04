<script lang="ts">
    import ProductCell from '$lib/components/orders/ProductCell.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { hasMessage, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { stockProductLine } from './stock-numbers';
    import type { TStockProduct } from './types';

    /**
     * A marketplace product of the stock lists in the place where its name is drawn: the product cell of the orders
     * (`ProductCell`: the first product, how many more the matching rule joined) and, under it, a mark for each card the
     * marketplace itself marked — the code of its state (`StockProduct.state`, for example a blocked card) in the marketplace's
     * own words and with a «?» (`marketplace.<code>.product.state.<STATE>` and `….help`). A state the marketplace has no text for
     * draws no mark, and a card on sale has none. The three places that name a stock product — the place's table, the matched
     * products and the row's details — draw it through this one component.
     */
    interface IProps {
        lang: TLocale;
        /** The marketplace products of the row, at least one. */
        products: TStockProduct[];
        /** Leave the article out of the product line, for a table that has a column for it. */
        withArticle?: boolean;
        /** The product cell is `<testId>`, its first line `<testId>-first`; the mark of a product is `<testId>-state-<number>`. */
        testId?: string;
    }

    let { lang, products, withArticle = true, testId }: IProps = $props();

    const stateKey = (product: TStockProduct) => `marketplace.${product.marketplace}.product.state.${product.state}`;
    const marked = $derived(
        products.filter((product) => product.state !== undefined && hasMessage(stateKey(product), lang))
    );
</script>

<span class="block">
    <ProductCell {lang} lines={products.map((product) => stockProductLine(product, { withArticle }))} {testId} />
    {#if marked.length > 0}
        <span class="mt-1 flex flex-wrap items-center gap-1">
            {#each marked as product (product.number)}
                <StatusBadgeWithHelp
                    label={t(stateKey(product), lang)}
                    tone="warn"
                    help={hasMessage(`${stateKey(product)}.help`, lang)
                        ? t(`${stateKey(product)}.help`, lang)
                        : undefined}
                    testId={testId ? `${testId}-state-${product.number}` : undefined}
                />
            {/each}
        </span>
    {/if}
</span>
