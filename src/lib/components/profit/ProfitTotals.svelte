<script lang="ts">
    import { marketplaceName } from '$lib/marketplaces/marketplace-name';
    import MarketplaceMark from '$lib/components/marketplaces/MarketplaceMark.svelte';
    import CollapsibleSection from '$lib/components/ui/CollapsibleSection.svelte';
    import FactList from '$lib/components/ui/FactList.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import { hasMessage, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import MoneyFileUpload from './MoneyFileUpload.svelte';
    import ProfitCoverage from './ProfitCoverage.svelte';
    import ProfitFacts from './ProfitFacts.svelte';
    import ProfitNotCounted from './ProfitNotCounted.svelte';
    import { profitCountedKey } from './profit-words';
    import { totalsFacts } from './totals-facts';
    import type { IReportAccount, TChargeName, TProfitTotals, TTaxBase } from './types';

    /**
     * One card of the tab «По маркетплейсам»: the numbers of one marketplace for the period — or, without `marketplace`, of the
     * whole business — each with its «?»: units sold and returned (and refused before receipt, when there are any), the revenue, what
     * the marketplace kept in its own words, the payout, the cost price of what was sold, profit, the tax's share and profit after
     * tax. A profit that wyo does not count is not drawn: the reason stands in its place (`ProfitNotCounted`), with the link to the
     * products that fix it. «Предварительно» with its «?» marks a card whose amounts a marketplace may still change, «Окончательно» one whose amounts come from the
     * marketplace's financial reports and no longer change, «Частично предварительно» one with both, and «Что учтено»
     * says, in each marketplace's own words, what its quick reading holds and what it leaves out — so the owner sees why a
     * preliminary profit is larger than the final one.
     *
     * A marketplace whose money comes only in a financial report the owner loads (`reportAccounts`: the accounts of this card that
     * do, which the page decides from the wyo server's readings and never from the marketplace's name) also has: «Посчитано по N
     * продажам из M …» when the profit is counted for part of its sales (`ProfitCoverage`), the button «Загрузить финансовый отчёт»
     * (`MoneyFileUpload`), the marketplace's note about returns, and the closed steps «Как получить точную прибыль …» — all in the
     * marketplace's own texts (`marketplace.<code>.profit.*`). The business's card, which has no button of its own, says in its
     * reason which marketplaces' cards hold it (`reportFrom`).
     */
    interface IProps {
        lang: TLocale;
        /** The adapter's code; without it the card is the whole business. */
        marketplace?: string;
        /** The colour mark of the marketplace (`Marketplace.mark`). */
        mark?: string;
        totals: TProfitTotals;
        /** The rate of the tax in hundredths of a percent; 0 is no tax. */
        taxRate: number;
        taxBase: TTaxBase;
        /** The marketplaces' own names of the kinds of charge they number. */
        chargeNames?: readonly TChargeName[];
        /** The marketplaces whose «Что учтено» is listed (and whose own texts word the charges): the card's own, or all of them for the business. */
        countedBy: string[];
        /** Where the products sold without a cost price are listed. */
        productsHref?: string;
        /** A marketplace's card: the accounts whose money comes in a file the owner loads, which a report may be loaded into. */
        reportAccounts?: readonly IReportAccount[];
        /** The business's card: the codes of the marketplaces whose cards hold the button that loads a report. */
        reportFrom?: readonly string[];
        /** Told after a report was loaded, so the page reads its numbers again. */
        onLoaded?: () => void;
        /**
         * The card is `<dataTest>`, its name `-name`, its numbers `-facts-<number>`, «Предварительно» `-preliminary`, «Что учтено» `-counted`, the coverage line `-coverage`, the button `-upload`, the returns note `-returns`, the steps `-howto`. */
        dataTest?: string;
    }

    let {
        lang,
        marketplace,
        mark,
        totals,
        taxRate,
        chargeNames = [],
        countedBy,
        productsHref,
        reportAccounts = [],
        reportFrom = [],
        onLoaded = () => {},
        dataTest = 'profit-totals'
    }: IProps = $props();

    /** The marketplaces whose texts word a charge: the card's own, or every one the business holds. */
    const wordedBy = $derived(marketplace === undefined ? countedBy : [marketplace]);
    const countedItems = $derived(
        countedBy
            .filter((code) => hasMessage(profitCountedKey(code), lang))
            .map((code) => ({
                key: code,
                label: marketplaceName(code, lang),
                value: t(profitCountedKey(code), lang)
            }))
    );

    /** Where the card's amounts come from: quick readings only, money documents only, or both. */
    const stage = $derived(
        totals.preliminary && totals.final
            ? 'partly'
            : totals.preliminary
              ? 'preliminary'
              : totals.final
                ? 'final'
                : null
    );
    /** The marketplace's own steps to an exact profit: `marketplace.<code>.profit.howTo.1`, `.2`, … as many as it has. */
    const howToSteps = $derived.by(() => {
        if (marketplace === undefined || reportAccounts.length === 0) return [];
        const steps: { key: string; label: string; value: string }[] = [];
        for (let number = 1; hasMessage(`marketplace.${marketplace}.profit.howTo.${number}`, lang); number++) {
            steps.push({
                key: String(number),
                label: t('profit.howTo.step', lang, { number }),
                value: t(`marketplace.${marketplace}.profit.howTo.${number}`, lang)
            });
        }
        return steps;
    });
    const returnsKey = $derived(marketplace === undefined ? '' : `marketplace.${marketplace}.profit.returns`);
    const facts = $derived(totalsFacts(totals, lang, { marketplaces: wordedBy, taxRate, chargeNames }));
