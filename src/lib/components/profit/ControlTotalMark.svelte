<script lang="ts">
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import type { TTone } from '$lib/components/ui/status-tones';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { helpWithOwnWords, rublesText } from './profit-words';
    import type { TControlMark } from './types';

    /**
     * How the wyo server's sum of a money document or a period stands against the control total the marketplace itself gives: the
     * sums agree («Сходится»), they differ («Не сходится на … ₽», with which way: wyo's sum is larger or smaller), the marketplace
     * gives no control total, or not every day of the period has been read yet. The «?» says what a control total is, that the
     * mark only shows a difference and corrects no number, and what to do when the sums differ; the marketplace's own name of its
     * control total follows it (`marketplace.<code>.control`).
     */
    interface IProps {
        lang: TLocale;
        mark: TControlMark;
        /** The adapter's code, for the marketplace's own words of its control total. */
        marketplace: string;
        /** The mark is `<dataTest>`, its «?» `<dataTest>-help`, the way the sums differ `<dataTest>-way`. */
        dataTest?: string;
    }

    let { lang, mark, marketplace, dataTest = 'control-mark' }: IProps = $props();

    const TONE: Readonly<Record<TControlMark['state'], TTone>> = {
        agrees: 'ok',
        differs: 'warn',
        none: 'off',
        partial: 'wait'
    };

    const label = $derived(
        mark.state === 'differs'
            ? t('profit.control.differs', lang, { sum: rublesText(Math.abs(mark.difference), lang) })
            : t(`profit.control.${mark.state}`, lang)
    );
    const help = $derived(
        `${t(`profit.control.${mark.state}.help`, lang)} ${helpWithOwnWords('profit.control.help', (code) => `marketplace.${code}.control`, [marketplace], lang)}`
    );
</script>

<span class="inline-flex flex-wrap items-center gap-x-2 gap-y-1">
    <StatusBadgeWithHelp {label} tone={TONE[mark.state]} {help} testId={dataTest} />
    {#if mark.state === 'differs'}
        <span class="text-xs text-ink-600" data-test="{dataTest}-way">
            {t(mark.difference > 0 ? 'profit.control.more' : 'profit.control.less', lang)}
        </span>
    {/if}
</span>
