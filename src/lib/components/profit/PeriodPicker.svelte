<script lang="ts">
    import { goto } from '$app/navigation';
    import DateRangeFields from '$lib/components/ui/DateRangeFields.svelte';
    import Button from '$lib/components/ui/Button.svelte';
    import GuardedForm from '$lib/components/ui/GuardedForm.svelte';
    import HelpTooltip from '$lib/components/ui/HelpTooltip.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import Tabs from '$lib/components/ui/Tabs.svelte';
    import { searchForm } from '$lib/forms/search-form';
    import { tError } from '$lib/i18n/form-error';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { addressWith } from '$lib/lists/list-address';
    import { periodOf, PERIOD_PRESETS, presetOf, type TPeriodPreset } from '$lib/profit/period';
    import { PROFIT_PERIOD_ID, profitPeriodSchema } from '$lib/validation/list-filters';
    import { untrack } from 'svelte';

    /**
     * The choice of the period of «Прибыль»: «Вчера», «7 дней», «30 дней», «Этот месяц», «Прошлый месяц», each one press, and «Свой
     * период», which opens two days to type. The period lives in the page's address (`from`, `to`), so a page can be opened again
     * by its link and the back button returns to the period before; a new period starts the lists on their first page and closes the
     * opened row. The ready periods are counted from `today`, the page's own (`zoneToday()` of `src/lib/profit/period.ts`: the calendar day in the zone the owner chose). A period of its own needs both days, the last
     * not before the first; the form checks it before it moves the address and says what is wrong under the day.
     */
    interface IProps {
        lang: TLocale;
        /** The page's address now. */
        url: URL;
        /** The period shown now, as the wyo server answered it: `YYYY-MM-DD`. */
        from: string;
        to: string;
        /** Today in the chosen zone (`zoneToday()`): the ready periods are counted from it. */
        today: Date;
        /** The strip is `<dataTest>`, a choice `<dataTest>-tab-<id>`, the form `<dataTest>-form`, its days `<dataTest>-from` and `-to`. */
        dataTest?: string;
    }

    let { lang, url, from, to, today, dataTest = 'period' }: IProps = $props();

    const shown = $derived(presetOf(from, to, today));
    // The days open on their own when the period is none of the ready ones; a press on «Свой период» opens them otherwise.
    // svelte-ignore state_referenced_locally
    let opened = $state(presetOf(from, to, today) === 'custom');
    const active = $derived(opened || shown === 'custom' ? 'custom' : shown);

    const ID_TEXT: Readonly<Record<TPeriodPreset | 'custom', string>> = {
        yesterday: 'profit.period.yesterday',
        week: 'profit.period.week',
        month30: 'profit.period.month30',
        thisMonth: 'profit.period.thisMonth',
        lastMonth: 'profit.period.lastMonth',
        custom: 'profit.period.custom'
    };
    const tabs = $derived([...PERIOD_PRESETS, 'custom' as const].map((id) => ({ id, label: t(ID_TEXT[id], lang) })));

    /** The page's address without the page number and the opened row: a new period starts the lists again. */
    function cleanAddress(): URL {
        const next = new URL(url);
        next.searchParams.delete('page');
        next.searchParams.delete('row');
        return next;
    }

    function choose(id: string): void {
        if (id === 'custom') {
            opened = !opened;
            return;
        }
        opened = false;
        const period = periodOf(id as TPeriodPreset, today);
        void goto(addressWith(url, { from: period.from, to: period.to }), { keepFocus: true, noScroll: true });
    }

    // svelte-ignore state_referenced_locally
    const made = searchForm(profitPeriodSchema, { from, to }, { id: PROFIT_PERIOD_ID, address: cleanAddress });
    const { form, errors, enhance, submitting } = made;

    // The boxes follow the period the address holds, as after the back button or a press on a ready period.
    $effect(() => {
        const next = { from, to };
        untrack(() => form.update(() => next, { taint: false }));
    });
</script>

<div class="flex flex-col gap-3" data-test={dataTest}>
    <div class="flex items-center gap-2">
        <Tabs
            {tabs}
            activeTab={active}
            {dataTest}
            variant="button"
            onselect={choose}
            ariaLabel={t('profit.period.label', lang)}
            class="min-w-0 flex-1"
        />
        <HelpTooltip
            tooltip={t('profit.period.help', lang)}
            ariaLabel={t('profit.period.label', lang)}
            testId="{dataTest}-help"
        />
    </div>
    {#if active === 'custom'}
        <GuardedForm method="GET" id="{dataTest}-form" superform={{ enhance, submitting }} dataTest="{dataTest}-form">
            <Stack>
                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                    <DateRangeFields
                        bind:from={$form.from}
                        bind:to={$form.to}
                        fromLabel={t('profit.period.from', lang)}
                        toLabel={t('profit.period.to', lang)}
                        fromHelp={t('profit.period.from.help', lang)}
                        toHelp={t('profit.period.to.help', lang)}
                        errors={{ from: tError($errors.from, lang) || null, to: tError($errors.to, lang) || null }}
                        testPrefix={dataTest}
                    />
                </div>
                <div>
                    <Button type="submit" dataTest="{dataTest}-apply">{t('profit.period.apply', lang)}</Button>
                </div>
            </Stack>
        </GuardedForm>
    {/if}
</div>
