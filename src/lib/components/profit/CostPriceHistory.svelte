<script lang="ts">
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { formatIsoDay } from '$lib/i18n/format-date';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import MoneyAmount from './MoneyAmount.svelte';
    import { rublesText } from './profit-words';
    import type { TCostPriceProduct } from './types';

    /**
     * The cost prices a product has had: each price with the day it starts on and whether it was typed or loaded from a file,
     * newest first, so the owner sees which price counts from which day. A product whose parts had different prices (they joined
     * by a shared barcode) names them and says why it counts as a product without a cost price. A product with none says so.
     */
    interface IProps {
        lang: TLocale;
        product: TCostPriceProduct;
        /** The list is `<dataTest>`; an entry is `<dataTest>-entry` with `-price`, `-day` and `-source`; `-empty`, `-different`. */
        dataTest?: string;
    }

    let { lang, product, dataTest = 'cost-price-history' }: IProps = $props();

    const entries = $derived([...product.history].sort((a, b) => b.from.localeCompare(a.from)));
    const differentText = $derived(
        product.different.map((price) => rublesText(price, lang)).join(` ${t('profit.notCounted.and', lang)} `)
    );
</script>

<Stack {dataTest}>
    <HeadingWithHelp
        text={t('costPrice.history.title', lang)}
        help={t('costPrice.history.help', lang)}
        level="h4"
        look="label"
        testId="{dataTest}-title"
    />
    {#if product.different.length > 0}
        <NoteBox tone="warning" dataTest="{dataTest}-different">
            {t('costPrice.history.different', lang, { prices: differentText })}
        </NoteBox>
    {/if}
    {#if entries.length > 0}
        <ul class="flex flex-col gap-2 text-sm text-ink-800">
            {#each entries as entry (entry.from)}
                <li class="flex flex-wrap items-baseline gap-x-3 gap-y-1" data-test="{dataTest}-entry">
                    <span data-test="{dataTest}-day"
                        >{t('costPrice.history.from', lang, { day: formatIsoDay(entry.from, lang) })}</span
                    >
                    <MoneyAmount amount={entry.price} {lang} testid="{dataTest}-price" />
                    <span class="text-xs text-ink-600" data-test="{dataTest}-source">
                        {t(`costPrice.history.source.${entry.source}`, lang)}
                    </span>
                </li>
            {/each}
        </ul>
    {:else if product.different.length === 0}
        <p class="text-sm text-ink-600" data-test="{dataTest}-empty">{t('costPrice.history.empty', lang)}</p>
    {/if}
</Stack>
