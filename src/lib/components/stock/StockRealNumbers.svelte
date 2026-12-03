<script lang="ts">
    import HelpTooltip from '$lib/components/ui/HelpTooltip.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TStockRealNumbers } from './types';

    /**
     * A product's units in one real warehouse (the seller's warehouses of several marketplaces that the owner joined into one),
     * in the row of the view «По товарам»: the warehouse's name and the largest «Доступно» its places give, which is the number
     * wyo counts once in «Доступно всего», with its «?». When its places name different numbers, a note says that wyo takes the
     * largest and what the difference usually means. A real warehouse none of whose places names the number says so and shows no
     * number: wyo never makes one up.
     */
    interface IProps {
        lang: TLocale;
        real: TStockRealNumbers;
        /** The block is `<dataTest>`, its line `<dataTest>-line`, its «?» `<dataTest>-help`, the note about different numbers `<dataTest>-different`. */
        dataTest?: string;
    }

    let { lang, real, dataTest = 'stock-real-numbers' }: IProps = $props();
</script>

<div data-test={dataTest} data-real-id={real.id}>
    <Stack>
        <span class="flex min-w-0 items-center gap-1 text-sm text-ink-800">
            <span class="min-w-0 break-words" data-test="{dataTest}-line">
                {real.available === undefined
                    ? t('stock.real.product.none', lang, { name: real.name })
                    : t('stock.real.product.line', lang, { name: real.name, count: formatCount(real.available, lang) })}
            </span>
            <HelpTooltip
                tooltip={t('stock.real.product.help', lang, { name: real.name })}
                ariaLabel={t('stock.real.product.help', lang, { name: real.name })}
                testId="{dataTest}-help"
            />
        </span>
        {#if real.different && real.available !== undefined}
            <NoteBox tone="info" size="xs" dataTest="{dataTest}-different">
                {t('stock.real.different', lang, { max: formatCount(real.available, lang) })}
            </NoteBox>
        {/if}
    </Stack>
</div>
