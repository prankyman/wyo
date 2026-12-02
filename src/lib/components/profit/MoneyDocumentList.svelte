<script lang="ts">
    import CollapsibleSection from '$lib/components/ui/CollapsibleSection.svelte';
    import DataList from '$lib/components/ui/DataList.svelte';
    import EmptyState from '$lib/components/ui/EmptyState.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import type { IDataListColumn, IDataListRow } from '$lib/components/ui/types';
    import { formatIsoDay } from '$lib/i18n/format-date';
    import { formatDateTime } from '$lib/i18n/format-date';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import ControlTotalMark from './ControlTotalMark.svelte';
    import MoneyAmount from './MoneyAmount.svelte';
    import type { TControlMark, TMoneyAccountDocuments, TMoneyDocumentList, TMoneyDocumentRow } from './types';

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
        /** The section is `<dataTest>`; an account `<dataTest>-<id>` (its name `-name`, its documents `-documents`, its periods `-periods`, «no document» `-none`). */
        dataTest?: string;
    }

    let { lang, list, dataTest = 'profit-documents' }: IProps = $props();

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
    const documentRows = (account: TMoneyAccountDocuments): IRow[] =>
        account.documents
            .filter((document) => !insideAPeriod(document, account))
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
                <Stack dataTest={own}>
                    <h3 class="text-base font-medium break-words text-ink-900" data-test="{own}-name">
                        {marketplaceName(account.marketplace, lang)} · {account.accountName}
                    </h3>
                    {#if account.documents.length === 0 && account.periods.length === 0}
                        <NoteBox tone="info" dataTest="{own}-none">
                            {t('profit.documents.none', lang, { account: account.accountName })}
                        </NoteBox>
                    {/if}
                    {#if listed.length > 0}
                        {@render amounts(listed, DOCUMENT_COLUMNS, `${own}-documents`, account.marketplace)}
                    {/if}
                    {#if account.periods.length > 0}
                        {@render amounts(periodRows(account), PERIOD_COLUMNS, `${own}-periods`, account.marketplace)}
                    {/if}
                </Stack>
            {/each}
        </Stack>
    {/if}
</CollapsibleSection>

{#snippet amounts(rows: IRow[], columns: IDataListColumn<IRow>[], testId: string, code: string)}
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
    </DataList>
{/snippet}
