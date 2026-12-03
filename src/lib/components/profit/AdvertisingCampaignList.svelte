<script lang="ts">
    import CollapsibleSection from '$lib/components/ui/CollapsibleSection.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import EmptyState from '$lib/components/ui/EmptyState.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import MoneyAmount from './MoneyAmount.svelte';
    import { chargeWords } from './profit-words';
    import type { TAdvertisingCampaign, TAdvertisingCampaignList } from './types';

    /**
     * «Рекламные кампании» (Plan 12), closed on arrival: every advertising campaign of the period, the largest bill first — its name in
     * the marketplace's words (or its number, or, for a money document's advertising tied to no campaign, its kind in the
     * marketplace's words), the marketplace and the account, what the marketplace billed for it, the part paid with its bonuses and
     * the part it tied to products. The spend of an advertising cabinet whose money the money documents already hold is marked «по
     * рекламному кабинету», with why it is not subtracted again. `variant="product"` is the list of one product's details: the
     * campaigns that spent on it, their part tied to it. wyo only reads the campaigns: it never creates, changes or stops one.
     */
    interface IProps {
        lang: TLocale;
        /** The answer of `GET /api/v1/advertising/campaigns`; `null` while it has not come or could not be read. */
        list: TAdvertisingCampaignList | null;
        variant?: 'period' | 'product';
        /**
         * The section is `<dataTest>` (its heading `-heading`, its «?» `-help`); its table `-table`, a cell `-<column>` (campaign,
         * billed, bonus, attributed), a cabinet's mark `-beside`; «no advertising» `-empty`, «not loaded» `-loading`.
         */
        dataTest?: string;
    }

    let { lang, list, variant = 'period', dataTest = 'profit-campaigns' }: IProps = $props();

    interface IRow extends IDataListRow {
        campaign: TAdvertisingCampaign;
    }

    /** The texts that differ between the period's list and one product's. */
    const TEXTS = {
        period: {
            title: 'profit.campaigns.title',
            help: 'profit.campaigns.help',
            attributed: 'profit.campaigns.column.attributed',
            attributedHelp: 'profit.campaigns.column.attributed.help'
        },
        product: {
            title: 'profit.campaigns.product.title',
            help: 'profit.campaigns.product.help',
            attributed: 'profit.campaigns.product.column.attributed',
            attributedHelp: 'profit.campaigns.product.column.attributed.help'
        }
    };
    const texts = $derived(TEXTS[variant]);
    const columns = $derived<IDataListColumn<IRow>[]>([
        {
            key: 'campaign',
            labelKey: 'profit.campaigns.column.campaign',
            helpKey: 'profit.campaigns.column.campaign.help',
            emphasis: 'primary',
            custom: true
        },
        {
            key: 'billed',
            labelKey: 'profit.campaigns.column.billed',
            helpKey: 'profit.campaigns.column.billed.help',
            align: 'end',
            custom: true
        },
        {
            key: 'bonus',
            labelKey: 'profit.campaigns.column.bonus',
            helpKey: 'profit.campaigns.column.bonus.help',
            align: 'end',
            custom: true
        },
        {
            key: 'attributed',
            labelKey: texts.attributed,
            helpKey: texts.attributedHelp,
            align: 'end',
            custom: true
        }
    ]);

    const rows = $derived<IRow[]>(
        (list?.campaigns ?? []).map((campaign) => ({
            id: `${campaign.accountId}/${campaign.number}/${campaign.kind}/${campaign.currency}`,
            campaign,
            cells: {}
        }))
    );

    /** A campaign's name: the marketplace's, else its number, else its kind in the marketplace's words. */
    function nameOf(campaign: TAdvertisingCampaign): string {
        if (campaign.name !== '') return campaign.name;
        if (campaign.number !== '') return t('profit.campaigns.number', lang, { number: campaign.number });
        return chargeWords(campaign.kind, [campaign.marketplace], lang).label;
    }

    function amountOf(campaign: TAdvertisingCampaign, key: string): number {
        return key === 'billed' ? campaign.billed : key === 'bonus' ? campaign.bonus : campaign.attributed;
    }
</script>

<CollapsibleSection {lang} id={dataTest} title={t(texts.title, lang)} help={t(texts.help, lang)}>
    {#if list === null}
        <p class="text-sm text-ink-600" data-test="{dataTest}-loading">{t('profit.campaigns.loading', lang)}</p>
    {:else if list.campaigns.length === 0}
        <EmptyState message={t('profit.campaigns.empty', lang)} dataTest="{dataTest}-empty" />
    {:else}
        <DataList {lang} {columns} {rows} legend cellTestIds {dataTest}>
            {#snippet cell(row: IRow, column: IDataListColumn<IRow>)}
                {#if column.key === 'campaign'}
                    <span class="flex flex-col gap-1">
                        <span class="break-words text-ink-900">{nameOf(row.campaign)}</span>
                        <span class="text-xs break-words text-ink-600">
                            {marketplaceName(row.campaign.marketplace, lang)} · {row.campaign.accountName}
                        </span>
                        {#if row.campaign.beside}
                            <StatusBadgeWithHelp
                                label={t('profit.campaigns.beside', lang)}
                                tone="info"
                                help={t('profit.totals.advertising.cabinet.help', lang)}
                                testId="{dataTest}-beside"
                            />
                        {/if}
                    </span>
                {:else}
                    <MoneyAmount
                        amount={amountOf(row.campaign, column.key)}
                        currency={row.campaign.currency}
                        {lang}
                        testid="{dataTest}-{column.key}-amount"
                    />
                {/if}
            {/snippet}
        </DataList>
    {/if}
</CollapsibleSection>
