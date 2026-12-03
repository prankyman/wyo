<script lang="ts">
    import HelpTooltip from '$lib/components/ui/HelpTooltip.svelte';
    import { formatCount } from '$lib/i18n/format-number';
    import { getLocale } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import ChargeBreakdown from './ChargeBreakdown.svelte';
    import MoneyAmount from './MoneyAmount.svelte';
    import type { IProfitFact } from './types';

    /**
     * One figure of a list: its name with its «?» and its value — a count of units, an amount of money (through `MoneyAmount`:
     * formatted for the language, «—» when the marketplace did not give it, marked «предварительно» or «посчитано wyo» when it is),
     * or a sentence, or the charges of a group by kind (`ChargeBreakdown`, which takes the whole width of the list under its name: its kinds do not fit the narrow column of a value). It is the list of a marketplace's card, of a product's
     * details and of a sale's details, so every figure of «Прибыль» is drawn in one way. A figure with nothing to say is left out by the caller, never drawn empty.
     */
    interface IProps {
        items: IProfitFact[];
        dataTest: string;
        lang?: TLocale;
    }

    let { items, dataTest, lang }: IProps = $props();

    const locale = $derived(getLocale(lang));
</script>

<dl
    class="grid grid-cols-1 gap-x-4 gap-y-2 text-sm sm:grid-cols-[minmax(0,14rem)_minmax(min-content,1fr)]"
    data-test={dataTest}
>
    {#each items as item (item.key)}
        <dt class={['flex items-center gap-1 text-xs text-ink-600 sm:text-sm', item.breakdown && 'sm:col-span-2']}>
            {item.label}
            {#if item.help}
                <HelpTooltip tooltip={item.help} ariaLabel={item.help} testId="{dataTest}-{item.key}-help" />
            {/if}
        </dt>
        <dd class={['break-words text-ink-800', item.breakdown && 'sm:col-span-2']} data-test="{dataTest}-{item.key}">
            {#if item.count !== undefined}
                {formatCount(item.count, locale)}
            {:else if item.text !== undefined}
                {item.text}
            {:else if item.breakdown}
                <ChargeBreakdown
                    lang={locale}
                    side={item.breakdown.side}
                    charges={item.breakdown.charges}
                    marketplaces={item.breakdown.marketplaces}
                    chargeNames={item.breakdown.chargeNames}
                    withoutProduct={item.breakdown.withoutProduct}
                    currency={item.currency}
                    dataTest="{dataTest}-{item.key}-breakdown"
                />
            {:else}
                <MoneyAmount
                    amount={item.amount}
                    currency={item.currency}
                    preliminary={item.preliminary}
                    workedOut={item.workedOut}
                    {lang}
                    testid="{dataTest}-{item.key}-amount"
                />
            {/if}
        </dd>
    {/each}
</dl>
