<script lang="ts">
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { formatDate } from '$lib/i18n/format-date';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TLearnedWarehouse, TShop } from './types';

    /**
     * The warehouses of one account that the marketplace gives no list of and wyo learned from orders: each with its name, its
     * number at the marketplace and the day of the first order that named it. A warehouse that is the place where the orders of
     * one of the account's shops are collected says so, by the shop's name (the number when the shops do not list it), with a «?»
     * that explains what that means for the shop's stock.
     */
    interface IProps {
        lang: TLocale;
        warehouses: TLearnedWarehouse[];
        /** The account's shops, to name the shop a warehouse is the place of. */
        shops?: TShop[];
        /** The block is `<testId>`, its heading `<testId>-heading`, its «?» `<testId>-help`, its list `<testId>-list`. */
        testId?: string;
    }

    let { lang, warehouses, shops = [], testId = 'learned-warehouses' }: IProps = $props();

    const shopName = (number: string) => shops.find((shop) => shop.number === number)?.name ?? number;
</script>

<Stack dataTest={testId}>
    <HeadingWithHelp
        text={t('accounts.learnedWarehouses.title', lang)}
        help={t('accounts.learnedWarehouses.title.help', lang)}
        level="h3"
        look="section"
        testId="{testId}-help"
        headingTestId="{testId}-heading"
    />
    <ul class="flex list-none flex-col gap-2 text-sm" data-test="{testId}-list">
        {#each warehouses as warehouse (warehouse.number)}
            <li class="flex flex-wrap items-center gap-x-2 gap-y-1">
                <span class="font-medium break-words text-ink-900">{warehouse.name}</span>
                <span class="text-ink-600"
                    >{t('accounts.learnedWarehouses.number', lang, { number: warehouse.number })}</span
                >
                <span class="text-ink-600"
                    >{t('accounts.learnedWarehouses.since', lang, {
                        date: formatDate(warehouse.fromOrder, lang)
                    })}</span
                >
                {#if warehouse.shop !== undefined}
                    <StatusBadgeWithHelp
                        label={t('accounts.learnedWarehouses.shop', lang, { shop: shopName(warehouse.shop) })}
                        tone="off"
                        help={t('accounts.learnedWarehouses.shop.help', lang, { shop: shopName(warehouse.shop) })}
                        testId="{testId}-shop-{warehouse.number}"
                    />
                {/if}
            </li>
        {/each}
    </ul>
</Stack>
