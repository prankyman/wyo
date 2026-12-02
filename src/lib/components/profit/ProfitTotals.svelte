<script lang="ts">
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import MarketplaceMark from '$lib/components/marketplaces/MarketplaceMark.svelte';
    import FactList from '$lib/components/ui/FactList.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { hasMessage, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import ProfitFacts from './ProfitFacts.svelte';
    import ProfitNotCounted from './ProfitNotCounted.svelte';
    import { profitCountedKey } from './profit-words';
    import { totalsFacts } from './totals-facts';
    import type { TProfitTotals, TTaxBase } from './types';

    /**
     * One card of the tab «По маркетплейсам»: the numbers of one marketplace for the period — or, without `marketplace`, of the
     * whole business — each with its «?»: units sold and returned (and refused before receipt, when there are any), the revenue, what
     * the marketplace kept in its own words, the payout, the cost price of what was sold, profit, the tax's share and profit after
     * tax. A profit that wyo does not count is not drawn: the reason stands in its place (`ProfitNotCounted`), with the link to the
     * products that fix it. «Предварительно» with its «?» marks a card whose amounts a marketplace may still change, and «Что учтено»
     * says, in each marketplace's own words, what its quick reading holds and what it leaves out — so the owner sees why a
     * preliminary profit is larger than the final one.
     */
    interface IProps {
        lang: TLocale;
        /** The adapter's code; without it the card is the whole business. */
        marketplace?: string;
        /** The colour mark of the marketplace (`Marketplace.mark`). */
        mark?: string;
        totals: TProfitTotals;
        /** The rate of the tax in hundredths of a percent; 0 is no tax. */
        taxRate: number;
        taxBase: TTaxBase;
        /** The marketplaces whose «Что учтено» is listed (and whose own texts word the charges): the card's own, or all of them for the business. */
        countedBy: string[];
        /** Where the products sold without a cost price are listed. */
        productsHref?: string;
        /** The card is `<dataTest>`, its name `-name`, its numbers `-facts-<number>`, «Предварительно» `-preliminary`, «Что учтено» `-counted`. */
        dataTest?: string;
    }

    let {
        lang,
        marketplace,
        mark,
        totals,
        taxRate,
        countedBy,
        productsHref,
        dataTest = 'profit-totals'
    }: IProps = $props();

    /** The marketplaces whose texts word a charge: the card's own, or every one the business holds. */
    const wordedBy = $derived(marketplace === undefined ? countedBy : [marketplace]);
    const countedItems = $derived(
        countedBy
            .filter((code) => hasMessage(profitCountedKey(code), lang))
            .map((code) => ({
                key: code,
                label: marketplaceName(code, lang),
                value: t(profitCountedKey(code), lang)
            }))
    );

    const facts = $derived(totalsFacts(totals, lang, { marketplaces: wordedBy, taxRate }));
</script>

<section class="rounded border border-ink-200 bg-white p-4" data-test={dataTest}>
    <Stack>
        {#if marketplace !== undefined}
            <h3 class="text-lg font-medium break-words text-ink-900" data-test="{dataTest}-name">
                <MarketplaceMark {lang} code={marketplace} {mark} dataTest="{dataTest}-mark" />
            </h3>
        {:else}
            <HeadingWithHelp
                text={t('profit.totals.business', lang)}
                help={t('profit.totals.business.help', lang)}
                level="h3"
                look="section"
                testId="{dataTest}-business-help"
                headingTestId="{dataTest}-name"
            />
        {/if}
        {#if totals.preliminary}
            <div>
                <StatusBadgeWithHelp
                    label={t('profit.preliminary', lang)}
                    tone="wait"
                    help={t('profit.preliminary.help', lang)}
                    size="md"
                    testId="{dataTest}-preliminary"
                />
            </div>
        {/if}
        <ProfitFacts {lang} items={facts} dataTest="{dataTest}-facts" />
        <ProfitNotCounted {lang} {totals} {productsHref} dataTest="{dataTest}-not-counted" />
        {#if countedItems.length > 0}
            <Stack>
                <HeadingWithHelp
                    text={t('profit.counted', lang)}
                    help={t('profit.counted.help', lang)}
                    level="h4"
                    look="label"
                    testId="{dataTest}-counted-title"
                />
                <FactList items={countedItems} dataTest="{dataTest}-counted" />
            </Stack>
        {/if}
    </Stack>
</section>
