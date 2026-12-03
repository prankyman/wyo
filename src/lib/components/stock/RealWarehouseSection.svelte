<script lang="ts">
    import type { TMarketplace } from '$lib/components/marketplaces/types';
    import CollapsibleSection from '$lib/components/ui/CollapsibleSection.svelte';
    import DisclosureForm from '$lib/components/ui/DisclosureForm.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import RealWarehouseForm from './RealWarehouseForm.svelte';
    import RealWarehouseItem from './RealWarehouseItem.svelte';
    import type { TRealWarehouse, TStockPlace } from './types';

    /**
     * «Один склад у нескольких маркетплейсов» under the list «По складам»: where the owner tells wyo that seller's warehouses of
     * several marketplaces are one physical warehouse, so its units are counted once — by the largest number its places give — in
     * «Доступно всего» of «По товарам», in the record of stock and on «Закупка». It teaches the problem first (the note: 10 units
     * of goods told to three marketplaces are not 30), lists the real warehouses already joined (`RealWarehouseItem`, each with
     * «Изменить» and «Разъединить») and offers «Объединить склады» (`RealWarehouseForm`, which stays open and empty for the next one).
     * The page draws it when the accounts list seller's warehouses at two or more marketplaces, or a real warehouse exists
     * (`realWarehousesShown`). Closed on arrival, with the count of what is joined beside its name; every change is told to the
     * page (`onChanged`), which reads the places again.
     */
    interface IProps {
        lang: TLocale;
        /** Every place the accounts list. */
        places: TStockPlace[];
        /** The adapters, for the colour mark of each place's marketplace. */
        marketplaces: TMarketplace[];
        /** The real warehouses joined so far. */
        warehouses: TRealWarehouse[];
        /** The section is `<dataTest>`, its note `<dataTest>-note`, its items `<dataTest>-item`, «Объединить склады» `<dataTest>-join`. */
        dataTest?: string;
        onChanged: () => void;
    }

    let { lang, places, marketplaces, warehouses, dataTest = 'stock-real', onChanged }: IProps = $props();
</script>

<CollapsibleSection
    {lang}
    id={dataTest}
    title={t('stock.real.title', lang)}
    help={t('stock.real.help', lang)}
    contentClass="flex flex-col gap-4 p-4"
>
    {#snippet summary()}{t('stock.real.count', lang, { count: warehouses.length })}{/snippet}
    <Stack>
        <NoteBox tone="info" dataTest="{dataTest}-note">{t('stock.real.note', lang)}</NoteBox>
        {#if warehouses.length === 0}
            <p class="text-sm text-ink-700" data-test="{dataTest}-none">{t('stock.real.none', lang)}</p>
        {:else}
            {#each warehouses as warehouse (warehouse.id)}
                <RealWarehouseItem {lang} {warehouse} {places} {marketplaces} dataTest="{dataTest}-item" {onChanged} />
            {/each}
        {/if}
        <DisclosureForm
            {lang}
            label={t('stock.real.join', lang)}
            after="stay"
            testId="{dataTest}-join"
            openerTestId="{dataTest}-join-open"
        >
            <RealWarehouseForm {lang} {places} {marketplaces} id="{dataTest}-join-form" onSaved={onChanged} />
        </DisclosureForm>
    </Stack>
</CollapsibleSection>
