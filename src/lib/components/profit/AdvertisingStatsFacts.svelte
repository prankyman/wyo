<script lang="ts">
    import Stack from '$lib/components/ui/Stack.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { advertisingStatsFacts } from './advertising-stats';
    import ProfitFacts from './ProfitFacts.svelte';
    import type { TAdvertisingStats } from './types';

    /**
     * The advertising statistics of one campaign or of one product (Plan 13): shows, clicks, CTR, additions to the cart, orders from
     * advertising and their sum, ДРР and, for a product, the share of advertising in its revenue, each with its «?» and a worked
     * example. A number the marketplace does not give says so (never 0); a ratio wyo counts is marked «посчитано wyo», and one whose
     * divisor is absent or 0 says why it is not counted. The numbers of a whole card (all the sizes of a card, which the
     * marketplace does not split) carry a note, and then ДРР and the share are not counted. The figures are counted by
     * `advertisingStatsFacts`, the same ones the cells of `AdvertisingCampaignList` show.
     */
    interface IProps {
        lang: TLocale;
        stats: TAdvertisingStats;
        /** What ДРР divides by the sum of the orders; absent when none is known. */
        spend: number | null | undefined;
        /** The product's advertising spend and revenue of the period (kopecks); with it the share of advertising in the revenue is listed. */
        share?: { spend: number; revenue: number };
        /** The facts are `<dataTest>` (a figure `-<key>`: shows, clicks, ctr, toCart, orders, orderSum, drr, share), the note `-whole-card`. */
        dataTest?: string;
    }

    let { lang, stats, spend, share, dataTest = 'advertising-stats' }: IProps = $props();

    const items = $derived(advertisingStatsFacts({ stats, spend, share, lang }));
</script>

<Stack>
    <ProfitFacts {lang} {items} {dataTest} />
    {#if stats.wholeCard}
        <p class="text-xs text-ink-600" data-test="{dataTest}-whole-card">{t('profit.stats.wholeCard', lang)}</p>
    {/if}
</Stack>
