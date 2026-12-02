<script lang="ts">
    import MoneyAmount from '$lib/components/profit/MoneyAmount.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TOrderPayout } from './types';

    /**
     * The value of «Вам перечислят»: the amount drawn by `MoneyAmount`, marked «предварительно» and «посчитано wyo» as the wyo
     * server says; «Появится, когда заказ будет продан» while the order has no payout; the words that the amount is awaited while a
     * sale of the order is read but the marketplace has not given it (`short` for the list, which has little room). Never a number
     * of its own. The order's details (`OrderPayout`) and the order list (`OrderMoneyCell`) both draw it.
     */
    interface IProps {
        lang: TLocale;
        /** The order's payout; absent while no sale of the order is read. */
        payout?: TOrderPayout;
        /** The short words for the list. */
        short?: boolean;
        /** The amount is `<testId>-money`, its marks `<testId>-money-preliminary` and `<testId>-money-worked-out`. */
        testId?: string;
    }

    let { lang, payout, short = false, testId }: IProps = $props();
</script>

{#if payout === undefined}
    {t('orders.payout.notYet', lang)}
{:else if payout.waiting}
    {t(short ? 'orders.payout.waitingShort' : 'orders.payout.waiting', lang)}
{:else}
    <MoneyAmount
        amount={payout.amount}
        currency={payout.currency || undefined}
        preliminary={payout.preliminary}
        workedOut={payout.workedOut}
        {lang}
        testid={testId ? `${testId}-money` : undefined}
    />
{/if}
