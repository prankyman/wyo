<script lang="ts">
    import FactList from '$lib/components/ui/FactList.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import type { TTone } from '$lib/components/ui/status-tones';
    import { formatCount } from '$lib/i18n/format-number';
    import { formatIsoDay } from '$lib/i18n/format-date';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import type { TPurchaseDelivery } from './types';

    /**
     * The deliveries of one product to the marketplaces' own warehouses, as the marketplaces give them (Plan 14): each with its
     * marketplace and account, its number as the marketplace's cabinet shows it, its state in the marketplace's own words, the
     * warehouse it goes to, its planned day, its units, and what it counts in «В пути» — on its way (counted), planned (not sent
     * yet, shown and never counted) or long on its way (30 days past its day: not counted, to be checked in the cabinet). The units
     * a marketplace gives as numbers of its stock carry no delivery, no state and no day, and say so. It names no marketplace of
     * its own: the names come from the marketplaces' texts.
     */
    interface IProps {
        lang: TLocale;
        deliveries: TPurchaseDelivery[];
        /** The list is `<dataTest>`, a delivery `<dataTest>-item-<n>`, its badge `<dataTest>-item-<n>-counts`, its facts `<dataTest>-item-<n>-facts-<key>`; without any `<dataTest>-none`. */
        dataTest?: string;
    }

    let { lang, deliveries, dataTest = 'delivery-list' }: IProps = $props();

    const TONE: Readonly<Record<TPurchaseDelivery['counts'], TTone>> = {
        on_the_way: 'wait',
        planned: 'off',
        long: 'warn'
    };

    function unitsOf(d: TPurchaseDelivery): string {
        const units = formatCount(d.units, lang);
        const planned = formatCount(d.planned, lang);
        if (d.inStock) return t('purchase.delivery.units.inStock', lang, { units, planned });
        if (d.counts === 'planned') return t('purchase.delivery.units.planned', lang, { planned });
        return t('purchase.delivery.units.value', lang, { units, planned });
    }

    function factsOf(d: TPurchaseDelivery) {
        return [
            { key: 'warehouse', label: t('purchase.delivery.warehouse', lang), value: d.warehouse },
            ...(d.day === undefined
                ? []
                : [{ key: 'day', label: t('purchase.delivery.day', lang), value: formatIsoDay(d.day, lang) }]),
            { key: 'units', label: t('purchase.delivery.units', lang), value: unitsOf(d) }
        ];
    }
</script>

{#if deliveries.length === 0}
    <p class="text-sm text-ink-600" data-test="{dataTest}-none">{t('purchase.deliveries.none', lang)}</p>
{:else}
    <ul class="flex flex-col gap-3" data-test={dataTest}>
        {#each deliveries as d, n (n)}
            <li class="rounded-md border border-ink-200 p-3" data-test="{dataTest}-item-{n}">
                <p class="text-sm font-medium text-ink-800">
                    {marketplaceName(d.marketplace, lang)}, {d.accountName}
                </p>
                <p class="flex flex-wrap items-center gap-2 text-sm text-ink-700">
                    {#if d.inStock}
                        {t('purchase.delivery.inStock', lang)}
                    {:else}
                        <span>{t('purchase.delivery.number', lang, { number: d.number })}</span>
                        <span class="text-ink-600">{d.state}</span>
                    {/if}
                </p>
                <div class="my-2">
                    <StatusBadgeWithHelp
                        label={t(`purchase.delivery.counts.${d.counts}`, lang)}
                        tone={TONE[d.counts]}
                        help={t(`purchase.delivery.counts.${d.counts}.help`, lang)}
                        testId="{dataTest}-item-{n}-counts"
                    />
                </div>
                <FactList items={factsOf(d)} dataTest="{dataTest}-item-{n}-facts" />
            </li>
        {/each}
    </ul>
{/if}
