<script lang="ts">
    import { api } from '$lib/api/api';
    import Button from '$lib/components/ui/Button.svelte';
    import DisclosureClose from '$lib/components/ui/DisclosureClose.svelte';
    import Field from '$lib/components/ui/Field.svelte';
    import FormAnswer from '$lib/components/ui/FormAnswer.svelte';
    import FormButtons from '$lib/components/ui/FormButtons.svelte';
    import GuardedForm from '$lib/components/ui/GuardedForm.svelte';
    import NumberField from '$lib/components/ui/NumberField.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import TextBox from '$lib/components/ui/TextBox.svelte';
    import { answerLines } from '$lib/forms/answer';
    import { spaForm } from '$lib/forms/super-form';
    import { tError } from '$lib/i18n/form-error';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { PURCHASE_TEXT_MAX, supplierOrderPayload, supplierOrderSchema } from '$lib/validation/purchase';
    import type { TPurchaseDetails } from './types';

    /**
     * «Заказал»: one entry of «Заказано у поставщика» — the units ordered, the day they are expected and a note. The boxes start
     * with the units of «Купить» and with the day that is today plus the product's «Срок поставки» (the page computes it), so the
     * owner who ordered what wyo advised only presses «Записать заказ». wyo sends nothing to the supplier: the entry only
     * stops wyo from advising the same purchase again. Saved with `POST /api/v1/purchase/products/{id}/orders`; the page is told
     * the product as the wyo server counted it after the save. Drawn inside a `DisclosureForm`, which closes after a save.
     */
    interface IProps {
        lang: TLocale;
        productId: string;
        /** «Купить» of the product, put into the units box; none (or 0) leaves the box empty. */
        units: number | undefined;
        /** The day the delivery is expected, `YYYY-MM-DD`: today plus the product's «Срок поставки». */
        expectedOn: string;
        onSaved: (details: TPurchaseDetails) => void;
        /** The form's id and the prefix of every `data-test` in it. */
        id?: string;
    }

    let { lang, productId, units, expectedOn, onSaved, id = 'purchase-order' }: IProps = $props();

    // svelte-ignore state_referenced_locally
    const formId = id;
    // svelte-ignore state_referenced_locally
    const path = `/api/v1/purchase/products/${encodeURIComponent(productId)}/orders`;

    // svelte-ignore state_referenced_locally
    const made = spaForm(
        supplierOrderSchema,
        { units: units === undefined || units === 0 ? '' : String(units), expectedOn, note: '' },
        {
            id: formId,
            resetForm: false,
            send: async (values) => {
                const result = await api.post<TPurchaseDetails>(path, supplierOrderPayload(values));
                if (result.ok) onSaved(result.data);
                return result;
            }
        }
    );
    const { form, errors, message, enhance, submitting } = made;

    const answer = $derived(answerLines($message, lang, t('purchase.orders.form.saved', lang)));
</script>

<GuardedForm {id} dataTest={id} superform={{ enhance, submitting }}>
    <Stack>
        <Field
            label={t('purchase.orders.form.units', lang)}
            help={t('purchase.orders.form.units.help', lang)}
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
        <Field
            label={t('purchase.orders.form.expectedOn', lang)}
            help={t('purchase.orders.form.expectedOn.help', lang)}
            for="{id}-expectedOn-box"
            testId="{id}-expectedOn"
            dataTest="{id}-expectedOn-field"
            error={tError($errors.expectedOn, lang)}
        >
            <TextBox
                id="{id}-expectedOn-box"
                type="date"
                name="expectedOn"
                bind:value={$form.expectedOn}
                invalid={Boolean($errors.expectedOn)}
                class="sm:max-w-xs"
                dataTest="{id}-expectedOn-box"
            />
        </Field>
        <Field
            label={t('purchase.orders.form.note', lang)}
            help={t('purchase.orders.form.note.help', lang)}
            for="{id}-note-box"
            testId="{id}-note"
            dataTest="{id}-note-field"
            error={tError($errors.note, lang)}
        >
            <TextBox
                id="{id}-note-box"
                name="note"
                bind:value={$form.note}
                maxlength={PURCHASE_TEXT_MAX}
                invalid={Boolean($errors.note)}
                class="sm:max-w-md"
                dataTest="{id}-note-box"
            />
        </Field>
        <FormButtons>
            <Button type="submit" dataTest="{id}-send">{t('purchase.orders.form.submit', lang)}</Button>
            <DisclosureClose />
            {#snippet below()}
                <FormAnswer saved={answer.saved} error={answer.error} dataTest="{id}-answer" />
            {/snippet}
        </FormButtons>
    </Stack>
</GuardedForm>
