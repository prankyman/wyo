<script lang="ts">
    import MarketplaceMark from '$lib/components/marketplaces/MarketplaceMark.svelte';
    import type { TMarketplace } from '$lib/components/marketplaces/types';
    import ProductCell from '$lib/components/orders/ProductCell.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import AdvertisingCampaignList from './AdvertisingCampaignList.svelte';
    import CostPriceForm from './CostPriceForm.svelte';
    import CostPriceHistory from './CostPriceHistory.svelte';
    import ProfitFacts from './ProfitFacts.svelte';
    import ProfitNotCounted from './ProfitNotCounted.svelte';
    import { profitProductLines } from './profit-words';
    import { totalsFacts } from './totals-facts';
    import type { TAdvertisingCampaignList, TChargeName, TCostPriceProduct, TProfitProduct } from './types';

    /**
     * What a row of «По товарам» opens: the product (each marketplace product the matching rule joined), its numbers at each
     * marketplace that sold it in the period, why its profit is not counted when it is not, the form of its cost price and the prices
     * it has had. The numbers are the same list as a marketplace's card (`ProfitFacts` through `totalsFacts`), so each is named and
     * explained in one way — the charges kept inside the payout and the ones tied to the product beyond it, by kind
     * (`ChargeBreakdown`). A product no marketplace sold in the period says so and still offers the price form.
     */
    interface IProps {
        lang: TLocale;
        item: TProfitProduct;
        /** The marketplaces, for each one's name and colour mark. */
        marketplaces: TMarketplace[];
        /** The rate of the tax in hundredths of a percent; 0 is no tax. */
        taxRate: number;
        /** The marketplaces' own names of the kinds of charge they number. */
        chargeNames?: readonly TChargeName[];
        /** Today's day, `YYYY-MM-DD`: the day a new price starts on. */
        today: string;
        /**
         * The campaigns that spent on the product in the period (Plan 12), with the statistics the marketplace gave for it (Plan 13)
         * and the share of the product's advertising in its revenue; without them no such section is drawn.
         */
        campaigns?: TAdvertisingCampaignList | null;
        /** Told the product with its prices as the wyo server stored them, after a save. */
        onSaved: (product: TCostPriceProduct) => void;
        /** The details are `<dataTest>`; a marketplace `-marketplace`, its numbers `-<code>-<number>`, the campaigns `-campaigns`, the form `-cost`, the prices `-history`. */
        dataTest?: string;
    }

    let {
        lang,
        item,
        marketplaces,
        taxRate,
        chargeNames = [],
        today,
        campaigns,
        onSaved,
        dataTest = 'profit-product'
    }: IProps = $props();

    const markOf = (code: string) => marketplaces.find((marketplace) => marketplace.code === code)?.mark;
</script>

<Stack {dataTest}>
    <ProductCell {lang} lines={profitProductLines(item)} testId="{dataTest}-product" />
    <ProfitNotCounted
        {lang}
        totals={item.totals}
        variant="product"
        differentPrices={item.product.different}
        dataTest="{dataTest}-nc"
    />
    {#if item.marketplaces.length === 0}
        <p class="text-sm text-ink-600" data-test="{dataTest}-none">{t('profit.product.none', lang)}</p>
    {/if}
    {#each item.marketplaces as place (place.marketplace)}
        <section class="rounded border border-ink-200 p-3" data-test="{dataTest}-marketplace">
            <Stack>
                <h4 class="text-sm font-medium text-ink-900">
                    <MarketplaceMark {lang} code={place.marketplace} mark={markOf(place.marketplace)} />
                </h4>
                <ProfitFacts
                    {lang}
                    dataTest="{dataTest}-{place.marketplace}"
                    items={totalsFacts(place.totals, lang, { marketplaces: [place.marketplace], taxRate, chargeNames })}
                />
            </Stack>
        </section>
    {/each}
    {#if campaigns !== undefined}
        <AdvertisingCampaignList
            {lang}
            list={campaigns}
            variant="product"
            share={{ spend: item.totals.advertising.spent, revenue: item.totals.revenue }}
            dataTest="{dataTest}-campaigns"
        />
    {/if}
    <CostPriceForm {lang} product={item.product} {today} id="{dataTest}-cost" {onSaved} />
    <CostPriceHistory {lang} product={item.product} dataTest="{dataTest}-history" />
</Stack>
