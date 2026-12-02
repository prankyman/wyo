<script lang="ts">
    import type { TMarketplace } from '$lib/components/marketplaces/types';
    import CollapsibleSection from '$lib/components/ui/CollapsibleSection.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import StockPlaceCard from './StockPlaceCard.svelte';
    import type { TStockPlace } from './types';

    /**
     * The places of the view «По складам» in two groups, each a folded section with its «?» and its count: «Склады маркетплейсов»
     * (the warehouses the marketplace runs itself and counts the stock of itself) and «Ваши склады у маркетплейсов» (the
     * warehouses where the marketplace sells as many units as it was told). Each place is a `StockPlaceCard` that opens the place's
     * products. A group with no place is not drawn.
     */
    interface IProps {
        lang: TLocale;
        places: TStockPlace[];
        /** The adapters, for the colour mark of each place's marketplace. */
        marketplaces: TMarketplace[];
        /** The address of a place's products. */
        hrefOf: (place: TStockPlace) => string;
        /** The list is `<dataTest>`, its groups `<dataTest>-own` and `<dataTest>-seller`, its cards `<dataTest>-card`. */
        dataTest?: string;
    }

    let { lang, places, marketplaces, hrefOf, dataTest = 'stock-places' }: IProps = $props();

    const markOf = (code: string) => marketplaces.find((marketplace) => marketplace.code === code)?.mark;
    const groups = $derived([
        { key: 'own', places: places.filter((place) => place.own) },
        { key: 'seller', places: places.filter((place) => !place.own) }
    ]);
    const TITLE = { own: 'stock.group.own', seller: 'stock.group.seller' } as const;
    const HELP = { own: 'stock.group.own.help', seller: 'stock.group.seller.help' } as const;
</script>

<Stack {dataTest}>
    {#each groups as group (group.key)}
        {#if group.places.length > 0}
            <CollapsibleSection
                {lang}
                id="{dataTest}-{group.key}"
                title={t(TITLE[group.key as keyof typeof TITLE], lang)}
                help={t(HELP[group.key as keyof typeof HELP], lang)}
            >
                {#snippet summary()}{t('stock.group.count', lang, { count: group.places.length })}{/snippet}
                <Stack>
                    {#each group.places as place (place.id)}
                        <StockPlaceCard
                            {lang}
                            {place}
                            mark={markOf(place.marketplace)}
                            href={hrefOf(place)}
                            dataTest="{dataTest}-card"
                        />
                    {/each}
                </Stack>
            </CollapsibleSection>
        {/if}
    {/each}
</Stack>
