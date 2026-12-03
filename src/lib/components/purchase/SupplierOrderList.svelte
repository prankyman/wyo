<script lang="ts">
    import DisclosureForm from '$lib/components/ui/DisclosureForm.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { addDays } from './purchase-words';
    import SupplierOrderForm from './SupplierOrderForm.svelte';
    import SupplierOrderItem from './SupplierOrderItem.svelte';
    import type { TPurchaseDetails, TSupplierOrder } from './types';

    /**
     * «Заказано у поставщика» of one product: its open entries (an entry that has arrived is not shown) and «Заказал», which opens
     * the form of a new entry with the units of «Купить» and the day today plus the product's «Срок поставки» put in beforehand.
     * The block's «?» says why the owner keeps these entries and what forgetting «Пришло» costs. An added entry is told to the
     * page as the product as the wyo server counted it; an entry that arrived or was deleted is told as a change, and the page
     * reads the product again.
     */
    interface IProps {
        lang: TLocale;
        productId: string;
        /** Every entry of the product; only the open ones are drawn. */
        orders: TSupplierOrder[];
        /** Today's day, `YYYY-MM-DD`. */
        today: string;
        /** «Купить» of the product: the units put into «Заказал»; none leaves the box empty. */
        buy: number | undefined;
        /** The product's «Срок поставки», in days: the expected day is today plus these. */
        leadDays: number;
        onSaved: (details: TPurchaseDetails) => void;
        onChanged: () => void;
        /** The block is `<dataTest>`; its entries `<dataTest>-item`, «Заказал» `<dataTest>-add-open`, its open form `<dataTest>-adding`. */
        dataTest?: string;
    }

    let {
        lang,
        productId,
        orders,
        today,
        buy,
        leadDays,
        onSaved,
        onChanged,
        dataTest = 'purchase-orders'
    }: IProps = $props();

    const open = $derived(orders.filter((order) => order.state === 'open'));
    let adding = $state(false);
    let added = $state(false);
</script>

<Stack>
    <HeadingWithHelp
        text={t('purchase.orders.title', lang)}
        help={t('purchase.orders.help', lang)}
        testId="{dataTest}-help"
        headingTestId="{dataTest}-title"
        level="h3"
    />
    {#if open.length === 0}
        <p class="text-sm text-ink-700" data-test="{dataTest}-none">{t('purchase.orders.none', lang)}</p>
    {:else}
        <ul class="flex flex-col gap-2" data-test="{dataTest}-list">
            {#each open as order (order.id)}
                <li>
                    <SupplierOrderItem {lang} {order} {today} {onChanged} dataTest="{dataTest}-item" />
                </li>
            {/each}
        </ul>
    {/if}
    <DisclosureForm
        {lang}
        label={t('purchase.orders.add', lang)}
        bind:open={adding}
        bind:saved={added}
        after="close"
        testId="{dataTest}-adding"
        openerTestId="{dataTest}-add-open"
    >
        <SupplierOrderForm
            {lang}
            {productId}
            units={buy}
            expectedOn={addDays(today, leadDays)}
            {onSaved}
            id="{dataTest}-add"
        />
    </DisclosureForm>
</Stack>
