<script lang="ts">
    import MoneyAmount from '$lib/components/profit/MoneyAmount.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import OrderPayoutValue from './OrderPayoutValue.svelte';
    import type { TOrder } from './types';

    /**
     * The money cell of the order list, in the table and on the phone's card: «Цена для покупателя» of the order's first product
     * for one unit, exactly as the product gives it (nothing summed or multiplied: the list shows one product, as `ProductCell`
     * does), and «Вам перечислят» (`OrderPayoutValue`). An amount the marketplace did not give is «—», never worked out. A test
     * order is never sold, so its payout is «—». The order's details show both with their «?» (`OrderPrices`, `OrderPayout`).
     */
    interface IProps {
        lang: TLocale;
        order: TOrder;
        /** The cell is `<testId>`; the price `<testId>-buyer`, the payout `<testId>-payout` and its amount `<testId>-payout-money`. */
        testId?: string;
    }

    let { lang, order, testId = 'order-money' }: IProps = $props();

    const first = $derived(order.lines[0]);
</script>

<span class="flex flex-col gap-1" data-test={testId}>
    <span class="flex flex-wrap items-baseline gap-x-2">
        <span class="text-xs text-ink-600">{t('orders.price.buyer.label', lang)}</span>
        <MoneyAmount
            amount={first?.buyerPrice}
            currency={first?.currency || undefined}
            {lang}
            testid="{testId}-buyer"
        />
    </span>
    <span class="flex flex-wrap items-baseline gap-x-2">
        <span class="text-xs text-ink-600">{t('orders.payout.label', lang)}</span>
        <span data-test="{testId}-payout">
            {#if order.test}
                <MoneyAmount amount={undefined} {lang} />
            {:else}
                <OrderPayoutValue {lang} payout={order.payout} short testId="{testId}-payout" />
            {/if}
        </span>
    </span>
</span>
