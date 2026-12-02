<script lang="ts">
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import type { TTone } from '$lib/components/ui/status-tones';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { saleStage } from './profit-words';
    import type { TSale } from './types';

    /**
     * The stage of a record's amounts on «Продажи и возвраты»: «Окончательно» (a money document of the marketplace gave them and
     * they no longer change), «Предварительно» (only the quick list has given them), «Ждём суммы» (the marketplace has not named
     * the payout) or «Нигде не считается» (a row of a money document whose meaning the marketplace did not document). Each has a
     * «?» with the full sentence the record's details also say. The same badge in the table.
     */
    interface IProps {
        lang: TLocale;
        sale: Pick<TSale, 'rowKind' | 'waiting' | 'final'>;
        size?: 'sm' | 'md';
        /** The badge is `<testId>`, its «?» `<testId>-help`. */
        testId?: string;
    }

    let { lang, sale, size = 'sm', testId }: IProps = $props();

    const TONE: Readonly<Record<ReturnType<typeof saleStage>, TTone>> = {
        final: 'ok',
        preliminary: 'wait',
        waiting: 'wait',
        rowKind: 'off'
    };
    const stage = $derived(saleStage(sale));
</script>

<StatusBadgeWithHelp
    label={t(`sales.stage.${stage}.label`, lang)}
    tone={TONE[stage]}
    help={t(`sales.stage.${stage}`, lang)}
    {size}
    {testId}
/>
