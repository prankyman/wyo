<script lang="ts">
    import MarketplaceMark from '$lib/components/marketplaces/MarketplaceMark.svelte';
    import ClickableCard from '$lib/components/ui/ClickableCard.svelte';
    import FactList from '$lib/components/ui/FactList.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { formatDateTime } from '$lib/i18n/format-date';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { stockGroupHelpKey, stockNotGivenKey, stockPlaceName } from './stock-numbers';
    import type { TStockPlace } from './types';

    /**
     * One place of the list «По складам»: a warehouse of one account. It names the place and whose it is (the marketplace and the
     * account), marks a place whose orders the seller delivers («доставляет продавец») and a place in a group of warehouses that
     * share one stock («в группе «<name>»») and a place the owner joined with others into one real warehouse («один склад «<name>»»), each
     * with its «?», and gives three facts: how many products have a number here, the
     * units «Доступно» in all (a dash when the marketplace gives no such number for this place — wyo never works it out) and when the
     * place was read, or that it was not read yet and what to do. A place whose stock the marketplace refused at its last reading
     * (`StockPlace.notGiven`) says so in the marketplace's own words in place of the numbers — it holds none, and never a 0 — and
     * gives the moment of the refusal. With an address the whole card is a link to the place's products;
     * without one it is the place's heading on its own page.
     */
    interface IProps {
        lang: TLocale;
        place: TStockPlace;
        /** The colour mark of the place's marketplace (`Marketplace.mark`). */
        mark?: string;
        /** Where the card opens the place's products; without it the card is no link. */
        href?: string;
        /** The element: `article` alone, `li` inside a list. */
        as?: 'article' | 'li';
        /** The card is `<dataTest>`, its name `<dataTest>-name`, its link `<dataTest>-link`, its marketplace `<dataTest>-mark`, its facts `<dataTest>-facts-<fact>`. */
        dataTest?: string;
    }

    let { lang, place, mark, href, as = 'article', dataTest = 'stock-place-card' }: IProps = $props();

    const name = $derived(stockPlaceName(place, lang));
    const notGivenKey = $derived(stockNotGivenKey(place.marketplace));
    const refusedFacts = $derived([
        {
            key: 'available',
            label: t('stock.card.available', lang),
            value: t(notGivenKey, lang),
            help: t(`${notGivenKey}.help`, lang)
        },
        {
            key: 'refusedAt',
            label: t('stock.card.refusedAt', lang),
            value: place.readAt === undefined ? '—' : formatDateTime(place.readAt, lang),
            help: t('stock.card.refusedAt.help', lang)
        }
    ]);
    const readFacts = $derived([
        {
            key: 'products',
            label: t('stock.card.products', lang),
            value: formatCount(place.products, lang),
            help: t('stock.card.products.help', lang)
        },
        {
            key: 'available',
            label: t('stock.card.available', lang),
            value: place.available === undefined ? '—' : formatCount(place.available, lang),
            help: t('stock.card.available.help', lang)
        },
        {
            key: 'readAt',
            label: t('stock.card.readAt', lang),
            value: place.readAt === undefined ? t('stock.card.notRead', lang) : formatDateTime(place.readAt, lang),
            help: t('stock.card.readAt.help', lang)
        }
    ]);
    const facts = $derived(place.notGiven ? refusedFacts : readFacts);
    const attributes = $derived({ 'data-place-id': place.id, 'data-own': String(place.own) });
</script>

{#snippet body()}
    <Stack>
        <span class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-sm text-ink-700">
            <MarketplaceMark {lang} code={place.marketplace} {mark} dataTest="{dataTest}-mark" />
            <span class="min-w-0 break-words" data-test="{dataTest}-account">{place.accountName}</span>
        </span>
        {#if place.sellerDelivers || place.groupName || place.realName}
            <span class="flex flex-wrap items-center gap-2">
                {#if place.sellerDelivers}
                    <StatusBadgeWithHelp
                        label={t('stock.card.sellerDelivers', lang)}
                        tone="info"
                        help={t('stock.card.sellerDelivers.help', lang)}
                        testId="{dataTest}-seller-delivers"
                    />
                {/if}
                {#if place.realName}
                    <StatusBadgeWithHelp
                        label={t('stock.card.real', lang, { name: place.realName })}
                        tone="info"
                        help={t('stock.card.real.help', lang, { name: place.realName })}
                        testId="{dataTest}-real"
                    />
                {/if}
                {#if place.groupName}
                    <StatusBadgeWithHelp
                        label={t('stock.card.group', lang, { name: place.groupName })}
                        tone="off"
                        help={t(stockGroupHelpKey(place.marketplace), lang)}
                        testId="{dataTest}-group"
                    />
                {/if}
            </span>
        {/if}
        <FactList items={facts} dataTest="{dataTest}-facts" />
    </Stack>
{/snippet}

{#if href}
    <ClickableCard {as} {href} {dataTest} linkDataTest="{dataTest}-link" class="p-4" {...attributes}>
        {#snippet title()}
            <span class="text-lg font-medium break-words text-ink-900" data-test="{dataTest}-name">{name}</span>
        {/snippet}
        <div class="mt-3">{@render body()}</div>
    </ClickableCard>
{:else}
    <svelte:element this={as} class="rounded border border-ink-200 bg-white p-4" data-test={dataTest} {...attributes}>
        <h3 class="text-lg font-medium break-words text-ink-900" data-test="{dataTest}-name">{name}</h3>
        <div class="mt-3">{@render body()}</div>
    </svelte:element>
{/if}
