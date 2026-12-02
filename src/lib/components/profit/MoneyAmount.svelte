<script lang="ts">
    import { t, getLocale } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { formatMoneyMajor } from '$lib/money/format';
    import { kopecksToText } from '$lib/money/kopecks';

    /**
     * One amount of money, the same everywhere money is shown. The amount is whole kopecks as the wyo server gives them. It is
     * written for the language of the page («1 234,50 ₽»; a negative one with a minus), and for a currency other than the rouble
     * with the currency's code after it («2 500,00 KZT»). An amount the marketplace did not give is «—», never 0. A preliminary
     * amount carries the word «предварительно», and an amount the wyo server worked out itself, which the marketplace did not
     * give, carries «посчитано wyo»; an empty amount carries neither, because there is nothing to mark.
     */
    interface IProps {
        /** Whole kopecks; `null` or `undefined` when the marketplace did not give the amount. */
        amount: number | null | undefined;
        /** ISO 4217 code of the currency; the rouble by default. */
        currency?: string;
        /** The marketplace may still change the amount: it comes from a quick reading, not from a final report. */
        preliminary?: boolean;
        /** The wyo server worked the amount out from other numbers; the marketplace did not give it. */
        workedOut?: boolean;
        /** The amount's own words are `<testid>`, its marks `<testid>-preliminary` and `<testid>-worked-out`. */
        testid?: string;
        /** The language of the amount; the page's own by default. */
        lang?: TLocale;
    }

    let { amount, currency = 'RUB', preliminary = false, workedOut = false, testid, lang }: IProps = $props();

    /** The amount and its currency stay on one line. */
    const NO_BREAK_SPACE = String.fromCharCode(0xa0);

    const locale = $derived(getLocale(lang));
    const empty = $derived(amount === null || amount === undefined);
    const text = $derived(
        amount === null || amount === undefined
            ? t('money.empty', locale)
            : `${formatMoneyMajor(kopecksToText(amount), locale)}${NO_BREAK_SPACE}${currency === 'RUB' ? '₽' : currency}`
    );
</script>

<span class="inline-flex flex-wrap items-baseline gap-x-2" data-test={testid}
    ><span class="whitespace-nowrap tabular-nums">{text}</span>{#if !empty && preliminary}<span
            class="text-xs text-ink-600"
            data-test={testid ? `${testid}-preliminary` : undefined}>{t('money.preliminary', locale)}</span
        >{/if}{#if !empty && workedOut}<span
            class="text-xs text-ink-600"
            data-test={testid ? `${testid}-worked-out` : undefined}>{t('money.workedOut', locale)}</span
        >{/if}</span
>
