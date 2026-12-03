<script lang="ts">
    import { api } from '$lib/api/api';
    import MarketplaceMark from '$lib/components/marketplaces/MarketplaceMark.svelte';
    import type { TMarketplace } from '$lib/components/marketplaces/types';
    import ButtonWithHelp from '$lib/components/ui/ButtonWithHelp.svelte';
    import ConfirmationModal from '$lib/components/ui/ConfirmationModal.svelte';
    import DisclosureForm from '$lib/components/ui/DisclosureForm.svelte';
    import FormAnswer from '$lib/components/ui/FormAnswer.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { ApiAction } from '$lib/forms/api-action.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import RealWarehouseForm from './RealWarehouseForm.svelte';
    import { placeIn, realWarehouseRefusal } from './real-warehouses';
    import { stockPlaceName } from './stock-numbers';
    import type { TRealWarehouse, TStockPlace } from './types';

    /**
     * One real warehouse in the section «Один склад у нескольких маркетплейсов»: its name, the seller's warehouses at the
     * marketplaces that make it (each its marketplace, account and warehouse name; a place no account lists any more says so),
     * «Изменить» (`RealWarehouseForm`, which closes after a save) and «Разъединить», behind a window, which makes its places
     * plain places again. Every change is told to the page (`onChanged`), which reads the places again; the item keeps nothing of
     * its own.
     */
    interface IProps {
        lang: TLocale;
        warehouse: TRealWarehouse;
        /** Every place the accounts list. */
        places: TStockPlace[];
        /** The adapters, for the colour mark of each place's marketplace. */
        marketplaces: TMarketplace[];
        /** The item is `<dataTest>`, its name `<dataTest>-name`, a place `<dataTest>-place`, «Изменить» `<dataTest>-edit`, «Разъединить» `<dataTest>-split`. */
        dataTest?: string;
        onChanged: () => void;
    }

    let { lang, warehouse, places, marketplaces, dataTest = 'stock-real-item', onChanged }: IProps = $props();

    const action = new ApiAction();
    let asking = $state(false);
    const markOf = (code: string) => marketplaces.find((marketplace) => marketplace.code === code)?.mark;
    const members = $derived(warehouse.places.map((of) => ({ of, place: placeIn(places, of) })));

    async function split(): Promise<void> {
        const result = await action.run(
            () => api.delete(`/api/v1/stock/real-warehouses/${warehouse.id}`),
            undefined,
            realWarehouseRefusal
        );
        if (result?.ok) onChanged();
    }
</script>

<article class="rounded border border-ink-200 bg-white p-4" data-test={dataTest} data-real-id={warehouse.id}>
    <Stack>
        <h3 class="text-lg font-medium break-words text-ink-900" data-test="{dataTest}-name">{warehouse.name}</h3>
        <div class="flex flex-col gap-2">
            <p class="text-xs text-ink-600">{t('stock.real.item.places', lang)}</p>
            <ul class="flex flex-col gap-2">
                {#each members as { of, place } (`${of.accountId}:${of.warehouse}`)}
                    <li
                        class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 text-sm text-ink-800"
                        data-test="{dataTest}-place"
                    >
                        {#if place}
                            <MarketplaceMark {lang} code={place.marketplace} mark={markOf(place.marketplace)} />
                            <span class="min-w-0 break-words">{place.accountName}</span>
                            <span class="min-w-0 font-medium break-words">{stockPlaceName(place, lang)}</span>
                        {:else}
                            <span class="min-w-0 break-words" data-test="{dataTest}-place-unknown">
                                {t('stock.real.place.unknown', lang, {
                                    warehouse: of.warehouse,
                                    account: of.accountId
                                })}
                            </span>
                        {/if}
                    </li>
                {/each}
            </ul>
        </div>
        <DisclosureForm
            {lang}
            label={t('stock.real.edit', lang)}
            testId="{dataTest}-edit"
            openerTestId="{dataTest}-edit-open"
        >
            <RealWarehouseForm
                {lang}
                {places}
                {marketplaces}
                {warehouse}
                id="{dataTest}-{warehouse.id}-form"
                onSaved={onChanged}
            />
        </DisclosureForm>
        <div>
            <ButtonWithHelp
                variant="danger-outline"
                pending={action.pending}
                dataTest="{dataTest}-split"
                help={t('stock.real.split.help', lang)}
                helpLabel={t('stock.real.split', lang)}
                helpTestId="{dataTest}-split-help"
                onclick={() => (asking = true)}
            >
                {t('stock.real.split', lang)}
            </ButtonWithHelp>
            <FormAnswer saved={action.saved} error={action.error} dataTest="{dataTest}-answer" />
        </div>
    </Stack>
</article>

<ConfirmationModal
    bind:open={asking}
    title={t('stock.real.splitWindow.title', lang, { name: warehouse.name })}
    message={t('stock.real.splitWindow.message', lang)}
    confirmText={t('stock.real.splitWindow.confirm', lang)}
    cancelText={t('app.common.cancel', lang)}
    dataTest="{dataTest}-split-window"
    onConfirm={() => {
        void split();
    }}
/>
