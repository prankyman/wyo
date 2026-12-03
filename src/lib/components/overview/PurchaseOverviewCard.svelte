<script lang="ts">
    import ProfitFacts from '$lib/components/profit/ProfitFacts.svelte';
    import type { IProfitFact } from '$lib/components/profit/types';
    import Button from '$lib/components/ui/Button.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { formatDate } from '$lib/i18n/format-date';
    import { localizePath, t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import type { TPurchaseOverview } from './types';

    /**
     * The card «Закупка» of «Обзор» (`GET /api/v1/overview/purchase`): how many products are due to be ordered from the supplier
     * now («Пора заказать»), how many soon («Скоро»), the nearest day to order by («Заказать до»), the sum of everything wyo
     * proposes to buy at the cost prices — said «без 3 товаров без себестоимости» when some of them have none, because wyo never
     * guesses a price — and, when there are any, the products that will run out before a delivery ordered today arrives and the
     * orders to a supplier whose expected day has passed. The link opens «Закупка» with the state chosen: «Пора заказать» when
     * something is due, «Скоро» when only that is. With nothing to order the card says so and teaches what it counts from; with no
     * account it says where to add one, because wyo counts from what the accounts' marketplaces tell it.
     */
    interface IProps {
        lang: TLocale;
        overview: TPurchaseOverview;
        /** How many marketplace accounts the owner added: with none there is nothing to count from. */
        accounts: number;
        /** The card is `<dataTest>`; its numbers `<dataTest>-facts-<due|urgent|soon|nearest|sum|late>`, the note about prices `-without-price`, the link `-open`. */
        dataTest?: string;
    }

    let { lang, overview, accounts, dataTest = 'overview-purchase' }: IProps = $props();

    const nothing = $derived(overview.due === 0 && overview.soon === 0 && overview.late === 0);
    const openHref = $derived(
        localizePath(
            overview.due > 0 ? '/purchase?state=due' : overview.soon > 0 ? '/purchase?state=soon' : '/purchase',
            lang
        )
    );

    const facts = $derived<IProfitFact[]>([
        {
            key: 'due',
            label: t('overview.purchase.due', lang),
            help: t('overview.purchase.due.help', lang),
            count: overview.due
        },
        ...(overview.urgent > 0
            ? [
                  {
                      key: 'urgent',
                      label: t('overview.purchase.urgent', lang),
                      help: t('overview.purchase.urgent.help', lang),
                      count: overview.urgent
                  }
              ]
            : []),
        {
            key: 'soon',
            label: t('overview.purchase.soon', lang),
            help: t('overview.purchase.soon.help', lang),
            count: overview.soon
        },
        ...(overview.nearest === undefined
            ? []
            : [
                  {
                      key: 'nearest',
                      label: t('overview.purchase.nearest', lang),
                      help: t('overview.purchase.nearest.help', lang),
                      text: formatDate(overview.nearest, lang)
                  }
              ]),
        {
            key: 'sum',
            label: t('overview.purchase.sum', lang),
            help: t('overview.purchase.sum.help', lang),
            amount: overview.sum,
            workedOut: true
        },
        ...(overview.late > 0
            ? [
                  {
                      key: 'late',
                      label: t('overview.purchase.late', lang),
                      help: t('overview.purchase.late.help', lang),
                      count: overview.late
                  }
              ]
            : [])
    ]);
</script>

<section class="rounded border border-ink-200 bg-white p-4" data-test={dataTest}>
    <Stack>
        <HeadingWithHelp
            text={t('overview.purchase.title', lang)}
            help={t('overview.purchase.help', lang)}
            level="h3"
            look="section"
            testId="{dataTest}-help"
        />
        {#if accounts === 0}
            <p class="text-sm text-ink-700" data-test="{dataTest}-none">{t('overview.purchase.none', lang)}</p>
            <div>
                <Button href={localizePath('/marketplaces', lang)} variant="secondary" dataTest="{dataTest}-none-link">
                    {t('overview.purchase.none.action', lang)}
                </Button>
            </div>
        {:else}
            {#if nothing}
                <p class="text-sm text-ink-700" data-test="{dataTest}-nothing">
                    {t('overview.purchase.nothing', lang)}
                </p>
            {:else}
                <ProfitFacts {lang} items={facts} dataTest="{dataTest}-facts" />
                {#if overview.withoutPrice > 0}
                    <p class="text-xs text-ink-600" data-test="{dataTest}-without-price">
                        {tPlural('overview.purchase.withoutPrice', overview.withoutPrice, lang)}
                    </p>
                {/if}
            {/if}
            <div>
                <Button href={openHref} variant="secondary" dataTest="{dataTest}-open"
                    >{t('overview.purchase.open', lang)}</Button
                >
            </div>
        {/if}
    </Stack>
</section>
