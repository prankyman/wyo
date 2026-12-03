<script lang="ts">
    import FactList from '$lib/components/ui/FactList.svelte';
    import { formatCount } from '$lib/i18n/format-number';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { ON_THE_WAY, STOCK_COLUMNS, stockColumnHelpKey, stockOtherWord } from './stock-numbers';
    import type { TStockNumbers } from './types';

    /**
     * One product's numbers in one place, as a list of facts: each number the marketplace gave with its name and its «?» in the
     * marketplace's own words (`stockColumnHelpKey`), then the numbers it named in words of its own: under the marketplace's own Russian name for the word with the word beside it when the marketplace has one (`stockOtherWord`), as the word otherwise. A number the
     * marketplace did not give is left out, never drawn as zero: wyo does not work a number out for the marketplace. A product with no
     * number at all says so. After the stock come the units on their way to this warehouse of the marketplace's own and those of
     * supply requests not sent yet, where they are known (Plan 14). The row details of a place and every place of a product in «По
     * товарам» draw this component.
     */
    interface IProps {
        lang: TLocale;
        /** The adapter's code: the «?» of each number is the marketplace's own text when it has one. */
        marketplace: string;
        numbers: TStockNumbers;
        /** The list is `<dataTest>`, a number `<dataTest>-<kind>`, a number in the marketplace's words `<dataTest>-other-<n>`; without any number `<dataTest>-none`. */
        dataTest?: string;
    }

    let { lang, marketplace, numbers, dataTest = 'stock-numbers' }: IProps = $props();

    const facts = $derived([
        ...STOCK_COLUMNS.flatMap((column) => {
            const count = numbers[column];
            return count === undefined
                ? []
                : [
                      {
                          key: column,
                          label: t(`stock.column.${column}`, lang),
                          value: formatCount(count, lang),
                          help: t(stockColumnHelpKey(column, marketplace), lang)
                      }
                  ];
        }),
        ...ON_THE_WAY.flatMap((kind) => {
            const count = numbers[kind];
            return count === undefined
                ? []
                : [
                      {
                          key: kind,
                          label: t(`stock.${kind}`, lang),
                          value: formatCount(count, lang),
                          help: t(`stock.${kind}.help`, lang)
                      }
                  ];
        }),
        ...numbers.other.map((word, index) => ({
            key: `other-${index}`,
            ...stockOtherWord(word.word, marketplace, lang),
            value: formatCount(word.count, lang)
        }))
    ]);
</script>

{#if facts.length > 0}
    <FactList items={facts} {dataTest} />
{:else}
    <p class="text-sm text-ink-600" data-test="{dataTest}-none">{t('stock.numbers.none', lang)}</p>
{/if}
