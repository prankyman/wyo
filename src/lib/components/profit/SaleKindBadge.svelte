<script lang="ts">
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import type { TTone } from '$lib/components/ui/status-tones';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TSaleKind } from './types';

    /**
     * The kind of a record of «Продажи и возвраты»: a sale, a return, or a refusal before receipt — each a badge in its own tone
     * with a «?» that says what it is and how wyo counts it. A row of a money document whose meaning the marketplace did not
     * document (`rowKind`) is shown in the marketplace's own words, and its «?» says that wyo counts it nowhere. The same badge in
     * the table and in a record's details.
     */
    interface IProps {
        lang: TLocale;
        kind: TSaleKind;
        /** The marketplace's own words for a row it did not describe; they replace the kind. */
        rowKind?: string;
        size?: 'sm' | 'md';
        /** The badge is `<testId>`, its «?» `<testId>-help`. */
        testId?: string;
    }

    let { lang, kind, rowKind, size = 'sm', testId }: IProps = $props();

    const own = $derived(rowKind !== undefined && rowKind !== '');

    const TONE: Readonly<Record<TSaleKind, TTone>> = { sale: 'ok', return: 'warn', refusal: 'off' };
</script>

<StatusBadgeWithHelp
    label={own ? (rowKind ?? '') : t(`sales.kind.${kind}`, lang)}
    tone={own ? 'off' : TONE[kind]}
    help={t(own ? 'sales.rowKind.help' : `sales.kind.${kind}.help`, lang)}
    {size}
    {testId}
/>