</script>

<section class="rounded border border-ink-200 bg-white p-4" data-test={dataTest}>
    <Stack>
        {#if marketplace !== undefined}
            <h3 class="text-lg font-medium break-words text-ink-900" data-test="{dataTest}-name">
                <MarketplaceMark {lang} code={marketplace} {mark} dataTest="{dataTest}-mark" />
            </h3>
        {:else}
            <HeadingWithHelp
                text={t('profit.totals.business', lang)}
                help={t('profit.totals.business.help', lang)}
                level="h3"
                look="section"
                testId="{dataTest}-business-help"
                headingTestId="{dataTest}-name"
            />
        {/if}
        {#if stage}
            <div>
                <StatusBadgeWithHelp
                    label={t(`profit.${stage}`, lang)}
                    tone={stage === 'final' ? 'ok' : 'wait'}
                    help={t(`profit.${stage}.help`, lang)}
                    size="md"
                    testId="{dataTest}-{stage}"
                />
            </div>
        {/if}
        <ProfitFacts {lang} items={facts} dataTest="{dataTest}-facts" />
        <ProfitNotCounted {lang} {totals} {productsHref} {marketplace} {reportFrom} dataTest="{dataTest}-not-counted" />
        {#if totals.coverage}
            <ProfitCoverage {lang} coverage={totals.coverage} dataTest="{dataTest}-coverage" />
        {/if}
        {#if reportAccounts.length > 0}
            {#if hasMessage(returnsKey, lang)}
                <NoteBox tone="neutral" dataTest="{dataTest}-returns">{t(returnsKey, lang)}</NoteBox>
            {/if}
            <MoneyFileUpload {lang} accounts={reportAccounts} {onLoaded} dataTest="{dataTest}-upload" />
            {#if howToSteps.length > 0}
                <CollapsibleSection
                    {lang}
                    id="{dataTest}-howto"
                    title={t(`marketplace.${marketplace}.profit.howTo.title`, lang)}
                    headingLevel="h4"
                >
                    <FactList items={howToSteps} dataTest="{dataTest}-howto-steps" />
                </CollapsibleSection>
            {/if}
        {/if}
        {#if countedItems.length > 0}
            <Stack>
                <HeadingWithHelp
                    text={t('profit.counted', lang)}
                    help={t('profit.counted.help', lang)}
                    level="h4"
                    look="label"
                    testId="{dataTest}-counted-title"
                />
                <FactList items={countedItems} dataTest="{dataTest}-counted" />
            </Stack>
        {/if}
    </Stack>
</section>
