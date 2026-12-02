<script lang="ts">
    import FactList from '$lib/components/ui/FactList.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import OrderPayoutValue from './OrderPayoutValue.svelte';
    import type { TOrderPayout } from './types';

    /**
     * «Вам перечислят»: what the marketplace says it will pay the seller for an order's sales minus its returns
     * (`Order.payout`): the line, its «?» and its value, which `OrderPayoutValue` words (the amount, or why there is none yet).
     * The «?» says what the number is and, for a preliminary one, why it
     * may change (`money.preliminary.help`).
     */
    interface IProps {
        lang: TLocale;
        /** The order's payout; absent while no sale of the order is read. */
        payout?: TOrderPayout;
        /** The line is `<testId>`; its value is `<testId>-amount`, its «?» `<testId>-amount-help-button`. */
        testId?: string;
    }

    let { lang, payout, testId = 'order-payout' }: IProps = $props();

    const help = $derived(
        [t('orders.payout.help', lang), ...(payout?.preliminary ? [t('money.preliminary.help', lang)] : [])].join(
            '\n\n'
        )
    );
</script>

{#snippet amount()}
    <OrderPayoutValue {lang} {payout} {testId} />
{/snippet}

<FactList
    dataTest={testId}
    items={[{ key: 'amount', label: t('orders.payout.label', lang), value: '', help, content: amount }]}
/>
