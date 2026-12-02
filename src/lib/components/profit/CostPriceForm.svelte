<script lang="ts">
    import { api } from '$lib/api/api';
    import Button from '$lib/components/ui/Button.svelte';
    import Field from '$lib/components/ui/Field.svelte';
    import FormAnswer from '$lib/components/ui/FormAnswer.svelte';
    import FormButtons from '$lib/components/ui/FormButtons.svelte';
    import GuardedForm from '$lib/components/ui/GuardedForm.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import NumberField from '$lib/components/ui/NumberField.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import TextBox from '$lib/components/ui/TextBox.svelte';
    import { answerLines } from '$lib/forms/answer';
    import { spaForm } from '$lib/forms/super-form';
    import { tError } from '$lib/i18n/form-error';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { costPriceBoxText, costPricePayload, costPriceSchema } from '$lib/validation/cost-price';
    import type { TCostPriceProduct } from './types';

    /**
     * The form that keeps one product's cost price of one unit — «Себестоимость одной единицы товара, ₽» — and the day it starts on
     * («Действует с», today to start with). The roubles typed become whole kopecks without a floating-point step; the wyo server
     * keeps the price against every barcode of the product (its article when it has none), so the price counts on every
     * marketplace and on every sale from that day. The box starts with the price that counts today, and empty when the product has
     * none or its parts had different ones: wyo does not choose one of them. The form keeps its values after a save, because it
     * changes a price, it does not add a row. A product that has neither a barcode nor an article cannot keep a price, and says so.
     */
    interface IProps {
        lang: TLocale;
        product: TCostPriceProduct;
        /** Today's day, `YYYY-MM-DD`, in the installation's time zone as the page knows it: the day the new price starts on. */
        today: string;
        /** The form's id and the prefix of every `data-test` in it. */
        id: string;
        /** Told the product with its prices as the wyo server stored them, after a save. */
        onSaved: (product: TCostPriceProduct) => void;
    }

    let { lang, product, today, id, onSaved }: IProps = $props();

    // svelte-ignore state_referenced_locally
    const formId = id;
    // svelte-ignore state_referenced_locally
    const productId = product.id;

    /** The boxes' starting values: the price that counts today (the latest one whose day has come), empty when the product has none or has different ones — wyo does not choose one of them — and today as the day. */
    function startingValues(of: TCostPriceProduct, day: string, language: TLocale): { price: string; from: string } {
        const counting =
            of.different.length > 0
                ? undefined
                : [...of.history].filter((entry) => entry.from <= day).sort((a, b) => b.from.localeCompare(a.from))[0];
        return { price: counting ? costPriceBoxText(counting.price, language) : '', from: day };
    }

    // svelte-ignore state_referenced_locally
    const start = startingValues(product, today, lang);

    const made = spaForm(costPriceSchema, start, {
        id: formId,
        resetForm: false,
        send: async (values) => {
            const result = await api.put<TCostPriceProduct>('/api/v1/cost-prices', costPricePayload(productId, values));
            if (result.ok) onSaved(result.data);
            return result;
        }
    });
    const { form, errors, message, enhance, submitting } = made;

    // What the person typed stays in the box as typed: after a save the form library writes the checked value (a dot for the
    // decimal mark) back into its values, and a Russian reader's «300,5» must not turn into «300.5» under their hands.
    let priceText = $state($form.price);

    const answer = $derived(answerLines($message, lang, t('costPrice.form.saved', lang)));
</script>

{#if !product.canKeep}
    <NoteBox tone="info" dataTest="{id}-cannot-keep">{t('costPrice.form.cannotKeep', lang)}</NoteBox>
{:else}
    <GuardedForm {id} dataTest={id} superform={{ enhance, submitting }}>
        <Stack>
            <Field
                label={t('costPrice.form.price', lang)}
                help={t('costPrice.form.price.help', lang)}
                for="{id}-price-box"
                testId="{id}-price"
                dataTest="{id}-price-field"
                error={tError($errors.price, lang)}
            >
                <NumberField
                    id="{id}-price-box"
                    name="price"
                    {lang}
                    decimals={2}
                    value={priceText}
                    oninput={(event) => {
                        priceText = event.currentTarget.value;
                        $form.price = priceText;
                    }}
                    class="sm:max-w-xs"
                    dataTest="{id}-price"
                />
            </Field>
            <Field
                label={t('costPrice.form.from', lang)}
                help={t('costPrice.form.from.help', lang)}
                for="{id}-from-box"
                testId="{id}-from"
                dataTest="{id}-from-field"
                error={tError($errors.from, lang)}
            >
                <TextBox
                    id="{id}-from-box"
                    type="date"
                    name="from"
                    bind:value={$form.from}
                    invalid={Boolean($errors.from)}
                    class="sm:max-w-xs"
                    dataTest="{id}-from"
                />
            </Field>
            <FormButtons>
                <Button type="submit" dataTest="{id}-send">{t('app.common.save', lang)}</Button>
                {#snippet below()}
                    <FormAnswer saved={answer.saved} error={answer.error} dataTest="{id}-answer" />
                {/snippet}
            </FormButtons>
        </Stack>
    </GuardedForm>
{/if}
