<script lang="ts">
    import { goto, invalidateAll } from '$app/navigation';
    import { page } from '$app/state';
    import { refusalKey } from '$lib/api/refusal-key';
    import ProductValuesFile from '$lib/components/files/ProductValuesFile.svelte';
    import PurchaseDetails from '$lib/components/purchase/PurchaseDetails.svelte';
    import PurchaseListFile from '$lib/components/purchase/PurchaseListFile.svelte';
    import PurchaseTable from '$lib/components/purchase/PurchaseTable.svelte';
    import { PURCHASE_VALUES_FILE } from '$lib/components/purchase/purchase-values-file';
    import { PURCHASE_STATES } from '$lib/components/purchase/purchase-words';
    import type { TPurchaseDetails, TPurchaseRow, TPurchaseState } from '$lib/components/purchase/types';
    import Button from '$lib/components/ui/Button.svelte';
    import EmptyState from '$lib/components/ui/EmptyState.svelte';
    import Field from '$lib/components/ui/Field.svelte';
    import FilterSection from '$lib/components/ui/FilterSection.svelte';
    import FormButtons from '$lib/components/ui/FormButtons.svelte';
    import GuardedForm from '$lib/components/ui/GuardedForm.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import PageHeading from '$lib/components/ui/PageHeading.svelte';
    import Pagination from '$lib/components/ui/Pagination.svelte';
    import RowDetailsPanel from '$lib/components/ui/RowDetailsPanel.svelte';
    import SelectBox from '$lib/components/ui/SelectBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import Tabs from '$lib/components/ui/Tabs.svelte';
    import TextBox from '$lib/components/ui/TextBox.svelte';
    import { pageSearch } from '$lib/forms/page-search.svelte';
    import { tError } from '$lib/i18n/form-error';
    import { formatDateTime } from '$lib/i18n/format-date';
    import { getLocale, localizePath, t } from '$lib/i18n/i18n';
    import { filtersInWords } from '$lib/lists/filter-words';
    import { addressWith, filterChips } from '$lib/lists/list-address';
    import { dayText, zoneToday } from '$lib/profit/period';
    import { PURCHASE_FILTER_ID, purchaseFilterSchema } from '$lib/validation/purchase';
    import type { PageData } from './$types';

    /**
     * «Закупка»: how fast each product sells, for how many days what the seller has will last, and how many units to buy from the
     * supplier and by which day. wyo only counts: it orders nothing from a supplier and changes nothing at a marketplace. Above the
     * list stand the time of the last reading of stock, the states of the products with their counts (each state is a tab in the
     * address) and the filter (the search and the supplier); the list is `PurchaseTable`, and a row opens everything wyo counted
     * about the product and the owner's own forms beside the list (`RowDetailsPanel`, `PurchaseDetails`). Under the list stand «Список закупки»
     * (the file of what to buy, and «Отметить всё как заказанное») and «Значения закупки из файла» (`ProductValuesFile`). A page
     * with no account, with nothing read yet, with nothing found or with nothing to order says what is the matter and what to do.
     */
    let { data }: { data: PageData } = $props();

    const lang = getLocale();
    const search = pageSearch(purchaseFilterSchema, () => ({ ...data.filter }), PURCHASE_FILTER_ID);
    const { form: filters, errors: filterErrors, enhance, submitting } = search;

    const list = $derived(data.list);
    /** Today in the chosen zone (Moscow's until one is chosen): «Заказать до» and the expected day of an order count from it. */
    const today = dayText(zoneToday());

    const counts = $derived(list?.counts);
    /** «Все» holds every state but «Не закупаю», as the wyo server lists them without a state. */
    const allCount = $derived(counts ? counts.due + counts.soon + counts.enough + counts.noSales : undefined);
    const tabs = $derived([
        {
            id: 'all',
            label: t('purchase.state.all', lang),
            help: t('purchase.state.all.help', lang),
            count: allCount
        },
        ...PURCHASE_STATES.map((state: TPurchaseState) => ({
            id: state,
            label: t(`purchase.state.${state}`, lang),
            help: t(`purchase.state.${state}.help`, lang),
            count: counts?.[state]
        }))
    ]);
    const tabHref = (id: string) => addressWith(page.url, { state: id === 'all' ? null : id });

    const chips = $derived(
        filterChips(page.url, [
            { key: 'q', label: data.filter.q ? t('purchase.chip.q', lang, { value: data.filter.q }) : null },
            {
                key: 'supplier',
                label: data.filter.supplier ? t('purchase.chip.supplier', lang, { value: data.filter.supplier }) : null
            }
        ])
    );
    const resetHref = $derived(addressWith(page.url, { q: null, supplier: null }));
    const suppliers = $derived(
        [...new Set([...(list?.suppliers ?? []), ...(data.filter.supplier ? [data.filter.supplier] : [])])].map(
            (name) => ({ value: name, label: name })
        )
    );

    const rowHref = (row: TPurchaseRow) => addressWith(page.url, { row: row.id }, { keep: ['page'] });
    const closeHref = $derived(addressWith(page.url, { row: null }, { keep: ['page'] }));

    /** What a list with no product says, in the order of what is the likeliest cause: the filter, the state, nothing read yet. */
    const emptyKind = $derived.by(() => {
        if (!list || list.total > 0) return null;
        if (chips.length > 0) return 'filtered';
        if (data.filter.state === 'due' || data.filter.state === 'soon') return 'nothingToBuy';
        if (data.filter.state !== '') return 'state';
        return 'noOrders';
    });
    /** Products stand in the list but none is due or soon: said once, above the list. */
    const nothingToOrder = $derived(
        list !== null &&
            list.total > 0 &&
            data.filter.state === '' &&
            chips.length === 0 &&
            counts !== undefined &&
            counts.due + counts.soon === 0
    );
    const refreshed = () => void invalidateAll();
