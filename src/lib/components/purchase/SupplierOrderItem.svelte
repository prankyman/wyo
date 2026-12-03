<script lang="ts">
    import { api } from '$lib/api/api';
    import Button from '$lib/components/ui/Button.svelte';
    import ButtonWithHelp from '$lib/components/ui/ButtonWithHelp.svelte';
    import ConfirmationModal from '$lib/components/ui/ConfirmationModal.svelte';
    import Field from '$lib/components/ui/Field.svelte';
    import FormAnswer from '$lib/components/ui/FormAnswer.svelte';
    import ModalWindow from '$lib/components/ui/ModalWindow.svelte';
    import WindowButtons from '$lib/components/ui/WindowButtons.svelte';
    import { ApiAction } from '$lib/forms/api-action.svelte';
    import { formatIsoDay } from '$lib/i18n/format-date';
    import { t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import { overdueDays, unitsText } from './purchase-words';
    import type { TSupplierOrder } from './types';

    /**
     * One open entry of «Заказано у поставщика»: the units, the day they are expected, the note, a reminder once the expected day
     * has passed, «Пришло» (a window that asks whether the units went to a warehouse no marketplace knows, which adds them to
     * «На моём складе») and «Удалить» (a window that asks first). Both calls answer nothing, so the page is told (`onChanged`)
     * and reads the product again; the entry keeps nothing of its own.
     */
    interface IProps {
        lang: TLocale;
        order: TSupplierOrder;
        /** Today's day, `YYYY-MM-DD`: what the expected day is compared with. */
        today: string;
        onChanged: () => void;
        /** The entry is `<dataTest>`; its parts are `-units`, `-expected`, `-note`, `-late`, `-arrived`, `-delete`. */
        dataTest?: string;
    }

    let { lang, order, today, onChanged, dataTest = 'purchase-order-item' }: IProps = $props();

    const arrival = new ApiAction();
    const removal = new ApiAction();
    let askingArrived = $state(false);
    let askingDelete = $state(false);
    let addToMine = $state(false);

    const late = $derived(overdueDays(order.expectedOn, today));
    const units = $derived(unitsText(order.units, lang));

    async function arrive(): Promise<void> {
        const result = await arrival.run(() =>
            api.post<undefined>(`/api/v1/purchase/orders/${order.id}/arrived`, { addToMine })
        );
        if (!result?.ok) return;
        askingArrived = false;
        onChanged();
    }

    async function remove(): Promise<void> {
        const result = await removal.run(() => api.delete(`/api/v1/purchase/orders/${order.id}`));
        if (result?.ok) onChanged();
    }
</script>

<article
    class="flex flex-col gap-2 rounded border border-ink-200 bg-white p-3"
    data-test={dataTest}
    data-order-id={order.id}
>
    <p class="text-sm font-medium text-ink-900" data-test="{dataTest}-units">
        {t('purchase.orders.units', lang, { units })}
    </p>
    <p class="text-sm text-ink-700" data-test="{dataTest}-expected">
        {t('purchase.orders.expected', lang, { date: formatIsoDay(order.expectedOn, lang) })}
    </p>
    {#if order.note !== ''}
        <p class="text-sm break-words text-ink-700" data-test="{dataTest}-note">
            {t('purchase.orders.note', lang, { note: order.note })}
        </p>
    {/if}
    {#if late > 0}
        <p class="text-sm text-warn-800" data-test="{dataTest}-late">{tPlural('purchase.orders.late', late, lang)}</p>
    {/if}
    <div class="flex flex-wrap items-center gap-3">
        <ButtonWithHelp
            dataTest="{dataTest}-arrived"
            help={t('purchase.orders.arrived.help', lang)}
            helpLabel={t('purchase.orders.arrived', lang)}
            helpTestId="{dataTest}-arrived-help"
            onclick={() => {
                addToMine = false;
                askingArrived = true;
            }}
        >
            {t('purchase.orders.arrived', lang)}
        </ButtonWithHelp>
        <ButtonWithHelp
            variant="danger-outline"
            pending={removal.pending}
            dataTest="{dataTest}-delete"
            help={t('purchase.orders.delete.help', lang)}
            helpLabel={t('purchase.orders.delete', lang)}
            helpTestId="{dataTest}-delete-help"
            onclick={() => (askingDelete = true)}
        >
            {t('purchase.orders.delete', lang)}
        </ButtonWithHelp>
    </div>
    <FormAnswer saved={removal.saved} error={removal.error} dataTest="{dataTest}-delete-answer" />
</article>

<ModalWindow bind:open={askingArrived} title={t('purchase.arrived.title', lang)} dataTest="{dataTest}-arrived-window">
    <div class="flex flex-col gap-4">
        <p class="text-sm text-ink-600">{t('purchase.arrived.message', lang, { units })}</p>
        <Field
            layout="inline"
            label={t('purchase.arrived.addToMine', lang)}
            help={t('purchase.arrived.addToMine.help', lang)}
            for="{dataTest}-arrived-add"
            testId="{dataTest}-arrived-add"
        >
            <input
                id="{dataTest}-arrived-add"
                type="checkbox"
                bind:checked={addToMine}
                class="size-5 shrink-0"
                data-test="{dataTest}-arrived-add"
            />
        </Field>
    </div>
    {#snippet footer()}
        <WindowButtons>
            {#snippet above()}
                <FormAnswer error={arrival.error} dataTest="{dataTest}-arrived-answer" />
            {/snippet}
            <Button
                variant="secondary"
                dataTest="{dataTest}-arrived-window-cancel"
                onclick={() => (askingArrived = false)}
            >
                {t('app.common.cancel', lang)}
            </Button>
            <Button
                pending={arrival.pending}
                dataTest="{dataTest}-arrived-window-confirm"
                onclick={() => void arrive()}
            >
                {t('purchase.arrived.confirm', lang)}
            </Button>
        </WindowButtons>
    {/snippet}
</ModalWindow>

<ConfirmationModal
    bind:open={askingDelete}
    title={t('purchase.orders.deleteWindow.title', lang)}
    message={t('purchase.orders.deleteWindow.message', lang, { units })}
    confirmText={t('purchase.orders.deleteWindow.confirm', lang)}
    cancelText={t('app.common.cancel', lang)}
    dataTest="{dataTest}-delete-window"
    onConfirm={() => {
        void remove();
    }}
/>
