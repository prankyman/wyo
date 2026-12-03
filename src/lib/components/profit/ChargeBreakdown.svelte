<script lang="ts">
    import HelpTooltip from '$lib/components/ui/HelpTooltip.svelte';
    import { FOCUS_RING, PRESS_FEEDBACK } from '$lib/components/ui/press';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { chargeSum, groupCharges } from './charge-groups';
    import MoneyAmount from './MoneyAmount.svelte';
    import { chargeWords, helpWithOwnWords } from './profit-words';
    import type { TChargeName, TWordedAmount } from './types';

    /**
     * One set of charges by kind — a marketplace's card, a product at a marketplace, one sale. The charges stand in groups, in the
     * order «Комиссия», «Доставка», «Хранение», «Приёмка», «Штрафы», «Программа лояльности», «Удержания», «Реклама», «Прочее» (an amount the
     * wyo server gave no group is «Прочее», so no money is left out of a sum); each group shows its sum and its «?», and opens onto
     * the kinds in the marketplace's own words (`chargeWords`: a kind a marketplace names by a number is worded with the name and
     * the description it gave). `side` says which side of the payout the charges stand on, in a sentence above them: `inside` were
     * kept by the marketplace and are already deducted from the payout, `beyond` are charged on top of it and are subtracted from
     * the profit — the two are never added to each other. «Не относится к товару» shows the part of the charges that no product owns.
     */
    interface IProps {
        lang: TLocale;
        side: 'inside' | 'beyond';
        charges: TWordedAmount[];
        /** The marketplaces whose texts word the kinds: the card's own, or all of them for the business. */
        marketplaces: readonly string[];
        /** The marketplaces' own names of the kinds they number. */
        chargeNames?: readonly TChargeName[];
        /** The part of `charges` that belongs to no product, in kopecks. */
        withoutProduct?: number;
        currency?: string;
        /**
         * The breakdown is `<dataTest>`; the side's sentence `-side`, a minus's sentence `-negative`, the total `-total` (its sum
         * `-total-amount`, its «?» `-total-help`); a group `-<group>` (its row `-<group>-heading`, its «?» `-<group>-help`, its sum
         * `-<group>-amount`), a kind `-<group>-kinds-<kind>` (its amount `-amount`, its «?» `-help`); the charges of no product
         * `-without-product`.
         */
        dataTest: string;
    }

    let {
        lang,
        side,
        charges,
        marketplaces,
        chargeNames = [],
        withoutProduct = 0,
        currency,
        dataTest
    }: IProps = $props();

    const groups = $derived(groupCharges(charges));
    const total = $derived(chargeSum(charges));
    const withoutProductText = $derived(
        helpWithOwnWords(
            'profit.breakdown.withoutProduct.help',
            (code) => `marketplace.${code}.profit.withoutProduct`,
            marketplaces,
            lang
        )
    );
    const anyNegative = $derived(charges.some((charge) => charge.amount < 0));
</script>

<Stack {dataTest}>
    <p class="text-xs text-ink-600" data-test="{dataTest}-side">{t(`profit.breakdown.${side}`, lang)}</p>
    {#if anyNegative}
        <p class="text-xs text-ink-600" data-test="{dataTest}-negative">{t('profit.breakdown.negative', lang)}</p>
    {/if}
    <ul class="flex flex-col gap-2">
        {#each groups as group (group.group)}
            <li>
                <details class="rounded border border-ink-200" data-test="{dataTest}-{group.group}">
                    <summary
                        class="flex min-h-11 cursor-pointer list-none flex-wrap items-center justify-between gap-x-3 gap-y-1 px-3 py-2 text-sm {PRESS_FEEDBACK} {FOCUS_RING} [&::-webkit-details-marker]:hidden"
                        data-test="{dataTest}-{group.group}-heading"
                    >
                        <span class="inline-flex items-center gap-1 text-ink-800">
                            {t(`profit.chargeGroup.${group.group}.name`, lang)}
                            <HelpTooltip
                                tooltip={t(`profit.chargeGroup.${group.group}.help`, lang)}
                                ariaLabel={t(`profit.chargeGroup.${group.group}.help`, lang)}
                                testId="{dataTest}-{group.group}-help"
                            />
                        </span>
                        <MoneyAmount amount={group.total} {currency} {lang} testid="{dataTest}-{group.group}-amount" />
                    </summary>
                    <ul class="flex flex-col gap-2 px-3 pb-3 text-sm">
                        {#each group.amounts as amount (amount.kind)}
                            {@const words = chargeWords(amount.kind, marketplaces, lang, chargeNames)}
                            <li
                                class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1"
                                data-test="{dataTest}-{group.group}-kinds-{amount.kind}"
                            >
                                <span class="inline-flex items-center gap-1 break-words text-ink-700">
                                    {words.label}
                                    <HelpTooltip
                                        tooltip={words.help}
                                        ariaLabel={words.help}
                                        testId="{dataTest}-{group.group}-kinds-{amount.kind}-help"
                                    />
                                </span>
                                <MoneyAmount
                                    amount={amount.amount}
                                    {currency}
                                    {lang}
                                    testid="{dataTest}-{group.group}-kinds-{amount.kind}-amount"
                                />
                            </li>
                        {/each}
                    </ul>
                </details>
            </li>
        {/each}
    </ul>
    <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 text-sm font-medium text-ink-900">
        <span class="inline-flex items-center gap-1">
            {t('profit.breakdown.total', lang)}
            <HelpTooltip
                tooltip={t(`profit.breakdown.total.${side}.help`, lang)}
                ariaLabel={t(`profit.breakdown.total.${side}.help`, lang)}
                testId="{dataTest}-total-help"
            />
        </span>
        <MoneyAmount amount={total} {currency} {lang} testid="{dataTest}-total-amount" />
    </div>
    {#if withoutProduct !== 0}
        <div
            class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 text-sm text-ink-700"
            data-test="{dataTest}-without-product"
        >
            <span class="inline-flex items-center gap-1">
                {t('profit.breakdown.withoutProduct', lang)}
                <HelpTooltip
                    tooltip={withoutProductText}
                    ariaLabel={withoutProductText}
                    testId="{dataTest}-without-product-help"
                />
            </span>
            <MoneyAmount amount={withoutProduct} {currency} {lang} testid="{dataTest}-without-product-amount" />
        </div>
    {/if}
</Stack>
