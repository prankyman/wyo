<script lang="ts">
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { hasMessage, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TLearnedWarehouse, TShop } from './types';

    /**
     * The shops of one account, for a marketplace that keeps several shops under one key: each with its name, its number at the
     * marketplace and its scheme (`orders.scheme.<scheme in lower case>`, the marketplace's own word when the interface has no
     * words for it), and its address when the marketplace gives one. A shop whose API the marketplace switched off says so, with a
     * «?» that explains what wyo then does: it does not read that shop's orders. A shop the seller switched off in the marketplace's
     * cabinet says so too, with a «?» that explains what buyers then cannot do.
     *
     * For a marketplace that gives no list of the seller's warehouses and learns them from orders, the list also says, under a shop
     * that no learned warehouse names, that its stock waits for the shop's first order — in the marketplace's own words
     * (`marketplace.<code>.note.shopStockPending`), when it has them.
     */
    interface IProps {
        lang: TLocale;
        shops: TShop[];
        /** The adapter's code: the marketplace's own text of a shop whose stock waits is found by it. */
        marketplace?: string;
        /**
         * The warehouses the account has learned from orders; given only for a marketplace that learns them so (then an empty list
         * means none yet), left out for a marketplace that lists its warehouses itself.
         */
        learnedWarehouses?: TLearnedWarehouse[];
        /** The block is `<testId>`, its heading `<testId>-heading`, its «?» `<testId>-help`, its list `<testId>-list`. */
        testId?: string;
    }

    let { lang, shops, marketplace, learnedWarehouses, testId = 'shops' }: IProps = $props();

    const schemeKey = (shop: TShop) => `orders.scheme.${shop.scheme.toLowerCase()}`;

    const pendingKey = $derived(marketplace === undefined ? null : `marketplace.${marketplace}.note.shopStockPending`);
    /** The stock of a shop waits for its first order when the marketplace learns warehouses from orders and none names the shop. */
    const stockPending = (shop: TShop) =>
        pendingKey !== null &&
        learnedWarehouses !== undefined &&
        hasMessage(pendingKey, lang) &&
        !learnedWarehouses.some((warehouse) => warehouse.shop === shop.number);
</script>

<Stack dataTest={testId}>
    <HeadingWithHelp
        text={t('accounts.shops.title', lang)}
        help={t('accounts.shops.title.help', lang)}
        level="h3"
        look="section"
        testId="{testId}-help"
        headingTestId="{testId}-heading"
    />
    <ul class="flex list-none flex-col gap-2 text-sm" data-test="{testId}-list">
        {#each shops as shop (shop.number)}
            <li class="flex flex-wrap items-center gap-x-2 gap-y-1">
                <span class="font-medium break-words text-ink-900">{shop.name}</span>
                <span class="text-ink-600">{t('accounts.shops.number', lang, { number: shop.number })}</span>
                <StatusBadgeWithHelp
                    label={hasMessage(schemeKey(shop), lang) ? t(schemeKey(shop), lang) : shop.scheme}
                    tone="off"
                    help={hasMessage(`${schemeKey(shop)}.help`, lang) ? t(`${schemeKey(shop)}.help`, lang) : undefined}
                    testId="{testId}-scheme-{shop.number}"
                />
                {#if shop.apiOff}
                    <StatusBadgeWithHelp
                        label={t('accounts.shops.apiOff', lang)}
                        tone="warn"
                        help={t('accounts.shops.apiOff.help', lang)}
                        testId="{testId}-api-off-{shop.number}"
                    />
                {/if}
                {#if shop.inactive}
                    <StatusBadgeWithHelp
                        label={t('accounts.shops.inactive', lang)}
                        tone="warn"
                        help={t('accounts.shops.inactive.help', lang)}
                        testId="{testId}-inactive-{shop.number}"
                    />
                {/if}
                {#if shop.address}
                    <span class="basis-full break-words text-ink-600" data-test="{testId}-address-{shop.number}"
                        >{shop.address}</span
                    >
                {/if}
                {#if pendingKey !== null && stockPending(shop)}
                    <NoteBox tone="neutral" size="xs" class="basis-full" dataTest="{testId}-stock-pending-{shop.number}"
                        >{t(pendingKey, lang)}</NoteBox
                    >
                {/if}
            </li>
        {/each}
    </ul>
</Stack>