</script>

{#snippet filterSection()}
    <FilterSection {lang} id="purchase-filter" {chips} {resetHref} help={t('purchase.filter.help', lang)}>
        <GuardedForm
            method="GET"
            id="purchase-filter-form"
            superform={{ enhance, submitting }}
            dataTest="purchase-filter-form"
        >
            <Stack>
                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                    <Field
                        label={t('purchase.filter.q', lang)}
                        help={t('purchase.filter.q.help', lang)}
                        for="purchase-filter-q"
                        error={tError($filterErrors.q, lang)}
                    >
                        <TextBox
                            id="purchase-filter-q"
                            type="search"
                            name="q"
                            bind:value={$filters.q}
                            invalid={Boolean($filterErrors.q)}
                            dataTest="purchase-filter-q"
                        />
                    </Field>
                    <Field
                        label={t('purchase.filter.supplier', lang)}
                        help={t('purchase.filter.supplier.help', lang)}
                        for="purchase-filter-supplier"
                        error={tError($filterErrors.supplier, lang)}
                    >
                        <SelectBox
                            id="purchase-filter-supplier"
                            name="supplier"
                            bind:value={$filters.supplier}
                            blank={t('purchase.filter.supplier.any', lang)}
                            options={suppliers}
                            dataTest="purchase-filter-supplier"
                        />
                    </Field>
                </div>
                <FormButtons>
                    <Button type="submit" variant="secondary" dataTest="purchase-filter-apply">
                        {t('purchase.filter.apply', lang)}
                    </Button>
                </FormButtons>
            </Stack>
        </GuardedForm>
    </FilterSection>
{/snippet}

<Stack as="section" dataTest="purchase">
    <PageHeading
        title={t('purchase.title', lang)}
        help={t('purchase.help', lang)}
        headingTestId="purchase-heading"
        helpTestId="purchase-help"
    />

    {#if data.refusal}
        <NoteBox tone="error" role="alert" dataTest="purchase-refusal">{t(refusalKey(data.refusal), lang)}</NoteBox>
        <div>
            <Button variant="secondary" dataTest="purchase-retry" onclick={() => invalidateAll()}>
                {t('common.retry', lang)}
            </Button>
        </div>
    {:else if list && list.accounts === 0}
        <EmptyState message={t('purchase.empty.noAccounts', lang)} dataTest="purchase-empty-no-accounts">
            <Button
                href={localizePath('/marketplaces', lang)}
                variant="secondary"
                dataTest="purchase-open-marketplaces"
            >
                {t('purchase.empty.openMarketplaces', lang)}
            </Button>
        </EmptyState>
    {:else if list}
        <p class="text-xs text-ink-600" data-test="purchase-read-at">
            {list.readAt
                ? t('purchase.readAt', lang, { time: formatDateTime(list.readAt, lang) })
                : t('purchase.readAt.never', lang)}
        </p>
        <Tabs
            {tabs}
            activeTab={data.filter.state === '' ? 'all' : data.filter.state}
            variant="link"
            hrefOf={tabHref}
            ariaLabel={t('purchase.states.label', lang)}
            dataTest="purchase-state"
        />
        {@render filterSection()}
        {#if nothingToOrder}
            <NoteBox tone="info" dataTest="purchase-nothing-to-buy">{t('purchase.empty.nothingToBuy', lang)}</NoteBox>
        {/if}
        {#if emptyKind === 'filtered'}
            <EmptyState
                message={t('purchase.empty.filtered', lang, { filters: filtersInWords(chips, lang) })}
                dataTest="purchase-empty-filtered"
            />
        {:else if emptyKind === 'nothingToBuy'}
            <EmptyState message={t('purchase.empty.nothingToBuy', lang)} dataTest="purchase-empty-nothing-to-buy" />
        {:else if emptyKind === 'state'}
            <EmptyState
                message={t('purchase.empty.state', lang, { state: t(`purchase.state.${data.filter.state}`, lang) })}
                dataTest="purchase-empty-state"
            />
        {:else if emptyKind === 'noOrders'}
            <EmptyState
                message={t('purchase.empty.noOrders', lang, { days: list.period.days })}
                dataTest="purchase-empty-no-orders"
            />
        {:else}
            <PurchaseTable {lang} products={list.products} {today} hrefOf={rowHref} dataTest="purchase-products" />
            <Pagination
                {lang}
                page={list.page}
                perPage={list.pageSize}
                total={list.total}
                dataTest="purchase-pagination"
                onNavigate={(next) => goto(addressWith(page.url, { page: String(next) }, { keep: ['page'] }))}
            />
        {/if}
        <PurchaseListFile {lang} {today} filter={data.filter} onMarked={refreshed} />
        <ProductValuesFile {lang} {today} config={PURCHASE_VALUES_FILE} onImported={refreshed} />
    {/if}

    <RowDetailsPanel
        {lang}
        param="row"
        fromLoad={data.opened}
        idOf={(details: TPurchaseDetails) => details.product.id}
        pick={(loaded) => loaded.opened as TPurchaseDetails | null | undefined}
        listHref={closeHref}
        title={(details: TPurchaseDetails) =>
            t('purchase.details.title', lang, {
                product: details.product.name || details.product.article || details.product.id
            })}
        dataTest="purchase-panel"
    >
        {#snippet children(details: TPurchaseDetails)}
            {#key details.product.id}
                <PurchaseDetails {lang} {details} {today} onChanged={refreshed} dataTest="purchase-details" />
            {/key}
        {/snippet}
    </RowDetailsPanel>
</Stack>
