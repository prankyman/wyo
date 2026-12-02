<script lang="ts">
    import { api } from '$lib/api/api';
    import { refusalKey } from '$lib/api/refusal-key';
    import Button from '$lib/components/ui/Button.svelte';
    import CollapsibleSection from '$lib/components/ui/CollapsibleSection.svelte';
    import FileFormatButtons from '$lib/components/ui/FileFormatButtons.svelte';
    import FilePicker from '$lib/components/ui/FilePicker.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { buildSpreadsheet, saveFile, type TExportFormat } from '$lib/files/spreadsheet';
    import { readSpreadsheetFile } from '$lib/files/spreadsheet-read';
    import { hasMessage, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { costPriceCsvDelimiter, costPriceFileName, costPriceTable, readCostPriceFile } from './cost-price-file';
    import type { TCostPriceImportAnswer, TCostPriceList } from './types';

    /**
     * «Себестоимость из файла», closed on arrival: the quick way to give the cost price of many products at once. The owner
     * downloads the table of every product (written in the browser, as .xlsx or .csv), fills two columns, «Себестоимость, ₽» and
     * «Действует с», in their own spreadsheet program, and loads the file back. The browser reads the file (`readSpreadsheetFile`),
     * turns each filled line into a row (`readCostPriceFile`) and sends them in one call (`POST /api/v1/cost-prices/import`); the
     * wyo server finds each product by its barcodes, else by its article, saves every valid row and answers each refused one with its
     * line and the reason, which this section lists in full. The same file loaded again changes nothing.
     */
    interface IProps {
        lang: TLocale;
        /** Today's day, `YYYY-MM-DD`: the price that counts today is written in the table, and the file is named by it. */
        today: string;
        /** Told after a file was sent, so the page reads its products again. */
        onImported: () => void;
    }

    let { lang, today, onImported }: IProps = $props();

    let files = $state<File[]>([]);
    let loading = $state(false);
    let downloadError = $state<string | null>(null);
    let loadError = $state<string | null>(null);
    let answer = $state<TCostPriceImportAnswer | null>(null);

    const FORMATS = $derived([
        { format: 'xlsx' as const, label: t('costPrice.file.download.xlsx', lang) },
        { format: 'csv' as const, label: t('costPrice.file.download.csv', lang) }
    ]);

    async function download(format: TExportFormat): Promise<void> {
        downloadError = null;
        const list = await api.get<TCostPriceList>('/api/v1/cost-prices');
        if (!list.ok) {
            downloadError = t(refusalKey(list.refusal.code), lang);
            return;
        }
        const table = costPriceTable(list.data.products, lang, today);
        saveFile(
            await buildSpreadsheet(format, table.header, table.rows, costPriceFileName(today), {
                delimiter: costPriceCsvDelimiter(lang)
            })
        );
    }

    async function load(): Promise<void> {
        const file = files[0];
        if (!file) return;
        loading = true;
        loadError = null;
        answer = null;
        try {
            const read = await readSpreadsheetFile(file);
            if (!read.ok) {
                loadError = t(read.messageKey, lang);
                return;
            }
            const rows = readCostPriceFile(read.header, read.rows, lang);
            if (!rows.ok) {
                loadError = t(rows.messageKey, lang);
                return;
            }
            const sent = await api.post<TCostPriceImportAnswer>('/api/v1/cost-prices/import', { rows: rows.rows });
            if (!sent.ok) {
                loadError = t(refusalKey(sent.refusal.code), lang);
                return;
            }
            answer = sent.data;
            files = [];
            onImported();
        } finally {
            loading = false;
        }
    }

    /** The product a refused line names, in the owner's own words: its barcode, else its article. */
    function whoOf(row: TCostPriceImportAnswer['refused'][number]): string {
        if (row.barcode) return t('costPrice.file.refused.barcode', lang, { barcode: row.barcode });
        if (row.article) return t('costPrice.file.refused.article', lang, { article: row.article });
        return '';
    }
</script>

<CollapsibleSection
    {lang}
    id="cost-file"
    title={t('costPrice.file.title', lang)}
    help={t('costPrice.file.help', lang)}
    headingLevel="h2"
    contentClass="flex flex-col gap-4 p-4"
>
    <Stack>
        <ol class="flex list-decimal flex-col gap-1 pl-5 text-sm text-ink-800" data-test="cost-file-steps">
            <li>{t('costPrice.file.step.download', lang)}</li>
            <li>{t('costPrice.file.step.fill', lang)}</li>
            <li>{t('costPrice.file.step.load', lang)}</li>
        </ol>
        <FileFormatButtons
            formats={FORMATS}
            onChoose={(format) => void download(format)}
            dataTest="cost-file-download"
        />
        {#if downloadError}
            <NoteBox tone="error" role="alert" dataTest="cost-file-download-error">{downloadError}</NoteBox>
        {/if}
        <FilePicker {lang} accept=".xlsx,.csv,text/csv" bind:files testId="cost-file-picker" />
        <div>
            <Button
                variant="primary"
                disabled={files.length === 0}
                pending={loading}
                onclick={load}
                dataTest="cost-file-load"
            >
                {t('costPrice.file.load', lang)}
            </Button>
        </div>
        {#if loadError}
            <NoteBox tone="error" role="alert" dataTest="cost-file-load-error">{loadError}</NoteBox>
        {/if}
        {#if answer}
            <div class="flex flex-col gap-2" data-test="cost-file-answer">
                <p class="text-sm text-ok-800" role="status" data-test="cost-file-saved">
                    {t('costPrice.file.saved', lang, { saved: answer.saved, changed: answer.changed })}
                </p>
                {#if answer.refused.length > 0}
                    <NoteBox tone="warning" dataTest="cost-file-refused">
                        <p>{t('costPrice.file.refused.title', lang, { count: answer.refused.length })}</p>
                        <ul class="mt-1 flex list-disc flex-col gap-1 pl-5">
                            {#each answer.refused as row (row.line)}
                                <li data-test="cost-file-refused-line">
                                    {t('costPrice.file.refused.line', lang, {
                                        line: row.line,
                                        who: whoOf(row),
                                        reason: hasMessage(row.code, lang)
                                            ? t(row.code, lang)
                                            : t('errors.unknown', lang)
                                    })}
                                </li>
                            {/each}
                        </ul>
                    </NoteBox>
                {/if}
            </div>
        {/if}
    </Stack>
</CollapsibleSection>
