<script lang="ts">
    import { api } from '$lib/api/api';
    import Field from '$lib/components/ui/Field.svelte';
    import NumberField from '$lib/components/ui/NumberField.svelte';
    import SectionForm from '$lib/components/ui/SectionForm.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import TextBox from '$lib/components/ui/TextBox.svelte';
    import type { ISectionSuperForm } from '$lib/forms/section-form';
    import { spaForm } from '$lib/forms/super-form';
    import { tError } from '$lib/i18n/form-error';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import {
        purchaseSettingsPayload,
        purchaseSettingsSchema,
        purchaseSettingsStart,
        PURCHASE_TEXT_MAX
    } from '$lib/validation/purchase';
    import { untrack } from 'svelte';
    import type { TPurchaseDetails, TPurchaseSettingsView, TPurchaseSettingValue } from './types';

    /**
     * The five purchase settings of one product — «Срок поставки», «Запас на», «Страховой запас», «Кратность», «Поставщик» — and
     * «Не закупаю», in a folded section of the product's panel. A box holds the product's own value; a blank box means the product is
     * counted by the default of «Настройки», and the mark beside the label says which of the two counts («14 — по умолчанию»,
     * «21 — для этого товара»). Saved with `PUT /api/v1/purchase/products/{id}/settings`; the page is told the product as the wyo
     * server counted it after the save. The form keeps its values after a save, because it changes settings, it does not add a row.
     */
    interface IProps {
        lang: TLocale;
        /** The product's id as `GET /api/v1/purchase` names it (a barcode or an article key). */
        productId: string;
        settings: TPurchaseSettingsView;
        onSaved: (details: TPurchaseDetails) => void;
        /** The section is `<id>`, its form `<id>-form`, a box `<id>-<setting>-box`; `purchase-settings` by default. */
        id?: string;
    }

    let { lang, productId, settings, onSaved, id = 'purchase-settings' }: IProps = $props();

    // svelte-ignore state_referenced_locally
    const start = purchaseSettingsStart(settings);
    // svelte-ignore state_referenced_locally
    const formId = `${id}-form`;
    // svelte-ignore state_referenced_locally
    const path = `/api/v1/purchase/products/${encodeURIComponent(productId)}/settings`;

    const made = spaForm(purchaseSettingsSchema, start, {
        id: formId,
        resetForm: false,
        saved: 'section',
        send: async (values) => {
            const result = await api.put<TPurchaseDetails>(path, purchaseSettingsPayload(values, settings));
            if (result.ok) onSaved(result.data);
            return result;
        }
    });
    const { form, errors } = made;
    const section = made as unknown as ISectionSuperForm;

    // The settings can change somewhere else (a loaded file) or come back counted after a save: the boxes follow what the wyo server
    // holds. Settings told again unchanged leave what the owner typed alone.
    // svelte-ignore state_referenced_locally
    let heldKey = JSON.stringify(settings);
    $effect(() => {
        const incoming = settings;
        untrack(() => {
            const key = JSON.stringify(incoming);
            if (key === heldKey) return;
            heldKey = key;
            made.form.update(() => purchaseSettingsStart(incoming), { taint: false });
        });
    });

    type TNumberKey = 'leadDays' | 'coverDays' | 'safetyDays' | 'pack';
    const NUMBERS: TNumberKey[] = ['leadDays', 'coverDays', 'safetyDays', 'pack'];

    /** The mark beside a number's label: what the box holds, or the default that counts while it is blank. */
    function markOf(key: TNumberKey, typed: string | undefined, value: TPurchaseSettingValue): string {
        const text = (typed ?? '').trim();
        if (text !== '') return t('purchase.settings.own', lang, { value: text });
        // The wyo server names the default only while the product follows it.
        return value.own
            ? t('purchase.settings.defaultOnly', lang)
            : t('purchase.settings.default', lang, { value: value.value });
    }
</script>

<SectionForm
    {lang}
    {id}
    title={t('purchase.settings.title', lang)}
    help={t('purchase.settings.help', lang)}
    form={section}
>
    <Stack>
        {#each NUMBERS as key (key)}
            <Field
                label={t(`purchase.settings.${key}.label`, lang)}
                help={t(`purchase.settings.${key}.help`, lang)}
                for="{id}-{key}-box"
                testId="{id}-{key}"
                dataTest="{id}-{key}-field"
                error={tError($errors[key], lang)}
            >
                {#snippet aside()}
                    <span class="text-xs text-ink-600" data-test="{id}-{key}-mark">
                        {markOf(key, $form[key] ?? undefined, settings[key])}
                    </span>
                {/snippet}
                <NumberField
                    id="{id}-{key}-box"
                    name={key}
                    {lang}
                    bind:value={$form[key] as string}
                    class="sm:max-w-xs"
                    dataTest="{id}-{key}-box"
                />
            </Field>
        {/each}
        <Field
            label={t('purchase.settings.supplier.label', lang)}
            help={t('purchase.settings.supplier.help', lang)}
            for="{id}-supplier-box"
            testId="{id}-supplier"
            dataTest="{id}-supplier-field"
            error={tError($errors.supplier, lang)}
        >
            <TextBox
                id="{id}-supplier-box"
                name="supplier"
                bind:value={$form.supplier}
                maxlength={PURCHASE_TEXT_MAX}
                invalid={Boolean($errors.supplier)}
                class="sm:max-w-md"
                dataTest="{id}-supplier-box"
            />
        </Field>
        <Field
            layout="inline"
            label={t('purchase.settings.notBought.label', lang)}
            help={t('purchase.settings.notBought.help', lang)}
            for="{id}-notBought-box"
            testId="{id}-notBought"
            dataTest="{id}-notBought-field"
        >
            <input
                id="{id}-notBought-box"
                type="checkbox"
                name="notBought"
                bind:checked={$form.notBought}
                class="size-5 shrink-0"
                data-test="{id}-notBought-box"
            />
        </Field>
    </Stack>
</SectionForm>
