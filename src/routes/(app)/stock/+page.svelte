<script lang="ts">
    import { goto, invalidateAll } from '$app/navigation';
    import { page } from '$app/state';
    import { refusalKey } from '$lib/api/refusal-key';
    import ProductCell from '$lib/components/orders/ProductCell.svelte';
    import RefreshButton from '$lib/components/orders/RefreshButton.svelte';
    import RealWarehouseSection from '$lib/components/stock/RealWarehouseSection.svelte';
    import { realWarehousesShown } from '$lib/components/stock/real-warehouses';
    import StockNumbers from '$lib/components/stock/StockNumbers.svelte';
    import StockPlaceCard from '$lib/components/stock/StockPlaceCard.svelte';
    import StockPlaceList from '$lib/components/stock/StockPlaceList.svelte';
    import StockProductTable from '$lib/components/stock/StockProductTable.svelte';
    import { stockProductLine } from '$lib/components/stock/stock-numbers';
    import StockTable from '$lib/components/stock/StockTable.svelte';
    import type { TStockPlace, TStockPlaceRow } from '$lib/components/stock/types';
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
    import Stack from '$lib/components/ui/Stack.svelte';
    import Tabs from '$lib/components/ui/Tabs.svelte';
    import TextBox from '$lib/components/ui/TextBox.svelte';
    import { pageSearch } from '$lib/forms/page-search.svelte';
    import { tError } from '$lib/i18n/form-error';
    import { getLocale, localizePath, t } from '$lib/i18n/i18n';
    import { filtersInWords } from '$lib/lists/filter-words';
    import { addressWith, filterChips } from '$lib/lists/list-address';
    import { accountsToRefresh, rereadAfterRefresh } from '$lib/orders/refresh';
    import { STOCK_FILTER_ID, stockFilterSchema } from '$lib/validation/list-filters';
    import { onDestroy } from 'svelte';
    import type { PageData } from './$types';

    /**
     * «Остатки»: how many units of each product lie in each place — a warehouse the marketplace runs itself or a warehouse the
     * seller keeps at the marketplace. wyo only reads and shows; nothing here changes a number at a marketplace. Two views:
     * «По складам» (the places in two groups, `StockPlaceList`; a card opens the place's products, `?place=<id>`, as
     * `StockTable` with the search and the pages, and a row opens every number of the product beside the list, `?row=<number>`,
     * `RowDetailsPanel`) and «По товарам» (`?view=products`, one row for a product however many marketplaces hold it,
     * `StockProductTable`). The search by article, name or barcode lives in the address, so a found list can be opened again by
     * its link; «Обновить» reads the stock at once, at most once in 5 minutes (`RefreshButton`), and the page reads its list
     * again a few seconds later. Under the list of places stands «Один склад у нескольких маркетплейсов» (`RealWarehouseSection`), where
     * the owner joins seller's warehouses of several marketplaces that are one physical warehouse, so «Доступно всего» of «По
     * товарам» counts its units once. A place not read yet, a place the wyo server does not know and an account-less installation each
     * say what is the matter and what to do.
     */
    let { data }: { data: PageData } = $props();

    const lang = getLocale();
    const search = pageSearch(stockFilterSchema, () => ({ ...data.filter }), STOCK_FILTER_ID);
    const { form: filters, errors: filterErrors, enhance, submitting } = search;

    const markOf = (code: string) => data.marketplaces.find((marketplace) => marketplace.code === code)?.mark;
    /** The place whose products are open: as the products' answer has it now, or as the list has it. */
    const openPlace = $derived<TStockPlace | undefined>(
        data.placeProducts?.place ?? data.places.find((place) => place.id === data.placeId)
    );
    /** The list the search and the pages belong to: the open place's products, or the matched products. */
    const listed = $derived(data.view === 'products' ? data.products : data.placeProducts);
    const rowCount = $derived(
        data.view === 'products' ? (data.products?.products.length ?? 0) : (data.placeProducts?.rows.length ?? 0)
    );

    const placeHref = (place: TStockPlace) => addressWith(page.url, { place: place.id });
    const rowHref = (row: TStockPlaceRow) => addressWith(page.url, { row: row.product.number }, { keep: ['page'] });
    const tabs = $derived([
        { id: 'places', label: t('stock.view.places', lang) },
        { id: 'products', label: t('stock.view.products', lang) }
    ]);
    const tabHref = (id: string) =>
        addressWith(page.url, id === 'products' ? { view: 'products', place: null } : { view: null, place: null });

    const chips = $derived(
        filterChips(page.url, [
            { key: 'q', label: data.filter.q ? t('stock.chip.q', lang, { value: data.filter.q }) : null }
        ])
    );
    const resetHref = $derived(addressWith(page.url, { q: null }));
    const canRefresh = $derived(accountsToRefresh(data.accounts));

    let cancelRereads: (() => void) | undefined;
    function refreshed(): void {
        cancelRereads?.();
        cancelRereads = rereadAfterRefresh(() => void invalidateAll());
    }
    onDestroy(() => cancelRereads?.());
</script>

