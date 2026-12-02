<script lang="ts">
    import MoneyAmount from '$lib/components/profit/MoneyAmount.svelte';
    import FactList from '$lib/components/ui/FactList.svelte';
    import { hasMessage, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TOrderLine } from './types';

    /**
     * The two prices of one order's product, each for one unit and each as the marketplace gave it: «Цена для покупателя» (what
     * the buyer paid) and «Ваша цена» (the seller's price). A price the marketplace did not give is «—», never 0 and never worked
     * out. Each price has a «?» in the words of the order's marketplace (`marketplace.<code>.price.buyer.help`,
     * `….price.seller.help`), so the reader sees which field of the marketplace the number is; a marketplace with no words of its
     * own, or none given, is explained in general words (`orders.price.buyer.help`, `….seller.help`). The money is drawn by
     * `MoneyAmount`, in the prices' currency (the rouble when none is given).
     */
    interface IProps {
        lang: TLocale;
        /** The product: its prices and the currency of them (`OrderLine`). */
        line: TOrderLine;
        /** The order's adapter code, for the words of its «?». */
        marketplace?: string;
        /** The prices are `<testId>`; a price is `<testId>-buyer` or `<testId>-seller`, its «?» `<testId>-<price>-help-button`. */
        testId?: string;
    }

    let { lang, line, marketplace, testId = 'order-prices' }: IProps = $props();

    function helpOf(which: 'buyer' | 'seller'): string {
        const own = `marketplace.${marketplace}.price.${which}.help`;
        return marketplace !== undefined && hasMessage(own, lang)
            ? t(own, lang)
            : t(`orders.price.${which}.help`, lang);
    }
</script>

{#snippet buyer()}
    <MoneyAmount amount={line.buyerPrice} currency={line.currency || undefined} {lang} testid="{testId}-buyer-amount" />
{/snippet}
{#snippet seller()}
    <MoneyAmount
        amount={line.sellerPrice}
        currency={line.currency || undefined}
        {lang}
        testid="{testId}-seller-amount"
    />
{/snippet}

<FactList
    dataTest={testId}
    items={[
        {
            key: 'buyer',
            label: t('orders.price.buyer.label', lang),
            value: '',
            help: helpOf('buyer'),
            content: buyer
        },
        {
            key: 'seller',
            label: t('orders.price.seller.label', lang),
            value: '',
            help: helpOf('seller'),
            content: seller
        }
    ]}
/>
