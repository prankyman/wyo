<script lang="ts">
    import { api, type TApiResult } from '$lib/api/api';
    import { productValuesCsvDelimiter } from '$lib/components/files/product-values-file';
    import ButtonWithHelp from '$lib/components/ui/ButtonWithHelp.svelte';
    import ConfirmationModal from '$lib/components/ui/ConfirmationModal.svelte';
    import FileFormatButtons from '$lib/components/ui/FileFormatButtons.svelte';
    import FormAnswer from '$lib/components/ui/FormAnswer.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { buildSpreadsheet, saveFile, type TExportFormat } from '$lib/files/spreadsheet';
    import { ApiAction } from '$lib/forms/api-action.svelte';
    import { t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import { apiListPath } from '$lib/lists/list-address';
    import {
        PURCHASE_LIST_EXACT_COLUMNS,
        purchaseListFileName,
        purchaseListTable,
        purchaseOrderEntries
    } from './purchase-list-file';
    import type { TPurchaseList } from './types';

    /**
     * «Список закупки»: the products with something to buy, as a file the owner can send to a supplier (CSV or Excel, written in
     * the browser, grouped by supplier), and «Отметить всё как заказанное», which records an entry of «Заказано у поставщика» for
     * each of those products at once, so wyo does not advise the same purchase again. Both work on every row the list holds for
     * the supplier, state and search the page shows — not on one page of it — so the list is asked for again, without a page.
     * wyo sends nothing to a supplier. Both ask the wyo server for the rows when pressed; a refusal, or a list with nothing to
     * buy, is said under the buttons and no file is written and nothing is recorded.
     */
    interface IProps {
        lang: TLocale;
        /** Today's day, `YYYY-MM-DD`: names the file and starts the expected day of a recorded entry. */
        today: string;
        /** The page's filters: the state, the supplier and the search, each empty when not chosen. */
        filter: { state: string; supplier: string; q: string };
        /** Told after the entries were recorded, so the page reads its products again. */
        onMarked: () => void;
        /** The block is `<dataTest>`; the downloads `<dataTest>-download-<format>`, «Отметить всё как заказанное» `<dataTest>-mark-all`. */
        dataTest?: string;
    }

    let { lang, today, filter, onMarked, dataTest = 'purchase-list' }: IProps = $props();

    const action = new ApiAction();
    let asking = $state(false);
    let done = $state<string | null>(null);

    const NOTHING = 'purchase_list_nothing';
    const FAMILY = (code: string) => (code === NOTHING ? 'purchase.list.nothing' : null);

    const listPath = $derived(
        apiListPath('/api/v1/purchase', { state: filter.state, supplier: filter.supplier, q: filter.q })
    );

    /** Every row the list holds for the page's filters, or the wyo server's refusal. */
    const fetchAll = (): Promise<TApiResult<TPurchaseList>> => api.get<TPurchaseList>(listPath);

    const nothing = (): TApiResult<never> => ({ ok: false, status: 0, refusal: { code: NOTHING } });

    async function download(format: TExportFormat): Promise<void> {
        done = null;
        await action.run(
            async () => {
                const listed = await fetchAll();
                if (!listed.ok) return listed;
                const table = purchaseListTable(listed.data.products, lang, today);
                if (table.rows.length === 0) return nothing();
                saveFile(
                    await buildSpreadsheet(format, table.header, table.rows, purchaseListFileName(today), {
                        delimiter: productValuesCsvDelimiter(lang),
                        exactColumns: PURCHASE_LIST_EXACT_COLUMNS
                    })
                );
                return listed;
            },
            undefined,
            FAMILY
        );
    }

    async function markAll(): Promise<void> {
        done = null;
        const result = await action.run(
            async () => {
                const listed = await fetchAll();
                if (!listed.ok) return listed;
                const entries = purchaseOrderEntries(listed.data.products, today, lang);
                if (entries.length === 0) return nothing();
                return api.post<{ added: number }>('/api/v1/purchase/orders', { entries });
            },
            undefined,
            FAMILY
        );
        if (!result?.ok) return;
        done = tPlural('purchase.list.markAll.done', result.data.added, lang);
        onMarked();
    }
</script>

<Stack>
    <HeadingWithHelp
        text={t('purchase.list.title', lang)}
        help={t('purchase.list.help', lang)}
        testId="{dataTest}-help"
        headingTestId="{dataTest}-title"
        level="h2"
    />
    <div class="flex flex-wrap items-center gap-3" data-test={dataTest}>
        <FileFormatButtons
            formats={[
                { format: 'xlsx', label: t('purchase.list.download.xlsx', lang) },
                { format: 'csv', label: t('purchase.list.download.csv', lang) }
            ]}
            onChoose={(format) => void download(format)}
            dataTest="{dataTest}-download"
        />
        <ButtonWithHelp
            variant="secondary"
            pending={action.pending}
            dataTest="{dataTest}-mark-all"
            help={t('purchase.list.markAll.help', lang)}
            helpLabel={t('purchase.list.markAll', lang)}
            helpTestId="{dataTest}-mark-all-help"
            onclick={() => (asking = true)}
        >
            {t('purchase.list.markAll', lang)}
        </ButtonWithHelp>
    </div>
    <FormAnswer saved={done} error={action.error} dataTest="{dataTest}-answer" />
</Stack>

<ConfirmationModal
    bind:open={asking}
    title={t('purchase.list.markAll.title', lang)}
    message={t('purchase.list.markAll.message', lang)}
    confirmText={t('purchase.list.markAll.confirm', lang)}
    cancelText={t('app.common.cancel', lang)}
    dataTest="{dataTest}-mark-all-window"
    onConfirm={() => {
        void markAll();
    }}
/>