{#snippet searchBox()}
    <FilterSection {lang} id="stock-filter" {chips} {resetHref} help={t('stock.filter.help', lang)}>
        <GuardedForm
            method="GET"
            id="stock-filter-form"
            superform={{ enhance, submitting }}
            dataTest="stock-filter-form"
        >
            <Stack>
                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    <Field
                        label={t('stock.filter.q', lang)}
                        help={t('stock.filter.q.help', lang)}
                        for="stock-filter-q"
                        error={tError($filterErrors.q, lang)}
                    >
                        <TextBox
                            id="stock-filter-q"
                            type="search"
                            name="q"
                            bind:value={$filters.q}
                            invalid={Boolean($filterErrors.q)}
                            dataTest="stock-filter-q"
                        />
                    </Field>
                </div>
                <FormButtons>
                    <Button type="submit" variant="secondary" dataTest="stock-filter-apply">
                        {t('stock.filter.apply', lang)}
                    </Button>
                </FormButtons>
            </Stack>
        </GuardedForm>
    </FilterSection>
{/snippet}

{#snippet pages()}
    {#if listed && rowCount > 0}
        <Pagination
            {lang}
            page={listed.page}
            perPage={listed.pageSize}
            total={listed.total}
            dataTest="stock-pagination"
            onNavigate={(next) => goto(addressWith(page.url, { page: String(next) }, { keep: ['page'] }))}
        />
    {/if}
{/snippet}

<Stack as="section" dataTest="stock">
    <PageHeading
        title={t('stock.title', lang)}
        help={t('stock.help', lang)}
        headingTestId="stock-heading"
        helpTestId="stock-help"
        back={data.placeId !== ''
            ? {
                  href: addressWith(page.url, { place: null, q: null }),
                  label: t('stock.place.back', lang),
                  dataTest: 'stock-back'
              }
            : undefined}
    >
        {#snippet actions()}
            <RefreshButton {lang} scope="stock" refresh={data.refresh} {canRefresh} onRefreshed={refreshed} />
        {/snippet}
    </PageHeading>

    {#if data.refusal}
        <NoteBox tone="error" role="alert" dataTest="stock-refusal">{t(refusalKey(data.refusal), lang)}</NoteBox>
        <div>
            <Button variant="secondary" dataTest="stock-retry" onclick={() => invalidateAll()}>
                {t('common.retry', lang)}
            </Button>
        </div>
    {:else if data.accounts.length === 0 && data.places.length === 0}
        <EmptyState message={t('stock.empty.noAccounts', lang)} dataTest="stock-empty-no-accounts">
            <Button href={localizePath('/marketplaces', lang)} variant="secondary" dataTest="stock-open-marketplaces">
                {t('stock.empty.openMarketplaces', lang)}
            </Button>
        </EmptyState>
    {:else}
        {#if data.placeId === ''}
            <Tabs
                {tabs}
                activeTab={data.view}
                variant="link"
                hrefOf={tabHref}
                ariaLabel={t('stock.views.label', lang)}
                dataTest="stock-view"
            />
        {/if}

        {#if data.view === 'products'}
            {@render searchBox()}
            {#if rowCount === 0 && chips.length > 0}
                <EmptyState
                    message={t('stock.empty.filtered', lang, { filters: filtersInWords(chips, lang) })}
                    dataTest="stock-empty-filtered"
                />
            {:else if data.products}
                <StockProductTable
                    {lang}
                    products={data.products.products}
                    marketplaces={data.marketplaces}
                    dataTest="stock-products"
                />
            {/if}
            {@render pages()}
        {:else if data.placeId !== ''}
            {#if data.placeMissing || !openPlace}
                <NoteBox tone="info" dataTest="stock-place-missing">{t('stock.place.unknown', lang)}</NoteBox>
            {:else}
                <StockPlaceCard
                    {lang}
                    place={openPlace}
                    mark={markOf(openPlace.marketplace)}
                    dataTest="stock-place-card"
                />
                {#if openPlace.readAt && data.placeProducts}
                    {@render searchBox()}
                    {#if rowCount === 0 && chips.length > 0}
                        <EmptyState
                            message={t('stock.empty.filtered', lang, { filters: filtersInWords(chips, lang) })}
                            dataTest="stock-empty-filtered"
                        />
                    {:else}
                        <StockTable
                            {lang}
                            place={openPlace}
                            rows={data.placeProducts.rows}
                            hrefOf={rowHref}
                            dataTest="stock-table"
                        />
                    {/if}
                    {@render pages()}
                {/if}
            {/if}
        {:else if data.places.length === 0}
            <EmptyState message={t('stock.empty.noPlaces', lang)} dataTest="stock-empty-no-places" />
        {:else}
            <StockPlaceList
                {lang}
                places={data.places}
                marketplaces={data.marketplaces}
                hrefOf={placeHref}
                dataTest="stock-places"
            />
            {#if realWarehousesShown(data.places, data.realWarehouses)}
                <RealWarehouseSection
                    {lang}
                    places={data.places}
                    marketplaces={data.marketplaces}
                    warehouses={data.realWarehouses}
                    dataTest="stock-real"
                    onChanged={() => void invalidateAll()}
                />
            {/if}
        {/if}
    {/if}

    <RowDetailsPanel
        {lang}
        param="row"
        fromLoad={data.opened}
        idOf={(row: TStockPlaceRow) => row.product.number}
        pick={(loaded) => loaded.opened as TStockPlaceRow | null | undefined}
        listHref={addressWith(page.url, { row: null }, { keep: ['page'] })}
        title={(row: TStockPlaceRow) =>
            t('stock.details.title', lang, {
                product: row.product.name || row.product.article || row.product.number
            })}
        dataTest="stock-details"
    >
        {#snippet children(row: TStockPlaceRow)}
            <Stack>
                <ProductCell {lang} lines={[stockProductLine(row.product)]} testId="stock-details-product" />
                {#if openPlace}
                    <StockNumbers
                        {lang}
                        marketplace={openPlace.marketplace}
                        numbers={row.numbers}
                        dataTest="stock-details-numbers"
                    />
                {/if}
            </Stack>
        {/snippet}
    </RowDetailsPanel>
</Stack>
