<script lang="ts">
    import { api } from '$lib/api/api';
    import Button from '$lib/components/ui/Button.svelte';
    import CollapsibleSection from '$lib/components/ui/CollapsibleSection.svelte';
    import ConfirmationModal from '$lib/components/ui/ConfirmationModal.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import EmptyState from '$lib/components/ui/EmptyState.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { ApiAction } from '$lib/forms/api-action.svelte';
    import { formatDateTime, formatIsoDay, formatIsoDayNumeric } from '$lib/i18n/format-date';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import { accountRefusalLookup } from '$lib/marketplaces/refusals';
    import ControlTotalMark from './ControlTotalMark.svelte';
    import MoneyAmount from './MoneyAmount.svelte';
    import type { TControlMark, TMoneyAccountDocuments, TMoneyDocumentList, TMoneyDocumentRow } from './types';
    import UnmatchedOrders from './UnmatchedOrders.svelte';

    /**
     * The section «Отчёты маркетплейса» of «По маркетплейсам», closed on arrival: the money documents the wyo server has read from
     * each account's marketplace. For every account it lists the documents (a weekly report, the accruals of a day, a report of
     * the cost of services — each with its number, the days it covers, the time it was read, the total the marketplace itself gives
     * for it, the sum wyo counted and the mark that sets the two side by side, `ControlTotalMark`) and the periods the marketplace's
     * balance covers (a month, with how many of its days were read). A document whose days lie inside a listed period is counted in
     * that period's row and not listed again, so the accruals of each day stand as their month with its balance; a document outside
     * every listed period is listed. An account with no document in the period says so, and with no
     * account holding one the section says so; while the list has not come (`list` is `null`) it says it is loading.
     */
    interface IProps {
        lang: TLocale;
        /** The answer of `GET /api/v1/money/documents`; `null` while it has not come. */
        list: TMoneyDocumentList | null;
        /** The ids of the accounts whose money comes in a file the owner loads: their «no document» says to load one. */
        fileAccounts?: readonly number[];
        /** Called after a loaded report was removed, so the page reads its numbers again. */
        onChanged?: () => void;
        /**
         * The section is `<dataTest>`; an account `<dataTest>-<id>` (its name `-name`, its documents `-documents`, its periods
         * `-periods`, its loaded reports `-files` with the title `-files-title`, the orders without a sale `-files-unmatched`,
         * «no document» `-none`); «Удалить» is `<dataTest>-<id>-files-remove`, its window `<dataTest>-remove-window` and the
         * refusal under the section `<dataTest>-remove-error`.
         */
        dataTest?: string;
    }

    let { lang, list, fileAccounts = [], onChanged, dataTest = 'profit-documents' }: IProps = $props();

    const action = new ApiAction();
    let asking = $state(false);
    let target = $state<{ accountId: number; marketplace: string; document: TMoneyDocumentRow } | null>(null);

    async function remove(): Promise<void> {
        const chosen = target;
        if (!chosen) return;
        const result = await action.run(
            () =>
                api.delete(
                    `/api/v1/accounts/${chosen.accountId}/money/documents/${encodeURIComponent(chosen.document.number)}`
                ),
            undefined,
            accountRefusalLookup(chosen.marketplace)
        );
        if (result?.ok) onChanged?.();
    }

    const reportTitle = (document: TMoneyDocumentRow) => ({
        title: document.title ?? document.number,
        issued: formatIsoDayNumeric(document.issued ?? document.to, lang)
    });

    interface IRow extends IDataListRow {
        control: number | undefined;
        total: number;
        mark: TControlMark;
    }

    const column = (
        key: string,
        labelKey: string,
        extra: Partial<IDataListColumn<IRow>> = {}
    ): IDataListColumn<IRow> => ({
        key,
        labelKey,
        helpKey: `${labelKey}.help`,
        ...extra
    });
    const DOCUMENT_COLUMNS: IDataListColumn<IRow>[] = [
        column('number', 'profit.documents.column.number', { emphasis: 'primary' }),
        column('span', 'profit.documents.column.span', { emphasis: 'secondary' }),
        column('readAt', 'profit.documents.column.readAt'),
        column('control', 'profit.documents.column.control', { align: 'end', custom: true }),
        column('total', 'profit.documents.column.total', { align: 'end', custom: true }),
        column('mark', 'profit.documents.column.mark', { custom: true })
    ];
    const FILE_COLUMNS: IDataListColumn<IRow>[] = [
        column('report', 'profit.documents.file.column.report', { emphasis: 'primary' }),
        column('contract', 'profit.documents.file.column.contract', { emphasis: 'secondary' }),
        column('paid', 'profit.documents.file.column.paid'),
        column('control', 'profit.documents.file.column.control', { align: 'end', custom: true }),
        column('total', 'profit.documents.column.total', { align: 'end', custom: true }),
        column('mark', 'profit.documents.column.mark', { custom: true }),
        column('loadedAt', 'profit.documents.file.column.loadedAt')
    ];
    const PERIOD_COLUMNS: IDataListColumn<IRow>[] = [
        column('span', 'profit.documents.column.period', { emphasis: 'primary' }),
        column('days', 'profit.documents.column.days', { align: 'end' }),
        column('readAt', 'profit.documents.column.readAt'),
        column('control', 'profit.documents.column.balance', { align: 'end', custom: true }),
        column('total', 'profit.documents.column.total', { align: 'end', custom: true }),
        column('mark', 'profit.documents.column.mark', { custom: true })
    ];

    const spanOf = (from: string, to: string) => `${formatIsoDay(from, lang)} — ${formatIsoDay(to, lang)}`;

    const insideAPeriod = (document: TMoneyDocumentRow, account: TMoneyAccountDocuments) =>
        account.periods.some((period) => period.from <= document.from && document.to <= period.to);
    const isFile = (document: TMoneyDocumentRow) => document.source === 'file';
    const fileRows = (account: TMoneyAccountDocuments): IRow[] =>
        account.documents.filter(isFile).map((document) => ({
            id: document.number,
            control: document.control,
            total: document.total,
            mark: document.mark,
            cells: {
                report: t('profit.documents.file.report', lang, reportTitle(document)),
                contract: document.contract ?? '',
                paid: formatIsoDayNumeric(document.to, lang),
                loadedAt: formatDateTime(document.readAt, lang)
            }
        }));
    const documentRows = (account: TMoneyAccountDocuments): IRow[] =>
        account.documents
            .filter((document) => !isFile(document) && !insideAPeriod(document, account))
            .map((document) => ({
                id: document.number,
                control: document.control,
                total: document.total,
                mark: document.mark,
                cells: {
                    number: document.number,
                    span: spanOf(document.from, document.to),
                    readAt: formatDateTime(document.readAt, lang)
                }
            }));
    const periodRows = (account: TMoneyAccountDocuments): IRow[] =>
        account.periods.map((period) => ({
            id: period.from,
            control: period.control,
            total: period.total,
            mark: period.mark,
            cells: {
                span: spanOf(period.from, period.to),
                days: formatCount(period.documents, lang),
                readAt: formatDateTime(period.readAt, lang)
            }
        }));
