<script lang="ts">
    import FactList from '$lib/components/ui/FactList.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { formatCount } from '$lib/i18n/format-number';
    import { formatIsoDay } from '$lib/i18n/format-date';
    import { t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import DeliveryList from './DeliveryList.svelte';
    import MyStockForm from './MyStockForm.svelte';
    import PurchasePlaces from './PurchasePlaces.svelte';
    import PurchaseSettingsForm from './PurchaseSettingsForm.svelte';
    import PurchaseStateBadge from './PurchaseStateBadge.svelte';
    import SupplierOrderList from './SupplierOrderList.svelte';
    import {
        daysText,
        lastsText,
        moneyText,
        noSpeedText,
        NO_NUMBER,
        orderByText,
        speedText,
        unitsText
    } from './purchase-words';
    import type { TPurchaseDetails } from './types';

    /**
     * What a row of «Закупка» opens: the state of the product, every number of its row with the way wyo counted it (the speed of
     * sales with the units and days it came from, what the seller has, what is ordered, how many days it lasts, the day to order by,
     * how many units to buy and what that costs), each marked as counted by wyo or typed by the owner; the day the record of stock
     * began when it began inside the period; the goods on their way to the marketplaces' own warehouses — the units counted, the
     * planned ones, the deliveries long on their way, the marketplaces whose key hides them with the reason, and every delivery
     * (`DeliveryList`, Plan 14); the warehouses with the speed and the days of each (`PurchasePlaces`); and the owner's
     * own numbers — the product's settings (`PurchaseSettingsForm`), «На моём складе» (`MyStockForm`) and «Заказано у поставщика»
     * (`SupplierOrderList`). A product with neither a barcode nor an article has no place to keep the owner's numbers, so no form
     * is drawn for it and the details say why. Anything the owner saves or changes is told to the page (`onChanged`), which reads
     * the product again; the details keep nothing of their own.
     */
    interface IProps {
        lang: TLocale;
        details: TPurchaseDetails;
        /** Today's day, `YYYY-MM-DD`, in the owner's zone. */
        today: string;
        onChanged: () => void;
        /** The details are `<dataTest>`; the facts `<dataTest>-facts`, a fact `<dataTest>-facts-<number>`, the warehouses `<dataTest>-places`. */
        dataTest?: string;
    }

    let { lang, details, today, onChanged, dataTest = 'purchase-details' }: IProps = $props();

    const row = $derived(details.product);
    const settings = $derived(details.settings);
    /** A product with no speed or one the owner does not buy has nothing to buy: a dash, never a 0. */
    const buys = $derived(row.state !== 'noSales' && row.state !== 'notBought');
    const mark = (text: string, kind: 'counted' | 'owner') => `${text} (${t(`purchase.mark.${kind}`, lang)})`;

    const facts = $derived.by(() => {
        const sales = row.sales;
        const speed =
            noSpeedText(sales, lang) ??
            t('purchase.details.speed.value', lang, {
                period: daysText(sales.days, lang),
                ordered: formatCount(sales.ordered, lang),
                cancelled: formatCount(sales.cancelled, lang),
                noStock: sales.noStock,
                counted: sales.counted,
                speed: speedText(sales, lang)
            });
        const have =
            row.marketplaces === undefined
                ? t('purchase.details.have.noMarketplace', lang, {
                      mine: unitsText(row.mine ?? 0, lang),
                      have: unitsText(row.have, lang)
                  })
                : t('purchase.details.have.value', lang, {
                      marketplaces: unitsText(row.marketplaces, lang),
                      mine: unitsText(row.mine ?? 0, lang),
                      have: unitsText(row.have, lang)
                  });
        const lasts =
            row.lasts === undefined
                ? NO_NUMBER
                : t('purchase.details.lasts.value', lang, {
                      lasts: lastsText(row.lasts, lang),
                      have: unitsText(row.have, lang)
                  });
        const orderBy =
            row.orderBy === undefined
                ? NO_NUMBER
                : t('purchase.details.orderBy.value', lang, { day: orderByText(row.orderBy, today, lang) });
        const buy = !buys
            ? NO_NUMBER
            : t(row.buy > 0 ? 'purchase.details.buy.value' : 'purchase.details.buy.none', lang, {
                  buy: unitsText(row.buy, lang),
                  lead: settings.leadDays.value,
                  cover: settings.coverDays.value,
                  safety: settings.safetyDays.value,
                  pack: settings.pack.value,
                  total: unitsText(row.total, lang)
              });
        const sum =
            row.sum !== undefined && row.price !== undefined
                ? t('purchase.details.sum.value', lang, {
                      sum: moneyText(row.sum, lang),
                      buy: unitsText(row.buy, lang),
                      price: moneyText(row.price, lang)
                  })
                : buys && row.buy > 0
                  ? t('purchase.noPrice', lang)
                  : NO_NUMBER;
        const onTheWay = [
            ...(row.onTheWay > 0 || row.hidden.length === 0
                ? [
                      row.onTheWay > 0 || row.planned > 0 || row.long > 0
                          ? t('purchase.details.onTheWay.value', lang, { units: unitsText(row.onTheWay, lang) })
                          : t('purchase.details.onTheWay.none', lang)
                  ]
                : []),
            ...(row.planned > 0
                ? [t('purchase.details.onTheWay.planned', lang, { planned: unitsText(row.planned, lang) })]
                : []),
            ...(row.long > 0 ? [tPlural('purchase.details.onTheWay.long', row.long, lang, { count: row.long })] : []),
            ...(row.hidden.length > 0
                ? [
                      t('purchase.details.onTheWay.hidden', lang, {
                          accounts: row.hidden
                              .map((h) => `${marketplaceName(h.marketplace, lang)}, ${h.accountName}`)
                              .join('; ')
                      })
                  ]
                : [])
        ].join('; ');
        const counted = (value: string) => (value === NO_NUMBER ? value : mark(value, 'counted'));
        const fact = (key: string, value: string, help: string, label = t(`purchase.column.${key}`, lang)) => ({
            key,
            label,
            value,
            help
        });
        const column = (key: string) => t(`purchase.column.${key}.help`, lang);
        return [
            fact('speed', counted(speed), column('speed')),
            fact('have', counted(have), column('have')),
            fact(
                'onTheWay',
                row.onTheWay === 0 && row.hidden.length > 0 ? onTheWay : counted(onTheWay),
                column('onTheWay')
            ),
            fact(
                'ordered',
                mark(t('purchase.details.ordered.value', lang, { ordered: unitsText(row.ordered, lang) }), 'owner'),
                column('ordered')
            ),
            fact(
                'total',
                counted(
                    t('purchase.details.total.value', lang, {
                        have: unitsText(row.have, lang),
                        onTheWay: unitsText(row.onTheWay, lang),
                        ordered: unitsText(row.ordered, lang),
                        total: unitsText(row.total, lang)
                    })
                ),
                t('purchase.details.total.help', lang),
                t('purchase.details.total', lang)
            ),
            fact('lasts', counted(lasts), column('lasts')),
            fact('orderBy', counted(orderBy), column('orderBy')),
            fact('buy', counted(buy), column('buy')),
            fact('sum', row.sum === undefined ? sum : counted(sum), column('sum'))
        ];
    });

    /** The record of stock began after the period did: the days before it count as days with stock, which the details say. */
    const sinceNote = $derived(
        details.since === undefined
            ? t('purchase.details.sinceNone', lang)
            : details.since > details.period.from
              ? t('purchase.details.since', lang, { date: formatIsoDay(details.since, lang) })
              : null
    );
</script>

<Stack>
    <div class="flex flex-wrap items-center gap-2">
        <PurchaseStateBadge {lang} {row} testId="{dataTest}-state" />
    </div>
    {#if !details.hasKeys}
        <NoteBox tone="info" dataTest="{dataTest}-no-keys">{t('purchase.details.noKeys', lang)}</NoteBox>
    {/if}
    <HeadingWithHelp
        text={t('purchase.details.numbers.title', lang)}
        help={t('purchase.details.numbers.help', lang)}
        testId="{dataTest}-numbers-help"
        level="h3"
    />
    <FactList items={facts} dataTest="{dataTest}-facts" />
    {#if sinceNote}
        <p class="text-xs text-ink-600" data-test="{dataTest}-since">{sinceNote}</p>
    {/if}
    {#each row.hidden as h, n (n)}
        <NoteBox tone="warning" dataTest="{dataTest}-hidden-{n}">
            {marketplaceName(h.marketplace, lang)}, {h.accountName}: {t(
                `marketplace.${h.marketplace}.note.missing.${h.category}`,
                lang
            )}
        </NoteBox>
    {/each}
    <HeadingWithHelp
        text={t('purchase.deliveries.title', lang)}
        help={t('purchase.deliveries.help', lang)}
        testId="{dataTest}-deliveries-help"
        level="h3"
    />
    <DeliveryList {lang} deliveries={details.deliveries} dataTest="{dataTest}-deliveries" />
    <HeadingWithHelp
        text={t('purchase.details.places.title', lang)}
        help={t('purchase.details.places.help', lang)}
        testId="{dataTest}-places-help"
        level="h3"
    />
    <PurchasePlaces
        {lang}
        places={details.places}
        realPlaces={details.realPlaces}
        unplaced={details.unplaced}
        period={details.period}
        earliest={row.earliest}
        dataTest="{dataTest}-places"
    />
    {#if details.hasKeys}
        <PurchaseSettingsForm {lang} productId={row.id} {settings} onSaved={() => onChanged()} />
        <MyStockForm {lang} productId={row.id} mine={details.mine} {today} onSaved={() => onChanged()} />
        <SupplierOrderList
            {lang}
            productId={row.id}
            orders={details.orders}
            {today}
            buy={row.buy > 0 ? row.buy : undefined}
            leadDays={settings.leadDays.value}
            onSaved={() => onChanged()}
            {onChanged}
        />
    {/if}
</Stack>
