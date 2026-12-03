<script lang="ts">
    import { api } from '$lib/api/api';
    import Field from '$lib/components/ui/Field.svelte';
    import NumberField from '$lib/components/ui/NumberField.svelte';
    import SectionForm from '$lib/components/ui/SectionForm.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import type { ISectionSuperForm } from '$lib/forms/section-form';
    import { spaForm } from '$lib/forms/super-form';
    import { tError } from '$lib/i18n/form-error';
    import { formatIsoDay } from '$lib/i18n/format-date';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { myStockPayload, myStockSchema } from '$lib/validation/purchase';
    import { untrack } from 'svelte';
    import { myStockIsOld } from './purchase-words';
    import type { TMyStock, TPurchaseDetails } from './types';

    /**
     * «На моём складе»: the units the owner keeps where no marketplace sees them, in a folded section of the product's panel. The
     * section's «?» says what the number is, where it counts and where it must not be typed (a warehouse wyo already sees would count
     * twice). Under the box stands the day the number was typed on; once that day is more than 30 days ago the line asks the owner
     * to check the number, because wyo cannot know when those units sell. An empty box removes the number. Saved with
     * `PUT /api/v1/purchase/products/{id}/my-stock`; the page is told the product as the wyo server counted it after the save.
     */
    interface IProps {
        lang: TLocale;
        productId: string;
        /** The number as stored; undefined when the owner typed none. */
        mine: TMyStock | undefined;
        /** Today's day, `YYYY-MM-DD`: what «more than 30 days ago» is counted from. */
        today: string;
        onSaved: (details: TPurchaseDetails) => void;
        /** The section is `<id>`, its form `<id>-form`, its box `<id>-units-box`; `purchase-mine` by default. */
        id?: string;
    }

    let { lang, productId, mine, today, onSaved, id = 'purchase-mine' }: IProps = $props();

    // svelte-ignore state_referenced_locally
    const formId = `${id}-form`;
    // svelte-ignore state_referenced_locally
    const path = `/api/v1/purchase/products/${encodeURIComponent(productId)}/my-stock`;
    // The line under the box follows what the wyo server stored last, not what is typed.
    // svelte-ignore state_referenced_locally
    let stored = $state(mine);

    // svelte-ignore state_referenced_locally
    const made = spaForm(
        myStockSchema,
        { units: mine === undefined ? '' : String(mine.units) },
        {
            id: formId,
            resetForm: false,
            saved: 'section',
            send: async (values) => {
                const result = await api.put<TPurchaseDetails>(path, myStockPayload(values));
                if (result.ok) {
                    stored = result.data.mine;
                    onSaved(result.data);
                }
                return result;
            }
        }
    );
    const { form, errors } = made;
    const section = made as unknown as ISectionSuperForm;

    // The number can change somewhere else (an entry that arrived and was added to it, a loaded file): the box and the line follow
    // what the wyo server holds. A number the page tells again unchanged leaves what the owner typed alone.
    $effect(() => {
        const incoming = mine;
        untrack(() => {
            if (JSON.stringify(incoming) === JSON.stringify(stored)) return;
            stored = incoming;
            made.form.update(() => ({ units: incoming === undefined ? '' : String(incoming.units) }), { taint: false });
        });
    });

    const entered = $derived.by(() => {
        if (stored === undefined) return t('purchase.mine.none', lang);
        const date = formatIsoDay(stored.setOn, lang);
        return t(myStockIsOld(stored.setOn, today) ? 'purchase.mine.check' : 'purchase.mine.entered', lang, { date });
    });
</script>

<SectionForm
    {lang}
    {id}
    title={t('purchase.mine.title', lang)}
    help={t('purchase.mine.help', lang)}
    helpTestId="{id}-help"
    form={section}
>
    <Stack>
        <Field
            label={t('purchase.mine.units', lang)}
            for="{id}-units-box"
            testId="{id}-units"
            dataTest="{id}-units-field"
            error={tError($errors.units, lang)}
        >
            <NumberField
                id="{id}-units-box"
                name="units"
                {lang}
                bind:value={$form.units as string}
                class="sm:max-w-xs"
                dataTest="{id}-units-box"
            />
        </Field>
        <p class="text-xs text-ink-600" data-test="{id}-entered">{entered}</p>
    </Stack>
</SectionForm>
