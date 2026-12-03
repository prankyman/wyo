<script lang="ts">
    import CollapsibleSection from '$lib/components/ui/CollapsibleSection.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import EmptyState from '$lib/components/ui/EmptyState.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import { advertisingFigures, sumCampaignStats, type TCampaignStatKey } from './advertising-stats';
    import AdvertisingStatsFacts from './AdvertisingStatsFacts.svelte';
    import MoneyAmount from './MoneyAmount.svelte';
    import { chargeWords } from './profit-words';
    import type { TAdvertisingCampaign, TAdvertisingCampaignList } from './types';

    /**
     * «Рекламные кампании» (Plan 12), closed on arrival: every advertising campaign of the period, the largest bill first — its name in
     * the marketplace's words (or its number, or, for a money document's advertising tied to no campaign, its kind in the
     * marketplace's words), the marketplace and the account, what the marketplace billed for it, the part paid with its bonuses and
     * the part it tied to products. The spend of an advertising cabinet whose money the money documents already hold is marked «по
     * рекламному кабинету», with why it is not subtracted again. `variant="product"` is the list of one product's details: the
     * campaigns that spent on it, their part tied to it. Each campaign carries the statistics the marketplace gave for it (Plan 13):
     * shows, clicks, CTR, orders from advertising, their sum and ДРР — the figures of `advertisingFigures`, the same that
     * `AdvertisingStatsFacts` lists; a number the marketplace does not give says so, never 0. The product's list opens with the
     * statistics of all its campaigns added up (`AdvertisingStatsFacts`) and, with `share`, the share of advertising in its revenue.
     * wyo only reads the campaigns: it never creates, changes or stops one.
     */
    interface IProps {
        lang: TLocale;
        /** The answer of `GET /api/v1/advertising/campaigns`; `null` while it has not come or could not be read. */
        list: TAdvertisingCampaignList | null;
        variant?: 'period' | 'product';
        /** The product's advertising spend and revenue of the period (kopecks), for «Доля рекламы в выручке»; only for `variant="product"`. */
        share?: { spend: number; revenue: number };
        /**
         * The section is `<dataTest>` (its heading `-heading`, its «?» `-help`); its table `-table`, a cell `-<column>` (campaign,
         * billed, bonus, attributed, shows, clicks, ctr, orders, orderSum, drr), a cabinet's mark `-beside`, the product's added-up
         * statistics `-stats` (a figure `-stats-<key>`); «no advertising» `-empty`, «not loaded» `-loading`.
         */
        dataTest?: string;
    }

    let { lang, list, variant = 'period', share, dataTest = 'profit-campaigns' }: IProps = $props();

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
    /** The statistics' columns, after the money's. */
    const STAT_COLUMNS = [
        'shows',
        'clicks',
        'ctr',
        'orders',
        'orderSum',
        'drr'
    ] as const satisfies readonly TCampaignStatKey[];
    const STAT_KEYS: ReadonlySet<string> = new Set(STAT_COLUMNS);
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
        },
        ...STAT_COLUMNS.map((key): IDataListColumn<IRow> => ({
            key,
            labelKey: `profit.stats.${key}`,
            helpKey: `profit.stats.${key}.help`,
            align: 'end',
            custom: true
        }))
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

    /** The figure of a statistics' column: ДРР divides the part tied to the product on a product's list, the whole bill on the period's. */
    function figureOf(campaign: TAdvertisingCampaign, key: string) {
        const spend = variant === 'product' ? campaign.attributed : campaign.billed;
        return advertisingFigures({ stats: campaign.stats, spend, lang })[key as TCampaignStatKey];
    }

    const sum = $derived(sumCampaignStats(list?.campaigns ?? [], 'attributed'));
</script>

<CollapsibleSection {lang} id={dataTest} title={t(texts.title, lang)} help={t(texts.help, lang)}>
    {#if list === null}
        <p class="text-sm text-ink-600" data-test="{dataTest}-loading">{t('profit.campaigns.loading', lang)}</p>
    {:else if list.campaigns.length === 0}
        <EmptyState message={t('profit.campaigns.empty', lang)} dataTest="{dataTest}-empty" />
    {:else}
        <Stack>
            {#if variant === 'product'}
                <AdvertisingStatsFacts {lang} stats={sum.stats} spend={sum.spend} {share} dataTest="{dataTest}-stats" />
            {/if}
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
                    {:else if STAT_KEYS.has(column.key)}
                        {@const figure = figureOf(row.campaign, column.key)}
                        {#if figure === undefined}
                            <!-- every statistics' column has a figure -->
                        {:else if figure.kind === 'count'}
                            {formatCount(figure.value, lang)}
                        {:else if figure.kind === 'money'}
                            <MoneyAmount amount={figure.value} {lang} testid="{dataTest}-{column.key}-amount" />
                        {:else if figure.kind === 'percent'}
                            <span class="whitespace-nowrap tabular-nums">{figure.text}</span>
                        {:else}
                            <span class="text-xs text-ink-600" data-test="{dataTest}-{column.key}-missing"
                                >{figure.text}</span
                            >
                        {/if}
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
        </Stack>
    {/if}
</CollapsibleSection>
