<script lang="ts" generics="TRow">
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
    import {
        productValuesCsvDelimiter,
        type IProductValuesFileConfig,
        type TProductValuesAnswer,
        type TProductValuesRefused
    } from './product-values-file';

    /**
     * A file of per-product values, closed on arrival: the quick way to give a value to many products at once. It is ONE
     * component for every such file — the cost prices on «Прибыль» and the purchase values on «Закупка» — and each file is told by its
     * `config`: its texts, the table it offers, how its lines are read and the call that saves them. The owner downloads the
     * table of every product (written in the browser, as .xlsx or .csv), fills it in their own spreadsheet program and loads it
     * back. The browser reads the file (`readSpreadsheetFile`), turns the filled lines into rows (`config.read`) and sends them in
     * one call (`config.save`); the wyo server finds each product by its barcodes, else by its article, saves every valid row and
     * answers each refused one with its line and the reason, which this section lists in full. The same file loaded again changes
     * nothing.
     */
    interface IProps {
        lang: TLocale;
        /** Today's day, `YYYY-MM-DD`: what counts today is written in the table, and the file is named by it. */
        today: string;
        /** Which file this is: its texts, its table, its reading and its saving call (`COST_PRICE_VALUES_FILE`, `PURCHASE_VALUES_FILE`). */
        config: IProductValuesFileConfig<TRow>;
        /** Told after a file was sent, so the page reads its products again. */
        onImported: () => void;
    }

    let { lang, today, config, onImported }: IProps = $props();

    let files = $state<File[]>([]);
    let loading = $state(false);
    let downloadError = $state<string | null>(null);
    let loadError = $state<string | null>(null);
    let answer = $state<TProductValuesAnswer | null>(null);

    const id = $derived(config.testId);
    const FORMATS = $derived([
        { format: 'xlsx' as const, label: t(config.downloadKeys.xlsx, lang) },
        { format: 'csv' as const, label: t(config.downloadKeys.csv, lang) }
    ]);

    async function download(format: TExportFormat): Promise<void> {
        downloadError = null;
        const made = await config.table(lang, today);
        if (!made.ok) {
            downloadError = t(made.messageKey, lang);
            return;
        }
        saveFile(
            await buildSpreadsheet(format, made.table.header, made.table.rows, config.fileName(today), {
                delimiter: productValuesCsvDelimiter(lang)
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
            const rows = config.read(read.header, read.rows, lang);
            if (!rows.ok) {
                loadError = t(rows.messageKey, lang);
                return;
            }
            const sent = await config.save(rows.rows);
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
    function whoOf(row: TProductValuesRefused): string {
        if (row.barcode) return t('files.productValues.refused.barcode', lang, { barcode: row.barcode });
        if (row.article) return t('files.productValues.refused.article', lang, { article: row.article });
        return '';
    }
</script>

<CollapsibleSection
    {lang}
    {id}
    title={t(config.titleKey, lang)}
    help={t(config.helpKey, lang)}
    headingLevel="h2"
    contentClass="flex flex-col gap-4 p-4"
>
    <Stack>
        <ol class="flex list-decimal flex-col gap-1 pl-5 text-sm text-ink-800" data-test="{id}-steps">
            {#each config.stepKeys as key (key)}
                <li>{t(key, lang)}</li>
            {/each}
        </ol>
        <FileFormatButtons formats={FORMATS} onChoose={(format) => void download(format)} dataTest="{id}-download" />
        {#if downloadError}
            <NoteBox tone="error" role="alert" dataTest="{id}-download-error">{downloadError}</NoteBox>
        {/if}
        <FilePicker {lang} accept=".xlsx,.csv,text/csv" bind:files testId="{id}-picker" />
        <div>
            <Button
                variant="primary"
                disabled={files.length === 0}
                pending={loading}
                onclick={load}
                dataTest="{id}-load"
            >
                {t('files.productValues.load', lang)}
            </Button>
        </div>
        {#if loadError}
            <NoteBox tone="error" role="alert" dataTest="{id}-load-error">{loadError}</NoteBox>
        {/if}
        {#if answer}
            <div class="flex flex-col gap-2" data-test="{id}-answer">
                <p class="text-sm text-ok-800" role="status" data-test="{id}-saved">
                    {t(config.savedKey, lang, { saved: answer.saved, changed: answer.changed })}
                </p>
                {#if answer.refused.length > 0}
                    <NoteBox tone="warning" dataTest="{id}-refused">
                        <p>{t('files.productValues.refused.title', lang, { count: answer.refused.length })}</p>
                        <ul class="mt-1 flex list-disc flex-col gap-1 pl-5">
                            {#each answer.refused as row (row.line)}
                                <li data-test="{id}-refused-line">
                                    {t('files.productValues.refused.line', lang, {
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
