<script lang="ts">
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import type { TTone } from '$lib/components/ui/status-tones';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TSaleKind } from './types';

    /**
     * The kind of a record of «Продажи и возвраты»: a sale, a return, or a refusal before receipt — each a badge in its own tone
     * with a «?» that says what it is and how wyo counts it. The same badge in the table and in a record's details.
     */
    interface IProps {
        lang: TLocale;
        kind: TSaleKind;
        size?: 'sm' | 'md';
        /** The badge is `<testId>`, its «?» `<testId>-help`. */
        testId?: string;
    }

    let { lang, kind, size = 'sm', testId }: IProps = $props();

    const TONE: Readonly<Record<TSaleKind, TTone>> = { sale: 'ok', return: 'warn', refusal: 'off' };
</script>

<StatusBadgeWithHelp
    label={t(`sales.kind.${kind}`, lang)}
    tone={TONE[kind]}
    help={t(`sales.kind.${kind}.help`, lang)}
    {size}
    {testId}
/>
