<script lang="ts">
    import DataList from '$lib/components/ui/DataList.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { daysText, lastsText, NO_NUMBER, speedText, unitsText } from './purchase-words';
    import type {
        TPurchaseEarliest,
        TPurchasePeriod,
        TPurchasePlace,
        TPurchaseRealPlace,
        TPurchaseSales
    } from './types';

    /**
     * The warehouses a product lies in, one row each: what the marketplace shows as available there, the speed of sales of the orders
     * that left that warehouse and for how many days the stock of it lasts — wyo counts every warehouse by itself and only shows
     * the difference (it moves nothing and changes nothing at a marketplace). The warehouse that runs out first is marked. A
     * warehouse several marketplaces share is one warehouse: under the rows stand the numbers each marketplace gives for it and,
     * when they differ, a note that wyo counts the largest. Orders no warehouse could be named for are said under the rows.
     */
    interface IProps {
        lang: TLocale;
        places: TPurchasePlace[];
        /** The numbers each marketplace gives for the places that make one real warehouse. */
        realPlaces: TPurchaseRealPlace[];
        /** The orders no warehouse could be named for. */
        unplaced: TPurchaseSales;
        period: TPurchasePeriod;
        /** The warehouse that runs out first, as the product's row names it. */
        earliest: TPurchaseEarliest | undefined;
        /** The list is `<dataTest>`; its rows `<dataTest>-row`, a cell `<dataTest>-<column>`. */
        dataTest?: string;
    }

    let { lang, places, realPlaces, unplaced, period, earliest, dataTest = 'purchase-places' }: IProps = $props();

    interface IPlaceRow extends IDataListRow {
        place: TPurchasePlace;
    }

    const column = (key: string, rest: Partial<IDataListColumn<IPlaceRow>> = {}): IDataListColumn<IPlaceRow> => ({
        key,
        labelKey: `purchase.details.place.${key}`,
        helpKey: `purchase.details.place.${key}.help`,
        ...rest
    });

    const COLUMNS: IDataListColumn<IPlaceRow>[] = [
        column('name', { emphasis: 'primary', custom: true }),
        column('available', { align: 'end' }),
        column('speed', { align: 'end' }),
        column('lasts', { align: 'end' })
    ];

    const isEarliest = (place: TPurchasePlace) =>
        earliest !== undefined && place.name === earliest.name && place.lasts === earliest.lasts;

    const rows = $derived<IPlaceRow[]>(
        places.map((place) => ({
            id: place.id,
            place,
            cells: {
                available: place.available === undefined ? NO_NUMBER : unitsText(place.available, lang),
                speed: speedText(place.sales, lang),
                lasts: lastsText(place.lasts, lang)
            }
        }))
    );

    /** The kind of a warehouse in words: one real warehouse, the seller's own at a marketplace, or the marketplace's. */
    const kindKey = (place: TPurchasePlace) =>
        place.realId !== undefined
            ? 'purchase.details.place.real'
            : place.own
              ? 'purchase.details.place.seller'
              : 'purchase.details.place.marketplace';

    /** The real warehouses the places belong to, each with the numbers its marketplaces give and the largest of them. */
    const realGroups = $derived(
        [...new Set(places.flatMap((place) => (place.realId === undefined ? [] : [place.realId])))].map((realId) => {
            const lines = realPlaces.filter((line) => line.realId === realId);
            const named = lines.flatMap((line) => (line.available === undefined ? [] : [line.available]));
            return { realId, lines, max: Math.max(...named), differ: new Set(named).size > 1 };
        })
    );
</script>

<Stack>
    <DataList {lang} columns={COLUMNS} {rows} emptyKey="purchase.details.places.none" legend cellTestIds {dataTest}>
        {#snippet cell(item: IPlaceRow)}
            <span class="block font-medium break-words">{item.place.name}</span>
            <span class="block text-xs text-ink-600">
                {t(kindKey(item.place), lang)}{#if item.place.marketplace && item.place.accountName}
                    · {marketplaceName(item.place.marketplace, lang)}, {item.place.accountName}{/if}
            </span>
            {#if isEarliest(item.place)}
                <span class="block text-xs text-stop-800" data-test="{dataTest}-earliest">
                    {t('purchase.details.place.earliest', lang)}
                </span>
            {/if}
        {/snippet}
    </DataList>
    {#each realGroups as group (group.realId)}
        <ul class="flex flex-col gap-1 text-sm text-ink-700" data-test="{dataTest}-real" data-real-id={group.realId}>
            {#each group.lines as line (`${line.accountName}:${line.warehouseName}`)}
                <li data-test="{dataTest}-real-line">
                    {t('purchase.details.real.line', lang, {
                        marketplace: marketplaceName(line.marketplace, lang),
                        account: line.accountName,
                        warehouse: line.warehouseName,
                        available:
                            line.available === undefined
                                ? t('purchase.details.real.unknown', lang)
                                : formatCount(line.available, lang)
                    })}
                </li>
            {/each}
        </ul>
        {#if group.differ}
            <NoteBox tone="info" dataTest="{dataTest}-real-note">
                {t('purchase.details.real.note', lang, { max: formatCount(group.max, lang) })}
            </NoteBox>
        {/if}
    {/each}
    {#if unplaced.units > 0}
        <NoteBox tone="info" dataTest="{dataTest}-unplaced">
            {t('purchase.details.unplaced', lang, {
                units: formatCount(unplaced.units, lang),
                period: daysText(period.days, lang)
            })}
        </NoteBox>
    {/if}
</Stack>
