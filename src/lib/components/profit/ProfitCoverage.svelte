<script lang="ts">
    import HelpTooltip from '$lib/components/ui/HelpTooltip.svelte';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import type { TLocale } from '$lib/i18n/types';
    import { dayMonthText } from './profit-words';
    import type { TProfitCoverage } from './types';

    /**
     * The line of a card whose profit is counted for part of its sales only: «Посчитано по 340 продажам из 352: для 12 продаж с
     * 20 ноября ещё нет финансового отчёта», with its «?». The sales without a report are never given a profit of a guess, so the
     * line says how many wait and since which day. It names no marketplace, so the business's card and a marketplace's card draw it
     * alike. Nothing is drawn when every sale is covered, and when none is: then the card says why its profit is not counted
     * (`ProfitNotCounted`).
     */
    interface IProps {
        lang: TLocale;
        coverage: TProfitCoverage;
        /** The line is `<dataTest>`, its words `<dataTest>-text`, its «?» `<dataTest>-help`. */
        dataTest?: string;
    }

    let { lang, coverage, dataTest = 'profit-coverage' }: IProps = $props();

    const shown = $derived(coverage.uncovered > 0 && coverage.counted > 0);
    const params = $derived({
        counted: tPlural('profit.coverage.counted', coverage.counted, lang, {
            count: formatCount(coverage.counted, lang)
        }),
        total: formatCount(coverage.counted + coverage.uncovered, lang),
        uncovered: tPlural('profit.coverage.uncovered', coverage.uncovered, lang, {
            count: formatCount(coverage.uncovered, lang)
        }),
        since: coverage.since === undefined ? '' : dayMonthText(coverage.since, lang)
    });
</script>

{#if shown}
    <p class="flex flex-wrap items-center gap-1 text-sm text-ink-800" data-test={dataTest}>
        <span data-test="{dataTest}-text"
            >{t(
                coverage.since === undefined ? 'profit.coverage.textNoDay' : 'profit.coverage.text',
                lang,
                params
            )}</span
        >
        <HelpTooltip
            tooltip={t('profit.coverage.help', lang)}
            ariaLabel={t('profit.coverage.help', lang)}
            testId="{dataTest}-help"
        />
    </p>
{/if}
