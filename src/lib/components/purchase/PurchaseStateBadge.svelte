<script lang="ts">
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { purchaseTone } from './purchase-words';
    import type { TPurchaseRow } from './types';

    /**
     * The state of a product on «Закупка» as a badge with its «?»: «Пора заказать» (red when the stock runs out before an order made
     * today arrives, orange when only the reserve is used), «Скоро», «Хватает», «Нет продаж» and «Не закупаю» (grey). The «?» says
     * what the state means and why wyo came to it; the red one and the one of a product the marketplaces archived have words of
     * their own.
     */
    interface IProps {
        lang: TLocale;
        row: Pick<TPurchaseRow, 'state' | 'urgent' | 'notBoughtBy'>;
        size?: 'sm' | 'md';
        /** The badge is `<testId>`, its «?» `<testId>-help`. */
        testId?: string;
    }

    let { lang, row, size = 'sm', testId }: IProps = $props();

    const helpKey = $derived(
        row.state === 'due' && row.urgent
            ? 'purchase.state.due.urgent.help'
            : row.state === 'notBought' && row.notBoughtBy === 'archived'
              ? 'purchase.state.notBought.archived.help'
              : `purchase.state.${row.state}.help`
    );
</script>

<StatusBadgeWithHelp
    label={t(`purchase.state.${row.state}`, lang)}
    tone={purchaseTone(row.state, row.urgent)}
    help={t(helpKey, lang)}
    {size}
    {testId}
/>
