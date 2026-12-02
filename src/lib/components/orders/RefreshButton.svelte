<script lang="ts">
    import { api } from '$lib/api/api';
    import BlockedButton from '$lib/components/ui/BlockedButton.svelte';
    import FormAnswer from '$lib/components/ui/FormAnswer.svelte';
    import { ApiAction } from '$lib/forms/api-action.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { minutesUntil } from '$lib/orders/refresh';
    import { ACCOUNT_REFUSALS } from '$lib/marketplaces/refusals';
    import type { TRefreshState } from './types';

    /** The address, the texts and the test ids of each scope, written out whole so the check of the texts finds every key. */
    const SCOPES = {
        orders: {
            path: '/api/v1/sync/refresh',
            label: 'orders.refresh',
            help: 'orders.refresh.help',
            wait: 'orders.refresh.wait',
            noAccounts: 'orders.refresh.noAccounts',
            started: 'orders.refresh.started',
            testId: 'orders-refresh'
        },
        stock: {
            path: '/api/v1/stock/refresh',
            label: 'stock.refresh',
            help: 'stock.refresh.help',
            wait: 'stock.refresh.wait',
            noAccounts: 'stock.refresh.noAccounts',
            started: 'stock.refresh.started',
            testId: 'stock-refresh'
        },
        sales: {
            path: '/api/v1/sales/refresh',
            label: 'sales.refresh',
            help: 'sales.refresh.help',
            wait: 'sales.refresh.wait',
            noAccounts: 'sales.refresh.noAccounts',
            started: 'sales.refresh.started',
            testId: 'sales-refresh'
        }
    } as const;

    /**
     * «Обновить» on the order list: starts the three order jobs of every working account at once (`POST /api/v1/sync/refresh`),
     * on «Остатки» (`scope="stock"`) starts the readings of the products and the stock the same way (`POST /api/v1/stock/refresh`),
     * and on «Прибыль» (`scope="sales"`) starts the readings of the sales, returns and amounts (`POST /api/v1/sales/refresh`).
     * It is answered at most once in 5 minutes — the marketplaces limit the requests, and the requests spent here are missing
     * from the readings on schedule. Until the wyo server allows the next press the button stays greyed out with the sentence
     * «Обновить можно через N мин.» under it (`BlockedButton`); the minutes count down by themselves. The time comes from the
     * page (`GET /api/v1/sync/refresh`), from the answer of a press, or from the refusal `too_soon` when another browser pressed
     * first.
     */
    interface IProps {
        lang: TLocale;
        /** What the press reads: the orders (the default), the stock or the sales; each has its own address, texts and test ids. */
        scope?: keyof typeof SCOPES;
        /** The refresh state the page read (a prop named `state` would shadow the `$state` rune). */
        refresh: TRefreshState;
        /** Some account works; without one there is nothing to read, and the button says so. */
        canRefresh: boolean;
        /** Told the new state after a press that started the reading, so the page can read its list again. */
        onRefreshed?: (state: TRefreshState) => void;
    }

    let { lang, scope = 'orders', refresh, canRefresh, onRefreshed }: IProps = $props();

    const words = $derived(SCOPES[scope]);

    /** How often the minutes left are counted again. */
    const TICK_MS = 15_000;

    // The page's state is where the button starts; a press moves it on.
    // svelte-ignore state_referenced_locally
    let next = $state(refresh.nextAllowedAt);
    let now = $state(Date.now());
    $effect(() => {
        const timer = setInterval(() => (now = Date.now()), TICK_MS);
        return () => clearInterval(timer);
    });

    const minutes = $derived(minutesUntil(next, new Date(now)));
    const reason = $derived.by(() => {
        if (!canRefresh) return t(words.noAccounts, lang);
        return minutes > 0 ? t(words.wait, lang, { minutes }) : null;
    });

    const action = new ApiAction();

    async function press(): Promise<void> {
        const result = await action.run(() => api.post<TRefreshState>(words.path, {}), words.started, ACCOUNT_REFUSALS);
        if (!result) return;
        now = Date.now();
        if (result.ok) {
            next = result.data.nextAllowedAt;
            onRefreshed?.(result.data);
        } else if (result.refusal.code === 'too_soon' && typeof result.refusal.params?.nextAllowedAt === 'string') {
            next = result.refusal.params.nextAllowedAt;
        }
    }
</script>

<div>
    <BlockedButton
        variant="secondary"
        pending={action.pending}
        {reason}
        reasonTestId="{words.testId}-reason"
        help={t(words.help, lang)}
        helpLabel={t(words.label, lang)}
        helpTestId="{words.testId}-help"
        dataTest={words.testId}
        onclick={press}
    >
        {t(words.label, lang)}
    </BlockedButton>
    <FormAnswer saved={action.saved} error={action.error} dataTest="{words.testId}-answer" />
</div>
