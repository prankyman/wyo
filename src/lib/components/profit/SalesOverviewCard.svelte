<script lang="ts">
    import Button from '$lib/components/ui/Button.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { localizePath, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import ProfitFacts from './ProfitFacts.svelte';
    import ProfitNotCounted from './ProfitNotCounted.svelte';
    import type { IProfitFact, TSalesOverview } from './types';

    /**
     * The card «Продажи за 30 дней» of «Обзор»: the units sold, the revenue and the profit of the last 30 days (`GET
     * /api/v1/overview/sales`), marked «Предварительно» while a marketplace may still change an amount, and the way to «Прибыль».
     * Where the profit is not counted the reason stands in its place (`ProfitNotCounted`, `short`) with the link to the products that
     * fix it. With no account that reads sales the card says where to add one; with an account that has read nothing yet it says
     * the sales are not read, and still offers «Прибыль», where «Обновить продажи» starts the reading.
     */
    interface IProps {
        lang: TLocale;
        overview: TSalesOverview;
        /** The card is `<dataTest>`; its numbers `<dataTest>-facts-<sold|revenue|profit>`, «Предварительно» `-preliminary`, the link `-open`. */
        dataTest?: string;
    }

    let { lang, overview, dataTest = 'overview-sales' }: IProps = $props();

    const profitPath = $derived(localizePath('/profit', lang));
    const fixHref = $derived(localizePath('/profit?tab=products&filter=withoutCost', lang));

    const facts = $derived<IProfitFact[]>([
        {
            key: 'sold',
            label: t('overview.sales.sold', lang),
            help: t('overview.sales.sold.help', lang),
            count: overview.sold
        },
        {
            key: 'revenue',
            label: t('overview.sales.revenue', lang),
            help: t('overview.sales.revenue.help', lang),
            amount: overview.revenue
        },
        ...(overview.profit === undefined
            ? []
            : [
                  {
                      key: 'profit',
                      label: t('overview.sales.profit', lang),
                      help: t('overview.sales.profit.help', lang),
                      amount: overview.profit
                  }
              ])
    ]);
</script>

<section class="rounded border border-ink-200 bg-white p-4" data-test={dataTest}>
    <Stack>
        <HeadingWithHelp
            text={t('overview.sales.title', lang)}
            help={t('overview.sales.help', lang)}
            level="h3"
            look="section"
            testId="{dataTest}-help"
        />
        {#if !overview.reads}
            <p class="text-sm text-ink-700" data-test="{dataTest}-none">{t('overview.sales.none', lang)}</p>
            <div>
                <Button href={localizePath('/marketplaces', lang)} variant="secondary" dataTest="{dataTest}-none-link">
                    {t('overview.sales.none.action', lang)}
                </Button>
            </div>
        {:else}
            {#if !overview.read}
                <p class="text-sm text-ink-700" data-test="{dataTest}-waiting">{t('overview.sales.waiting', lang)}</p>
            {:else}
                {#if overview.preliminary}
                    <div>
                        <StatusBadgeWithHelp
                            label={t('profit.preliminary', lang)}
                            tone="wait"
                            help={t('profit.preliminary.help', lang)}
                            testId="{dataTest}-preliminary"
                        />
                    </div>
                {/if}
                <ProfitFacts {lang} items={facts} dataTest="{dataTest}-facts" />
                {#if overview.profit === undefined}
                    <ProfitNotCounted {lang} totals={overview} variant="short" {fixHref} dataTest="{dataTest}-nc" />
                {/if}
            {/if}
            <div>
                <Button href={profitPath} variant="secondary" dataTest="{dataTest}-open"
                    >{t('overview.sales.open', lang)}</Button
                >
            </div>
        {/if}
    </Stack>
</section>
