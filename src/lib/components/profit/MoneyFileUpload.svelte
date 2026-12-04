<script lang="ts">
    import { untrack } from 'svelte';
    import { api, refusalParams, type TApiResult } from '$lib/api/api';
    import { refusalKey } from '$lib/api/refusal-key';
    import Button from '$lib/components/ui/Button.svelte';
    import ButtonWithHelp from '$lib/components/ui/ButtonWithHelp.svelte';
    import Field from '$lib/components/ui/Field.svelte';
    import FilePicker from '$lib/components/ui/FilePicker.svelte';
    import HelpTooltip from '$lib/components/ui/HelpTooltip.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import SelectBox from '$lib/components/ui/SelectBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { fileBase64 } from '$lib/files/file-base64';
    import { formatCount } from '$lib/i18n/format-number';
    import { formatIsoDayNumeric } from '$lib/i18n/format-date';
    import { hasMessage, t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import { accountRefusalLookup } from '$lib/marketplaces/refusals';
    import ControlTotalMark from './ControlTotalMark.svelte';
    import { rublesText } from './profit-words';
    import type { IReportAccount, TMoneyFileLoaded } from './types';
    import UnmatchedOrders from './UnmatchedOrders.svelte';

    /**
     * The button «Загрузить финансовый отчёт»: the owner chooses the financial reports downloaded from a marketplace's cabinet
     * (.xlsx, several at once; the marketplace gives its money only in such a file) and wyo sends them to the account's marketplace
     * adapter one file at a time (`POST /api/v1/accounts/{id}/money/file`), each file ALONE and the next only after the answer,
     * so a refused file never hides the ones around it. Every file is answered under its own name: loaded, with its number and
     * date, how many orders it holds, the sum paid and whether that sum agrees with wyo's own (`ControlTotalMark`), the kinds of
     * rows wyo does not know, the orders it could not match to a sale (`UnmatchedOrders`) — or the words of the refusal, from the
     * marketplace's own texts first. The component names no marketplace: it is given the accounts a report may be loaded into
     * (with more than one it asks «В аккаунт», with one it asks nothing), and the marketplace's own words of where to find the
     * report (`marketplace.<code>.profit.where`, the link «Где взять отчёт») come from the chosen account's code. `onLoaded` tells
     * the page that a report was loaded, so it reads its numbers again.
     */
    interface IProps {
        lang: TLocale;
        /** The accounts a report may be loaded into; none draws nothing. */
        accounts: readonly IReportAccount[];
        /** Called once after a run in which at least one report was loaded. */
        onLoaded: () => void;
        /**
         * The block is `<dataTest>`; its chooser `-picker` (with `-picker-list`), «В аккаунт» `-account`, the button `-load` and its
         * «?» `-load-help`, «Где взять отчёт» `-where` and its words `-where-text`; each file's answer `-answer-<n>` with its name
         * `-name`, its words `-text`, the mark `-mark`, the unknown kinds `-unknown`, the unmatched orders `-unmatched` or its
         * refusal `-refusal`.
         */
        dataTest?: string;
    }

    interface IAnswer {
        name: string;
        marketplace: string;
        result: TApiResult<TMoneyFileLoaded>;
    }

    let { lang, accounts, onLoaded, dataTest = 'money-file' }: IProps = $props();

    const uid = $props.id();
    let files = $state<File[]>([]);
    let choice = $state(untrack(() => String(accounts[0]?.id ?? '')));
    let loading = $state(false);
    let answers = $state<IAnswer[]>([]);
    let whereOpen = $state(false);

    const account = $derived(accounts.find((candidate) => String(candidate.id) === choice) ?? accounts[0]);
    // The list of accounts the page gives may change under the box (an account removed): the choice then goes back to the first.
    $effect(() => {
        if (account && String(account.id) !== choice) choice = String(account.id);
    });
    const whereKey = $derived(account ? `marketplace.${account.marketplace}.profit.where` : '');

    async function load(): Promise<void> {
        if (!account || files.length === 0 || loading) return;
        const target = account;
        const chosen = files;
        loading = true;
        answers = [];
        let any = false;
        try {
            for (const file of chosen) {
                const result = await api.post<TMoneyFileLoaded>(`/api/v1/accounts/${target.id}/money/file`, {
                    name: file.name,
                    content: await fileBase64(file)
                });
                answers = [...answers, { name: file.name, marketplace: target.marketplace, result }];
                any ||= result.ok;
            }
        } finally {
            loading = false;
            files = [];
        }
        if (any) onLoaded();
    }

    /** «Отчёт № 001 от 11.09.2024 загружен: 6 786 заказов, перечислено 48 216 003,75 ₽». */
    function loadedText(answer: TMoneyFileLoaded): string {
        const document = answer.document;
        return tPlural('profit.file.loaded', answer.orders, lang, {
            title: document.title ?? document.number,
            issued: formatIsoDayNumeric(document.issued ?? document.to, lang),
            count: formatCount(answer.orders, lang),
            sum: rublesText(document.control ?? document.total, lang)
        });
    }
</script>

{#if account}
    <Stack {dataTest}>
        {#if accounts.length > 1}
            <Field
                label={t('profit.file.account', lang)}
                help={t('profit.file.account.help', lang)}
                for="{dataTest}-{uid}-account"
            >
                <SelectBox
                    id="{dataTest}-{uid}-account"
                    bind:value={choice}
                    options={accounts.map((candidate) => ({ value: String(candidate.id), label: candidate.name }))}
                    disabled={loading}
                    dataTest="{dataTest}-account"
                />
            </Field>
        {/if}
        <FilePicker {lang} accept=".xlsx" multiple bind:files disabled={loading} testId="{dataTest}-picker" />
        <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
            <ButtonWithHelp
                variant="primary"
                disabled={files.length === 0}
                pending={loading}
                onclick={load}
                dataTest="{dataTest}-load"
                help={t('profit.file.upload.help', lang)}
                helpLabel={t('profit.file.upload', lang)}
                helpTestId="{dataTest}-load-help"
            >
                {t('profit.file.upload', lang)}
            </ButtonWithHelp>
            {#if hasMessage(whereKey, lang)}
                <Button variant="link" onclick={() => (whereOpen = !whereOpen)} dataTest="{dataTest}-where">
                    {t('profit.file.where', lang)}
                </Button>
            {/if}
        </div>
        {#if whereOpen && hasMessage(whereKey, lang)}
            <NoteBox tone="info" dataTest="{dataTest}-where-text">{t(whereKey, lang)}</NoteBox>
        {/if}
        {#if answers.length > 0}
            <ul class="flex flex-col gap-3" data-test="{dataTest}-answers">
                {#each answers as answer, index (index)}
                    {@const own = `${dataTest}-answer-${index}`}
                    <li class="flex flex-col gap-2" data-test={own}>
                        <p class="text-xs break-words text-ink-600" data-test="{own}-name">{answer.name}</p>
                        {#if answer.result.ok}
                            {@const done = answer.result.data}
                            <NoteBox tone="success">
                                <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                                    <span data-test="{own}-text">{loadedText(done)}</span>
                                    <ControlTotalMark
                                        {lang}
                                        mark={done.document.mark}
                                        marketplace={answer.marketplace}
                                        dataTest="{own}-mark"
                                    />
                                </span>
                            </NoteBox>
                            {#if done.unknown.length > 0}
                                {@const unknownParams = {
                                    marketplace: marketplaceName(answer.marketplace, lang),
                                    words: done.unknown.join(', '),
                                    group: t('profit.chargeGroup.other.name', lang)
                                }}
                                <NoteBox tone="info" dataTest="{own}-unknown">
                                    <span class="flex flex-wrap items-center gap-1">
                                        {t('profit.file.unknown', lang, unknownParams)}
                                        <HelpTooltip
                                            tooltip={t('profit.file.unknown.help', lang, unknownParams)}
                                            ariaLabel={t('profit.file.unknown', lang, unknownParams)}
                                            testId="{own}-unknown-help"
                                        />
                                    </span>
                                </NoteBox>
                            {/if}
                            <UnmatchedOrders {lang} orders={done.document.unmatched ?? []} dataTest="{own}-unmatched" />
                        {:else}
                            <NoteBox tone="error" role="alert" dataTest="{own}-refusal">
                                {t(
                                    refusalKey(answer.result.refusal.code, accountRefusalLookup(answer.marketplace)),
                                    lang,
                                    refusalParams(answer.result.refusal)
                                )}
                            </NoteBox>
                        {/if}
                    </li>
                {/each}
            </ul>
        {/if}
    </Stack>
{/if}
