<script lang="ts">
    import { api } from '$lib/api/api';
    import MarketplaceMark from '$lib/components/marketplaces/MarketplaceMark.svelte';
    import type { TMarketplace } from '$lib/components/marketplaces/types';
    import Button from '$lib/components/ui/Button.svelte';
    import DisclosureClose from '$lib/components/ui/DisclosureClose.svelte';
    import Field from '$lib/components/ui/Field.svelte';
    import FormAnswer from '$lib/components/ui/FormAnswer.svelte';
    import FormButtons from '$lib/components/ui/FormButtons.svelte';
    import GuardedForm from '$lib/components/ui/GuardedForm.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import TextBox from '$lib/components/ui/TextBox.svelte';
    import { answerLines } from '$lib/forms/answer';
    import { spaForm } from '$lib/forms/super-form';
    import { tError } from '$lib/i18n/form-error';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { realWarehousePayload, realWarehouseSchema } from '$lib/validation/real-warehouse';
    import { placeKey, realWarehouseRefusal, sellerPlaces } from './real-warehouses';
    import { stockPlaceName } from './stock-numbers';
    import type { TRealWarehouse, TStockPlace } from './types';

    /**
     * The form that joins seller's warehouses into one real warehouse (`POST /api/v1/stock/real-warehouses`) or changes one (`PUT
     * …/{id}`, with `warehouse`): its name and the places ticked from «Ваши склады у маркетплейсов» — each tick the place's name,
     * its account and its marketplace. A place that is already in another real warehouse is shown, dimmed and unticked, with the
     * name of that warehouse, because the wyo server refuses it. An empty list of places says why there is nothing to tick. The
     * adding form empties after a save and stays open for the next one; the changing form keeps what was saved. The wyo server's own
     * refusals (a place in another real warehouse, a place no account lists) have texts here.
     */
    interface IProps {
        lang: TLocale;
        /** Every place the accounts list; only the seller's own can be ticked. */
        places: TStockPlace[];
        /** The adapters, for the colour mark of each place's marketplace. */
        marketplaces: TMarketplace[];
        /** The real warehouse being changed; without it the form adds one. */
        warehouse?: TRealWarehouse;
        /** The form's id and the prefix of every `data-test` in it. */
        id: string;
        /** Told after a save, so the page reads its places again. */
        onSaved: () => void;
    }

    let { lang, places, marketplaces, warehouse, id, onSaved }: IProps = $props();

    // svelte-ignore state_referenced_locally
    const formId = id;
    // svelte-ignore state_referenced_locally
    const changing = warehouse;
    const ticks = $derived(sellerPlaces(places));
    const markOf = (code: string) => marketplaces.find((marketplace) => marketplace.code === code)?.mark;

    const made = spaForm(
        realWarehouseSchema,
        { name: changing?.name ?? '', places: changing?.places.map(placeKey) ?? [] },
        {
            id: formId,
            // The adding form is empty for the next warehouse; the changing form keeps what it saved.
            resetForm: changing === undefined,
            refusals: realWarehouseRefusal,
            send: async (values) => {
                const payload = realWarehousePayload(values);
                const result = changing
                    ? await api.put<TRealWarehouse>(`/api/v1/stock/real-warehouses/${changing.id}`, payload)
                    : await api.post<TRealWarehouse>('/api/v1/stock/real-warehouses', payload);
                if (result.ok) onSaved();
                return result;
            }
        }
    );
    const { form, errors, message, enhance, submitting } = made;

    const answer = $derived(
        answerLines($message, lang, t(changing ? 'stock.real.form.saved' : 'stock.real.form.joined', lang))
    );

    /** The real warehouse a place is in when it is another one than this form changes: it cannot be ticked here. */
    const takenBy = (place: TStockPlace): string | undefined =>
        place.realId !== undefined && place.realId !== changing?.id ? place.realName : undefined;

    function tick(key: string, on: boolean): void {
        const without = $form.places.filter((entry) => entry !== key);
        $form.places = on ? [...without, key] : without;
    }
</script>

<GuardedForm {id} dataTest={id} superform={{ enhance, submitting }}>
    <Stack>
        <Field
            label={t('stock.real.form.name', lang)}
            help={t('stock.real.form.name.help', lang)}
            for="{id}-name-box"
            testId="{id}-name"
            dataTest="{id}-name-field"
            error={tError($errors.name, lang)}
        >
            <TextBox
                id="{id}-name-box"
                name="name"
                bind:value={$form.name}
                invalid={Boolean($errors.name)}
                class="sm:max-w-md"
                dataTest="{id}-name"
            />
        </Field>
        <Stack>
            <HeadingWithHelp
                text={t('stock.real.form.places', lang)}
                help={t('stock.real.form.places.help', lang)}
                level="h4"
                look="section"
                testId="{id}-places-help"
            />
            {#if ticks.length === 0}
                <NoteBox tone="info" dataTest="{id}-no-places">{t('stock.real.form.noPlaces', lang)}</NoteBox>
            {:else}
                <ul class="flex flex-col" data-test="{id}-places">
                    {#each ticks as place (place.id)}
                        {@const key = placeKey(place)}
                        {@const taken = takenBy(place)}
                        <li data-test="{id}-place" data-place-id={place.id}>
                            <Field
                                layout="inline"
                                for="{id}-place-{place.id}"
                                disabled={taken !== undefined}
                                testId="{id}-place-{place.id}"
                            >
                                <input
                                    id="{id}-place-{place.id}"
                                    type="checkbox"
                                    name="places"
                                    value={key}
                                    checked={$form.places.includes(key)}
                                    disabled={taken !== undefined}
                                    onchange={(event) => tick(key, event.currentTarget.checked)}
                                    class="size-5 shrink-0"
                                    data-test="{id}-place-box"
                                />
                                {#snippet labelContent()}
                                    <span class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
                                        <MarketplaceMark
                                            {lang}
                                            code={place.marketplace}
                                            mark={markOf(place.marketplace)}
                                        />
                                        <span class="min-w-0 break-words">{place.accountName}</span>
                                        <span class="min-w-0 font-medium break-words"
                                            >{stockPlaceName(place, lang)}</span
                                        >
                                        {#if taken !== undefined}
                                            <span class="min-w-0" data-test="{id}-place-taken"
                                                >{t('stock.real.form.place.taken', lang, { name: taken })}</span
                                            >
                                        {/if}
                                    </span>
                                {/snippet}
                            </Field>
                        </li>
                    {/each}
                </ul>
            {/if}
            {#if tError($errors.places, lang)}
                <p class="text-xs text-stop-700" role="alert" data-test="{id}-places-error" data-field-error>
                    {tError($errors.places, lang)}
                </p>
            {/if}
        </Stack>
        <FormButtons>
            <Button type="submit" dataTest="{id}-send"
                >{t(changing ? 'app.common.save' : 'stock.real.form.join', lang)}</Button
            >
            <DisclosureClose />
            {#snippet below()}
                <FormAnswer saved={answer.saved} error={answer.error} dataTest="{id}-answer" />
            {/snippet}
        </FormButtons>
    </Stack>
</GuardedForm>