</script>

<CollapsibleSection
    {lang}
    id={dataTest}
    title={t('profit.documents.title', lang)}
    help={t('profit.documents.help', lang)}
>
    {#if list === null}
        <p class="text-sm text-ink-600" data-test="{dataTest}-loading">{t('profit.documents.loading', lang)}</p>
    {:else if list.accounts.length === 0}
        <EmptyState message={t('profit.documents.empty', lang)} dataTest="{dataTest}-empty" />
    {:else}
        <Stack>
            {#each list.accounts as account (account.accountId)}
                {@const own = `${dataTest}-${account.accountId}`}
                {@const listed = documentRows(account)}
                {@const files = account.documents.filter(isFile)}
                <Stack dataTest={own}>
                    <h3 class="text-base font-medium break-words text-ink-900" data-test="{own}-name">
                        {marketplaceName(account.marketplace, lang)} · {account.accountName}
                    </h3>
                    {#if account.documents.length === 0 && account.periods.length === 0}
                        <NoteBox tone="info" dataTest="{own}-none">
                            {t(
                                fileAccounts.includes(account.accountId)
                                    ? 'profit.documents.noneFile'
                                    : 'profit.documents.none',
                                lang,
                                { account: account.accountName }
                            )}
                        </NoteBox>
                    {/if}
                    {#if listed.length > 0}
                        {@render amounts(listed, DOCUMENT_COLUMNS, `${own}-documents`, account.marketplace)}
                    {/if}
                    {#if account.periods.length > 0}
                        {@render amounts(periodRows(account), PERIOD_COLUMNS, `${own}-periods`, account.marketplace)}
                    {/if}
                    {#if files.length > 0}
                        <HeadingWithHelp
                            text={t('profit.documents.file.title', lang)}
                            help={t('profit.documents.file.title.help', lang)}
                            level="h4"
                            look="label"
                            testId="{own}-files-help"
                            headingTestId="{own}-files-title"
                        />
                        {@render amounts(fileRows(account), FILE_COLUMNS, `${own}-files`, account.marketplace, account)}
                        {#each files.filter((document) => (document.unmatched ?? []).length > 0) as document (document.number)}
                            <div class="flex flex-col gap-1" data-test="{own}-files-unmatched">
                                <p class="text-xs text-ink-600">
                                    {t('profit.documents.file.report', lang, reportTitle(document))}
                                </p>
                                <UnmatchedOrders
                                    {lang}
                                    orders={document.unmatched ?? []}
                                    dataTest="{own}-files-unmatched-orders"
                                />
                            </div>
                        {/each}
                    {/if}
                </Stack>
            {/each}
        </Stack>
    {/if}
    {#if action.error}
        <NoteBox tone="error" role="alert" dataTest="{dataTest}-remove-error">{action.error}</NoteBox>
    {/if}
</CollapsibleSection>

<ConfirmationModal
    bind:open={asking}
    title={target ? t('profit.documents.remove.title', lang, reportTitle(target.document)) : ''}
    message={t('profit.documents.remove.message', lang)}
    confirmText={t('profit.documents.remove.confirm', lang)}
    cancelText={t('app.common.cancel', lang)}
    dataTest="{dataTest}-remove-window"
    onConfirm={() => {
        void remove();
    }}
/>

{#snippet amounts(
    rows: IRow[],
    columns: IDataListColumn<IRow>[],
    testId: string,
    code: string,
    removable?: TMoneyAccountDocuments
)}
    <DataList {lang} {columns} {rows} legend cellTestIds dataTest={testId}>
        {#snippet cell(row: IRow, col: IDataListColumn<IRow>)}
            {#if col.key === 'mark'}
                <ControlTotalMark {lang} mark={row.mark} marketplace={code} dataTest="{testId}-mark-badge" />
            {:else}
                <MoneyAmount
                    amount={col.key === 'total' ? row.total : row.control}
                    {lang}
                    testid="{testId}-{col.key}-amount"
                />
            {/if}
        {/snippet}
        {#snippet rowAction(row: IRow)}
            {@const document = removable?.documents.find((candidate) => candidate.number === row.id)}
            {#if removable && document}
                <Button
                    variant="danger-outline"
                    ariaLabel={t('profit.documents.remove.label', lang, reportTitle(document))}
                    onclick={() => {
                        action.error = null;
                        target = { accountId: removable.accountId, marketplace: removable.marketplace, document };
                        asking = true;
                    }}
                    dataTest="{testId}-remove"
                >
                    {t('profit.documents.remove', lang)}
                </Button>
            {/if}
        {/snippet}
    </DataList>
{/snippet}
