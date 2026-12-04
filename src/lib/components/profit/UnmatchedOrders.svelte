<script lang="ts">
    import HelpTooltip from '$lib/components/ui/HelpTooltip.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import type { TUnmatchedOrder } from './types';

    /**
     * The orders of a loaded financial report that no sale of wyo holds, each with the words of its reason: `no_account` — no
     * account of wyo read the order, usually because it is from a shop whose token is not added; `no_sale` — an account read the
     * order but wyo has not read its sale yet. Their money counts in the marketplace's profit and in no product's. The first 20 are
     * listed and the rest are counted, because a report of thousands of orders is not drawn line by line. Nothing is drawn when
     * there is no such order. One component for the answer under a file just loaded (`MoneyFileUpload`) and for a report in the list
     * of loaded reports (`MoneyDocumentList`).
     */
    interface IProps {
        lang: TLocale;
        orders: readonly TUnmatchedOrder[];
        /** The box is `<dataTest>`, its title `-title`, its «?» `-help`, a line `-line`, the count of the rest `-more`. */
        dataTest?: string;
    }

    const LISTED = 20;

    let { lang, orders, dataTest = 'unmatched-orders' }: IProps = $props();

    const shown = $derived(orders.slice(0, LISTED));
    const rest = $derived(orders.length - shown.length);
</script>

{#if orders.length > 0}
    <NoteBox tone="neutral" size="xs" {dataTest}>
        <p class="flex items-center gap-1 font-medium" data-test="{dataTest}-title">
            {t('profit.file.unmatched.title', lang)}
            <HelpTooltip
                tooltip={t('profit.file.unmatched.help', lang)}
                ariaLabel={t('profit.file.unmatched.title', lang)}
                testId="{dataTest}-help"
            />
        </p>
        <ul class="mt-1 flex list-disc flex-col gap-1 pl-5">
            {#each shown as unmatched (unmatched.order)}
                <li data-test="{dataTest}-line">
                    {t(`profit.file.unmatched.${unmatched.how}`, lang, { order: unmatched.order })}
                </li>
            {/each}
        </ul>
        {#if rest > 0}
            <p class="mt-1" data-test="{dataTest}-more">
                {tPlural('profit.file.unmatched.more', rest, lang, { count: formatCount(rest, lang) })}
            </p>
        {/if}
    </NoteBox>
{/if}
