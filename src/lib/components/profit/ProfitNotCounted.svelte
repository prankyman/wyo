<script lang="ts">
    import Button from '$lib/components/ui/Button.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import { rublesText } from './profit-words';
    import type { TNotCountedTotals } from './types';

    /**
     * Profit that wyo does not count, and the records it leaves out of the numbers — each said where the number would stand, in
     * full, with what the owner can do about it (never behind a «?» only): a profit that counted a missing cost price as 0 would be
     * larger than the real one, so it is not shown until every product sold has one cost price.
     *
     * - `card` (the default): why a marketplace's or the business's profit is missing — products sold without a cost price,
     *   products whose cost prices differ — with the link that shows those products (`productsHref`); and, whether the profit is
     *   counted or not, what is left out of the numbers: records the marketplace has not yet given a price or a payout for,
     *   returns whose sale was not read, records in another currency.
     * - `short`: the same reasons in a sentence each and one link, `fixHref`, to where the cost price is typed — the card of «Обзор».
     * - `product`: a product's own row: «Не посчитана» and what to do; `fixHref` makes the words a link that opens the row, and
     *   without it (the row's details, where the cost-price form is right there) they are plain words; `differentPrices` are the
     *   product's different cost prices, named in roubles.
     *
     * Nothing is drawn when the profit is counted and nothing is left out. The block is `<dataTest>`, a reason
     * `<dataTest>-withoutCost` or `-different`, a left-out line `<dataTest>-noRevenue`, `-noPayout`, `-noSale`, and `-otherCurrency`
     * with one line `-otherCurrency-<code>` for each currency; the links are `<dataTest>-products-link` and `<dataTest>-fix`.
     */
    interface IProps {
        lang: TLocale;
        totals: TNotCountedTotals;
        variant?: 'card' | 'short' | 'product';
        /** `card`: where the products without a cost price are listed. */
        productsHref?: string;
        /** `short` and `product`: where the cost price is typed. */
        fixHref?: string;
        /** `product`: the different cost prices the product's parts had, in kopecks. */
        differentPrices?: number[];
        dataTest?: string;
    }

    let {
        lang,
        totals,
        variant = 'card',
        productsHref,
        fixHref,
        differentPrices = [],
        dataTest = 'not-counted'
    }: IProps = $props();

    const missing = $derived(totals.profit === undefined);
    const withoutCost = $derived(missing && totals.withoutCost > 0);
    const different = $derived(missing && totals.different > 0);
    const leftOut = $derived(variant === 'card');
    const leftOutKinds = $derived(
        (['noRevenue', 'noPayout', 'noSale'] as const).filter((kind) => leftOut && (totals[kind] ?? 0) > 0)
    );
    const currencies = $derived(leftOut ? (totals.otherCurrency ?? []) : []);
    const anything = $derived(withoutCost || different || leftOutKinds.length > 0 || currencies.length > 0);

    /** «300 ₽», «300 ₽ и 320 ₽», «300 ₽, 310 ₽ и 320 ₽». */
    const pricesText = $derived.by(() => {
        const prices = differentPrices.map((price) => rublesText(price, lang));
        return prices.length < 2
            ? prices.join('')
            : `${prices.slice(0, -1).join(', ')} ${t('profit.notCounted.and', lang)} ${prices[prices.length - 1]}`;
    });
</script>

{#snippet fixLink(label: string)}
    <Button href={fixHref} variant="link" dataTest="{dataTest}-fix">{label}</Button>
{/snippet}

{#if anything}
    <Stack {dataTest}>
        {#if variant === 'product'}
            <p class="text-sm text-ink-800" data-test="{dataTest}-none">{t('profit.notCounted.none', lang)}</p>
            {#if withoutCost}
                {#if fixHref}
                    <p class="text-xs">{@render fixLink(t('profit.notCounted.productWithoutCost', lang))}</p>
                {:else}
                    <p class="text-xs text-ink-700" data-test="{dataTest}-withoutCost">
                        {t('profit.notCounted.productWithoutCost', lang)}
                    </p>
                {/if}
            {/if}
            {#if different}
                <p class="text-xs text-ink-700" data-test="{dataTest}-different">
                    {t(
                        differentPrices.length === 2
                            ? 'profit.notCounted.productDifferent.two'
                            : 'profit.notCounted.productDifferent.several',
                        lang,
                        { prices: pricesText }
                    )}
                </p>
            {/if}
        {:else}
            {#if withoutCost}
                <NoteBox tone="warning" dataTest="{dataTest}-withoutCost">
                    {tPlural(
                        variant === 'short' ? 'profit.notCounted.short' : 'profit.notCounted.withoutCost',
                        totals.withoutCost,
                        lang
                    )}
                </NoteBox>
            {/if}
            {#if different}
                <NoteBox tone="warning" dataTest="{dataTest}-different">
                    {tPlural(
                        variant === 'short' ? 'profit.notCounted.shortDifferent' : 'profit.notCounted.different',
                        totals.different,
                        lang
                    )}
                </NoteBox>
            {/if}
            {#if variant === 'card' && (withoutCost || different) && productsHref}
                <div>
                    <Button href={productsHref} variant="secondary" dataTest="{dataTest}-products-link">
                        {t('profit.notCounted.showProducts', lang)}
                    </Button>
                </div>
            {/if}
            {#if variant === 'short' && (withoutCost || different) && fixHref}
                <div>
                    <Button href={fixHref} variant="secondary" dataTest="{dataTest}-fix">
                        {t('profit.notCounted.fix', lang)}
                    </Button>
                </div>
            {/if}
        {/if}
        {#each leftOutKinds as kind (kind)}
            <NoteBox tone="neutral" dataTest="{dataTest}-{kind}">
                {tPlural(`profit.leftOut.${kind}`, totals[kind] ?? 0, lang)}
            </NoteBox>
        {/each}
        {#if currencies.length > 0}
            <NoteBox tone="neutral" dataTest="{dataTest}-otherCurrency">
                {#each currencies as { currency, count } (currency)}
                    <p data-test="{dataTest}-otherCurrency-{currency}">
                        {tPlural('profit.leftOut.otherCurrency', count, lang, { currency })}
                    </p>
                {/each}
            </NoteBox>
        {/if}
    </Stack>
{/if}
