<script lang="ts">
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import TestOrderBadge from '$lib/components/orders/TestOrderBadge.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { formatDateTime } from '$lib/i18n/format-date';
    import { localizePath, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import ProfitFacts from './ProfitFacts.svelte';
    import SaleKindBadge from './SaleKindBadge.svelte';
    import { saleStage } from './profit-words';
    import type { IProfitFact, TChargeName, TSale } from './types';

    /**
     * What a row of «Продажи и возвраты» opens: the record's kind, the marketplace and account, the marketplace's own number of
     * the record, the product's article, the moment, the units, and every amount in roubles — what the buyer paid, the revenue,
     * the charges kept inside the payout by kind (`ChargeBreakdown`, in the marketplace's own words), the payout, the amounts the marketplace shows in words of its own — with the
     * marketplace's status as it came, the stage of the amounts (waiting, preliminary or final) and the link to the record's order on
     * «Заказы». An amount the marketplace did not give is not listed; the revenue and the payout stay as a dash, because a reader
     * looks for them. A test record carries the mark of a test order, and a record whose money a document gave for the whole order,
     * split by wyo between the order's products by their prices (Plan 16), carries the mark of the split (`-split`).
     */
    interface IProps {
        lang: TLocale;
        sale: TSale;
        /** The marketplaces' own names of the kinds of charge they number. */
        chargeNames?: readonly TChargeName[];
        /** The record is `<dataTest>`; its kind `-kind`, its facts `-facts-<name>`, its stage `-stage`, its order link `-order`. */
        dataTest?: string;
    }

    let { lang, sale, chargeNames = [], dataTest = 'sale-details' }: IProps = $props();

    const marketplaceLabel = $derived(marketplaceName(sale.marketplace, lang));

    const facts = $derived.by<IProfitFact[]>(() => {
        const money = (
            key: string,
            labelKey: string,
            amount: number | undefined,
            extra: Partial<IProfitFact> = {}
        ): IProfitFact => ({
            key,
            label: t(labelKey, lang),
            help: t(`${labelKey}.help`, lang),
            amount: amount ?? null,
            currency: sale.currency,
            ...extra
        });
        const text = (key: string, value: string): IProfitFact => ({
            key,
            label: t(`sales.field.${key}`, lang),
            help: t(`sales.field.${key}.help`, lang),
            text: value
        });
        return [
            text('account', `${marketplaceLabel} · ${sale.accountName}`),
            text('number', sale.number),
            ...(sale.article === '' ? [] : [text('article', sale.article)]),
            text('at', formatDateTime(sale.at, lang)),
            {
                key: 'units',
                label: t('sales.column.units', lang),
                help: t('sales.column.units.help', lang),
                count: sale.units
            },
            ...(sale.buyerPrice === undefined ? [] : [money('buyerPrice', 'sales.field.buyerPrice', sale.buyerPrice)]),
            money('revenue', 'sales.column.revenue', sale.revenue),
            ...(sale.charges.length === 0
                ? []
                : [
                      {
                          key: 'charges',
                          label: t('profit.totals.charges', lang),
                          help: t('profit.totals.charges.help', lang),
                          currency: sale.currency,
                          breakdown: {
                              side: 'inside' as const,
                              charges: sale.charges,
                              marketplaces: [sale.marketplace],
                              chargeNames
                          }
                      }
                  ]),
            ...sale.shown.map((shown, index): IProfitFact => ({
                key: `shown-${index}`,
                label: shown.kind,
                help: t('sales.field.shown.help', lang),
                amount: shown.amount,
                currency: sale.currency
            })),
            money('payout', 'sales.column.payout', sale.payout, { workedOut: sale.payoutWorkedOut }),
            text('status', sale.status)
        ];
    });

    const stage = $derived(saleStage(sale));
</script>

<Stack {dataTest}>
    <div class="flex flex-wrap items-center gap-2">
        <SaleKindBadge {lang} kind={sale.kind} rowKind={sale.rowKind} size="md" testId="{dataTest}-kind" />
        {#if sale.test}
            <TestOrderBadge {lang} testId="{dataTest}-test" />
        {/if}
        {#if sale.split}
            <StatusBadgeWithHelp
                label={t('sales.split', lang)}
                tone="info"
                help={t('sales.split.help', lang)}
                testId="{dataTest}-split"
            />
        {/if}
    </div>
    <ProfitFacts {lang} items={facts} dataTest="{dataTest}-facts" />
    <p class="text-sm text-ink-700" data-test="{dataTest}-stage">{t(`sales.stage.${stage}`, lang)}</p>
    {#if sale.orderId !== undefined}
        <a
            class="text-sm text-brand-700 underline underline-offset-2"
            href={localizePath(`/orders?order=${sale.orderId}`, lang)}
            data-test="{dataTest}-order"
        >
            {t('sales.order.open', lang, { order: sale.order })}
        </a>
    {:else}
        <p class="text-sm text-ink-600" data-test="{dataTest}-no-order">
            {t('sales.order.none', lang, { order: sale.order })}
        </p>
    {/if}
</Stack>
