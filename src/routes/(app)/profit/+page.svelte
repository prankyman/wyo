<script lang="ts">
    import { goto, invalidateAll } from '$app/navigation';
    import { page } from '$app/state';
    import { api } from '$lib/api/api';
    import { refusalKey } from '$lib/api/refusal-key';
    import RefreshButton from '$lib/components/orders/RefreshButton.svelte';
    import ProductValuesFile from '$lib/components/files/ProductValuesFile.svelte';
    import { COST_PRICE_VALUES_FILE } from '$lib/components/profit/cost-price-file';
    import PeriodPicker from '$lib/components/profit/PeriodPicker.svelte';
    import AdvertisingCampaignList from '$lib/components/profit/AdvertisingCampaignList.svelte';
    import MoneyDocumentList from '$lib/components/profit/MoneyDocumentList.svelte';
    import ProfitProductDetails from '$lib/components/profit/ProfitProductDetails.svelte';
    import ProfitProductTable from '$lib/components/profit/ProfitProductTable.svelte';
    import ProfitTotals from '$lib/components/profit/ProfitTotals.svelte';
    import SaleDetails from '$lib/components/profit/SaleDetails.svelte';
    import SalesTable from '$lib/components/profit/SalesTable.svelte';
    import type {
        IReportAccount,
        TAdvertisingCampaignList,
        TCostPriceProduct,
        TProfitProduct,
        TSale
    } from '$lib/components/profit/types';
    import Button from '$lib/components/ui/Button.svelte';
    import EmptyState from '$lib/components/ui/EmptyState.svelte';
    import Field from '$lib/components/ui/Field.svelte';
    import FilterSection from '$lib/components/ui/FilterSection.svelte';
    import FormButtons from '$lib/components/ui/FormButtons.svelte';
    import GuardedForm from '$lib/components/ui/GuardedForm.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import { advertisingCategoriesLacked } from '$lib/marketplaces/advertising-state';
    import { moneyCategoriesLacked } from '$lib/marketplaces/money-state';
    import { accountTextKey, missingCategoryText } from '$lib/marketplaces/refusals';
    import { historyMonthOf, salesCategoriesLacked } from '$lib/marketplaces/sales-state';
    import PageHeading from '$lib/components/ui/PageHeading.svelte';
    import Pagination from '$lib/components/ui/Pagination.svelte';
    import RowDetailsPanel from '$lib/components/ui/RowDetailsPanel.svelte';
    import SelectBox from '$lib/components/ui/SelectBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import Tabs from '$lib/components/ui/Tabs.svelte';
    import TextBox from '$lib/components/ui/TextBox.svelte';
    import { pageSearch } from '$lib/forms/page-search.svelte';
    import { tError } from '$lib/i18n/form-error';
    import { getLocale, localizePath, t } from '$lib/i18n/i18n';
    import { tPlural } from '$lib/i18n/plural';
    import { filtersInWords } from '$lib/lists/filter-words';
    import { addressWith, apiListPath, filterChips } from '$lib/lists/list-address';
    import { accountsToRefresh, rereadAfterRefresh } from '$lib/orders/refresh';
    import { dayText, zoneToday } from '$lib/profit/period';
    import {
        PROFIT_FILTER_ID,
        PROFIT_PRODUCT_FILTERS,
        profitFilterSchema,
        SALE_KINDS
    } from '$lib/validation/list-filters';
    import { onDestroy, untrack } from 'svelte';
    import type { PageData } from './$types';

    /**
     * «Прибыль»: how much was sold, how much the marketplaces will pay and how much is earned after the cost of the goods and the
     * tax. wyo only reads sales at the marketplaces and changes nothing there. At the top stand the period (`PeriodPicker`, in
     * the address) and «Обновить продажи» (`RefreshButton`, at most once in 5 minutes), then three tabs, each in the address:
     * «По маркетплейсам» (a card for the whole business and one for each marketplace, `ProfitTotals`), «По товарам» (one row for a
     * product however many marketplaces sell it, `ProfitProductTable`; a row opens the numbers at each marketplace and the form of
     * its cost price beside the list, `RowDetailsPanel`; above it «Себестоимость из файла», `ProductValuesFile` with the cost-price columns) and «Продажи и
     * возвраты» (every record as the marketplace made it, `SalesTable`; a row opens every amount and the link to the order).
     * What the account readings say — a history still being read, a reading a marketplace stopped, an account that reads no
     * sales, a key that lacks a category of sales or of money documents (in the words of the account's card, in place of «not
     * read yet», which no reading would end) — and the same for the money documents (financial reports) stands as notes under the
     * period; above the cards stands a line when every amount of the period is final or only some of them are,
     * and below them «Рекламные кампании» (`AdvertisingCampaignList`, Plan 12) and «Отчёты маркетплейса» (`MoneyDocumentList`), which
     * also lists the financial reports the owner loaded and removes one; the card of a marketplace whose accounts load their money
     * from a file (`moneyReadings[].loadsFile`) holds the button «Загрузить финансовый отчёт» (`MoneyFileUpload`), and a report
     * loaded or removed makes the page read its numbers again. A page with no account, with nothing read yet, or with no sale in the period
     * says what is the matter and what to do.
     */
    let { data }: { data: PageData } = $props();

    const lang = getLocale();
    const search = pageSearch(profitFilterSchema, () => ({ ...data.filter }), PROFIT_FILTER_ID);
    const { form: filters, errors: filterErrors, enhance, submitting } = search;

    const profit = $derived(data.profit);
    const markOf = (code: string) => data.marketplaces.find((marketplace) => marketplace.code === code)?.mark;
    const canRefresh = $derived(accountsToRefresh(data.accounts));
    /** Today in the chosen zone (Moscow's until one is chosen): the day a new cost price starts on, and the periods the picker counts. */
    const now = zoneToday();
    const today = dayText(now);

    const productsHref = $derived(
        addressWith(page.url, { tab: 'products', filter: 'withoutCost', q: null, kind: null })
    );
    const tabs = $derived([
        {
            id: 'marketplaces',
            label: t('profit.tab.marketplaces', lang),
            help: t('profit.tab.marketplaces.help', lang)
        },
        { id: 'products', label: t('profit.tab.products', lang), help: t('profit.tab.products.help', lang) },
        { id: 'sales', label: t('profit.tab.sales', lang), help: t('profit.tab.sales.help', lang) }
    ]);
    const tabHref = (id: string) =>
        addressWith(page.url, { tab: id === 'marketplaces' ? null : id, q: null, filter: null, kind: null });

    const readings = $derived(profit?.readings ?? []);
    /** The categories of sales the key of the account `id` lacks. */
    const lackedOf = (id: number): string[] => {
        const account = data.accounts.find((candidate) => candidate.id === id);
        return account ? salesCategoriesLacked(account) : [];
    };
    /** What an account's money documents are doing, from the wyo server's answer (`ProfitAnswer.moneyReadings`). */
    const moneyOf = (id: number) => profit?.moneyReadings.find((reading) => reading.accountId === id);
    /** The categories the key of the account `id` lacks for the money documents; none when wyo does not read them. */
    const moneyLackedOf = (id: number): string[] => {
        const account = data.accounts.find((candidate) => candidate.id === id);
        return account && moneyOf(id)?.reads ? moneyCategoriesLacked(account) : [];
    };
    /**
     * The categories the key of the account `id` lacks for the advertising, of those its reading of the advertising names; none
     * when wyo does not read it (Plan 12, Plan 13).
     */
    const advertisingLackedOf = (id: number): string[] => {
        const account = data.accounts.find((candidate) => candidate.id === id);
        const advertising = profit?.advertisingReadings.find((reading) => reading.accountId === id && reading.reads);
        return account && advertising
            ? advertisingCategoriesLacked({ missingCategories: account.missingCategories, advertising })
            : [];
    };
    /**
     * The accounts whose money comes in a file the owner loads, from the wyo server's readings (`loadsFile`) — never from a
     * marketplace's name: a report may be loaded into them, and their cards hold the button.
     */
    const fileAccounts = $derived(profit?.moneyReadings.filter((reading) => reading.loadsFile === true) ?? []);
    const reportAccountsOf = (code: string): IReportAccount[] =>
        fileAccounts
            .filter((reading) => reading.marketplace === code)
            .map((reading) => ({ id: reading.accountId, name: reading.accountName, marketplace: code }));
    const reportFrom = $derived([...new Set(fileAccounts.map((reading) => reading.marketplace))]);
    const nothingRead = $derived(
        readings.some((reading) => reading.reads) && readings.every((reading) => !reading.read)
    );
    const business = $derived(profit?.business);
    const periodEmpty = $derived(
        business !== undefined && business.sold + business.returned + business.refused === 0 && business.revenue === 0
    );
    /** Where the period's amounts come from: all from the money documents, or some from them and some from the quick lists. */
    const stage = $derived(
        business?.final && !business.preliminary ? 'final' : business?.final && business.preliminary ? 'partly' : null
    );
    const countedBy = $derived(profit?.marketplaces.map((marketplace) => marketplace.marketplace) ?? []);

    const productFilterWords = (value: string) => t(`profit.filter.products.${value}`, lang);
    const chips = $derived(
        filterChips(page.url, [
            { key: 'q', label: data.filter.q ? t('profit.chip.q', lang, { value: data.filter.q }) : null },
            {
                key: 'filter',
                label:
                    data.tab === 'products' && data.filter.filter !== ''
                        ? t('profit.chip.filter', lang, { value: productFilterWords(data.filter.filter) })
                        : null
            },
            {
                key: 'kind',
                label:
                    data.tab === 'sales' && data.filter.kind !== ''
                        ? t('profit.chip.kind', lang, { value: t(`sales.kind.${data.filter.kind}`, lang) })
                        : null
            }
        ])
    );
    const resetHref = $derived(addressWith(page.url, { q: null, filter: null, kind: null }));
    const any = t('app.list.any', lang);

    const productRowHref = (item: TProfitProduct) =>
        addressWith(page.url, { row: item.product.id }, { keep: ['page'] });
    const saleRowHref = (sale: TSale) => addressWith(page.url, { row: String(sale.id) }, { keep: ['page'] });
    const closeHref = $derived(addressWith(page.url, { row: null }, { keep: ['page'] }));

    /**
     * The product whose cost price was just kept in the open details. A product priced while the list shows «Без себестоимости»
     * leaves that list when the page reads it again, and its details must not vanish with the answer «Себестоимость сохранена»
     * in them: they keep showing the product, with the prices the wyo server stored, until the person closes them.
     */
    let kept = $state<TProfitProduct | null>(null);
    function keepProduct(item: TProfitProduct, product: TCostPriceProduct): void {
        kept = { ...item, product };
        void invalidateAll();
    }
    const openedProduct = (id: string): TProfitProduct | undefined =>
        data.products?.products.find((item) => item.product.id === id) ?? (kept?.product.id === id ? kept : undefined);

    /**
     * The campaigns of the product open in the details («Реклама этого товара», Plan 12). The load reads them when the address
     * names the product (a reload, a copied link). A press on a row opens the details without loading the page again
     * (`RowDetailsPanel`), so the page's data has none for it: they are read here, once for each product and period pressed.
     * While they are read the section is not drawn.
     */
    let pressedCampaigns = $state<{ key: string; list: TAdvertisingCampaignList | null } | null>(null);
    const pressedProduct = $derived(
        data.tab === 'products' && page.state.details?.param === 'row' ? page.state.details.id : null
    );
    const campaignsKey = (id: string) => `${id} ${data.filter.from} ${data.filter.to}`;
    /** The product the address opened on «По товарам», whose campaigns the load read; null for a sale or nothing opened. */
    const openedProductId = $derived(data.opened && 'product' in data.opened ? data.opened.product.id : null);

    $effect(() => {
        const id = pressedProduct;
        if (id === null || openedProductId === id) return;
        const key = campaignsKey(id);
        if (untrack(() => pressedCampaigns?.key) === key) return;
        pressedCampaigns = null;
        void api
            .get<TAdvertisingCampaignList>(
                apiListPath('/api/v1/advertising/campaigns', {
                    from: data.filter.from,
                    to: data.filter.to,
                    product: id
                })
            )
            .then((answer) => {
                if (pressedProduct === id) pressedCampaigns = { key, list: answer.ok ? answer.data : null };
            });
    });

    function campaignsOfProduct(id: string): TAdvertisingCampaignList | null | undefined {
        if (openedProductId === id) return data.campaigns;
        return pressedCampaigns?.key === campaignsKey(id) ? pressedCampaigns.list : undefined;
    }

    const listed = $derived(data.tab === 'products' ? data.products : data.tab === 'sales' ? data.sales : null);
    const rowCount = $derived(
        data.tab === 'products' ? (data.products?.products.length ?? 0) : (data.sales?.sales.length ?? 0)
    );

    let cancelRereads: (() => void) | undefined;
    function refreshed(): void {
        cancelRereads?.();
        cancelRereads = rereadAfterRefresh(() => void invalidateAll());
    }
    onDestroy(() => cancelRereads?.());
</script>

{#snippet searchBox()}
    <FilterSection {lang} id="profit-filter" {chips} {resetHref} help={t('profit.filter.help', lang)}>
        <GuardedForm
            method="GET"
            id="profit-filter-form"
            superform={{ enhance, submitting }}
            dataTest="profit-filter-form"
        >
            <Stack>
                <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    <Field
                        label={t('profit.filter.q', lang)}
                        help={t(
                            data.tab === 'sales' ? 'profit.filter.q.sales.help' : 'profit.filter.q.products.help',
                            lang
                        )}
                        for="profit-filter-q"
                        error={tError($filterErrors.q, lang)}
                    >
                        <TextBox
                            id="profit-filter-q"
                            type="search"
                            name="q"
                            bind:value={$filters.q}
                            invalid={Boolean($filterErrors.q)}
                            dataTest="profit-filter-q"
                        />
                    </Field>
                    {#if data.tab === 'products'}
                        <Field
                            label={t('profit.filter.products', lang)}
                            help={t('profit.filter.products.help', lang)}
                            for="profit-filter-products"
                        >
                            <SelectBox
                                id="profit-filter-products"
                                name="filter"
                                bind:value={$filters.filter}
                                blank={t('profit.filter.products.sold', lang)}
                                options={PROFIT_PRODUCT_FILTERS.filter((value) => value !== 'sold').map((value) => ({
                                    value,
                                    label: productFilterWords(value)
                                }))}
                                dataTest="profit-filter-products"
                            />
                        </Field>
                    {:else}
                        <Field
                            label={t('profit.filter.kind', lang)}
                            help={t('profit.filter.kind.help', lang)}
                            for="profit-filter-kind"
                        >
                            <SelectBox
                                id="profit-filter-kind"
                                name="kind"
                                bind:value={$filters.kind}
                                blank={any}
                                options={SALE_KINDS.map((kind) => ({
                                    value: kind,
                                    label: t(`sales.kind.${kind}`, lang)
                                }))}
                                dataTest="profit-filter-kind"
                            />
                        </Field>
                    {/if}
                </div>
                <FormButtons>
                    <Button type="submit" variant="secondary" dataTest="profit-filter-apply">
                        {t('profit.filter.apply', lang)}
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
            dataTest="profit-pagination"
            onNavigate={(next) => goto(addressWith(page.url, { page: String(next) }, { keep: ['page'] }))}
        />
    {/if}
{/snippet}

<Stack as="section" dataTest="profit">
    <PageHeading
        title={t('profit.title', lang)}
        help={t('profit.help', lang)}
        headingTestId="profit-heading"
        helpTestId="profit-help"
    >
        {#snippet actions()}
            <RefreshButton {lang} scope="sales" refresh={profit?.refresh ?? {}} {canRefresh} onRefreshed={refreshed} />
        {/snippet}
    </PageHeading>
    <p class="text-sm text-ink-700" data-test="profit-intro">{t('profit.intro', lang)}</p>

    {#if data.refusal}
        <NoteBox tone="error" role="alert" dataTest="profit-refusal">{t(refusalKey(data.refusal), lang)}</NoteBox>
        <div>
            <Button variant="secondary" dataTest="profit-retry" onclick={() => invalidateAll()}>
                {t('common.retry', lang)}
            </Button>
        </div>
    {:else if data.accounts.length === 0 && profit === null}
        <EmptyState message={t('profit.empty.noAccounts', lang)} dataTest="profit-empty-no-accounts">
            <Button href={localizePath('/marketplaces', lang)} variant="secondary" dataTest="profit-open-marketplaces">
                {t('profit.empty.openMarketplaces', lang)}
            </Button>
        </EmptyState>
    {:else if profit}
        {#if data.accounts.length === 0}
            <EmptyState message={t('profit.empty.noAccounts', lang)} dataTest="profit-empty-no-accounts">
                <Button
                    href={localizePath('/marketplaces', lang)}
                    variant="secondary"
                    dataTest="profit-open-marketplaces"
                >
                    {t('profit.empty.openMarketplaces', lang)}
                </Button>
            </EmptyState>
        {:else}
            <PeriodPicker
                {lang}
                url={page.url}
                from={profit.from}
                to={profit.to}
                today={now}
                dataTest="profit-period"
            />

            {#each readings as reading (reading.accountId)}
                {@const lacked = reading.reads ? lackedOf(reading.accountId) : []}
                {@const money = moneyOf(reading.accountId)}
                <!-- A category both the money documents and the advertising need is named once. -->
                {@const missing = [
                    ...new Set([
                        ...lacked,
                        ...moneyLackedOf(reading.accountId),
                        ...advertisingLackedOf(reading.accountId)
                    ])
                ]}
                {#if missing.length > 0}
                    <NoteBox tone="warning" dataTest="profit-note-missing-{reading.accountId}">
                        {t('profit.note.missing', lang, {
                            account: reading.accountName,
                            notes: missing
                                .map((category) => missingCategoryText(category, reading.marketplace, lang))
                                .join(' ')
                        })}
                    </NoteBox>
                {/if}
                {#if money?.loadsFile}
                    <!-- Its money comes in a file the owner loads: the card of its marketplace says what to load, and nothing is "not read". -->
                {:else if money && !money.reads}
                    <NoteBox tone="info" dataTest="profit-note-noMoneyReads-{reading.accountId}">
                        {t('profit.note.noMoneyReads', lang, { account: reading.accountName })}
                    </NoteBox>
                {:else if money?.historyStoppedCode || money?.historyStoppedText}
                    <NoteBox tone="warning" dataTest="profit-note-moneyStopped-{reading.accountId}">
                        {t('profit.note.moneyStopped', lang, {
                            account: reading.accountName,
                            text: money.historyStoppedText ?? money.historyStoppedCode ?? ''
                        })}
                    </NoteBox>
                {:else if money && !money.readAt && moneyLackedOf(reading.accountId).length === 0}
                    <NoteBox tone="info" dataTest="profit-note-moneyNotRead-{reading.accountId}">
                        {t('profit.note.moneyNotRead', lang, { account: reading.accountName })}
                    </NoteBox>
                {:else if money && money.historyBegun && !money.historyDone}
                    <NoteBox tone="info" dataTest="profit-note-moneyHistory-{reading.accountId}">
                        {tPlural('profit.note.moneyHistory', money.historyLeft, lang, { account: reading.accountName })}
                    </NoteBox>
                {/if}
                {#if !reading.reads}
                    <NoteBox tone="info" dataTest="profit-note-noReads-{reading.accountId}">
                        {t('profit.note.noReads', lang, { account: reading.accountName })}
                    </NoteBox>
                {:else if reading.historyStoppedCode || reading.historyStoppedText}
                    <NoteBox tone="warning" dataTest="profit-note-stopped-{reading.accountId}">
                        {t('profit.note.historyStopped', lang, {
                            account: reading.accountName,
                            text: reading.historyStoppedText ?? reading.historyStoppedCode ?? ''
                        })}
                    </NoteBox>
                {:else if reading.read && !reading.historyDone && reading.historyReadBackTo}
                    <NoteBox tone="info" dataTest="profit-note-history-{reading.accountId}">
                        {t('profit.note.history', lang, {
                            account: reading.accountName,
                            ...historyMonthOf(reading.historyReadBackTo, lang)
                        })}
                    </NoteBox>
                {:else if !reading.read && !nothingRead && lacked.length === 0}
                    <NoteBox tone="info" dataTest="profit-note-notRead-{reading.accountId}">
                        {t('profit.note.notRead', lang, { account: reading.accountName })}
                    </NoteBox>
                {/if}
            {/each}
            {#each profit.advertisingReadings.filter((reading) => reading.needsSecondKey) as reading (reading.accountId)}
                <NoteBox tone="info" dataTest="profit-note-needsSecondKey-{reading.accountId}">
                    {t('profit.note.needsSecondKey', lang, {
                        account: reading.accountName,
                        note: t(
                            accountTextKey('note', 'second_key.missing', reading.marketplace, lang) ??
                                'accounts.note.second_key.missing',
                            lang
                        )
                    })}
                    <a
                        href={localizePath('/marketplaces', lang)}
                        class="underline underline-offset-2"
                        data-test="profit-note-needsSecondKey-{reading.accountId}-link"
                    >
                        {t('profit.note.needsSecondKey.link', lang)}
                    </a>
                </NoteBox>
            {/each}

            <Tabs
                {tabs}
                activeTab={data.tab}
                variant="link"
                hrefOf={tabHref}
                ariaLabel={t('profit.tabs.label', lang)}
                dataTest="profit-tab"
            />

            {#if data.tab === 'marketplaces'}
                {#if nothingRead}
                    <EmptyState message={t('profit.empty.notRead', lang)} dataTest="profit-empty-not-read" />
                {:else if periodEmpty}
                    <EmptyState message={t('profit.empty.period', lang)} dataTest="profit-empty-period" />
                {:else}
                    {#if stage}
                        <NoteBox tone="info" dataTest="profit-stage-{stage}">{t(`profit.stage.${stage}`, lang)}</NoteBox
                        >
                    {/if}
                    <div class="grid gap-4 lg:grid-cols-2" data-test="profit-cards">
                        <ProfitTotals
                            {lang}
                            totals={profit.business}
                            taxRate={profit.taxRate}
                            taxBase={profit.taxBase}
                            chargeNames={profit.chargeNames}
                            {countedBy}
                            {productsHref}
                            {reportFrom}
                            dataTest="profit-business"
                        />
                        {#each profit.marketplaces as place (place.marketplace)}
                            <ProfitTotals
                                {lang}
                                marketplace={place.marketplace}
                                mark={markOf(place.marketplace)}
                                totals={place.totals}
                                taxRate={profit.taxRate}
                                taxBase={profit.taxBase}
                                chargeNames={profit.chargeNames}
                                countedBy={[place.marketplace]}
                                {productsHref}
                                reportAccounts={reportAccountsOf(place.marketplace)}
                                onLoaded={() => void invalidateAll()}
                                dataTest="profit-marketplace-{place.marketplace}"
                            />
                        {/each}
                    </div>
                {/if}
                <AdvertisingCampaignList {lang} list={data.campaigns} />
                <MoneyDocumentList
                    {lang}
                    list={data.documents}
                    fileAccounts={fileAccounts.map((reading) => reading.accountId)}
                    onChanged={() => void invalidateAll()}
                />
            {:else if data.tab === 'products'}
                <ProductValuesFile
                    {lang}
                    {today}
                    config={COST_PRICE_VALUES_FILE}
                    onImported={() => void invalidateAll()}
                />
                {@render searchBox()}
                {#if rowCount === 0 && chips.length > 0}
                    <EmptyState
                        message={t('profit.empty.filtered', lang, { filters: filtersInWords(chips, lang) })}
                        dataTest="profit-empty-filtered"
                    />
                {:else if data.products}
                    <ProfitProductTable
                        {lang}
                        products={data.products.products}
                        hrefOf={productRowHref}
                        dataTest="profit-products"
                    />
                {/if}
                {@render pages()}
            {:else}
                {@render searchBox()}
                {#if nothingRead}
                    <EmptyState message={t('profit.empty.notRead', lang)} dataTest="profit-empty-not-read" />
                {:else if rowCount === 0 && chips.length > 0}
                    <EmptyState
                        message={t('profit.empty.filtered', lang, { filters: filtersInWords(chips, lang) })}
                        dataTest="profit-empty-filtered"
                    />
                {:else if data.sales}
                    <SalesTable {lang} sales={data.sales.sales} hrefOf={saleRowHref} dataTest="profit-sales" />
                {/if}
                {@render pages()}
            {/if}
        {/if}
    {/if}

    {#if data.tab === 'products'}
        <RowDetailsPanel
            {lang}
            param="row"
            fromLoad={data.opened as TProfitProduct | null}
            idOf={(item: TProfitProduct) => item.product.id}
            pick={(loaded) => loaded.opened as TProfitProduct | null | undefined}
            refresh={openedProduct}
            listHref={closeHref}
            title={(item: TProfitProduct) =>
                t('profit.details.title', lang, {
                    product: item.product.name || item.product.article || item.product.id
                })}
            dataTest="profit-details"
        >
            {#snippet children(item: TProfitProduct)}
                {#if profit}
                    <ProfitProductDetails
                        {lang}
                        {item}
                        marketplaces={data.marketplaces}
                        taxRate={profit.taxRate}
                        chargeNames={data.products?.chargeNames ?? []}
                        {today}
                        campaigns={campaignsOfProduct(item.product.id)}
                        onSaved={(product) => keepProduct(item, product)}
                        dataTest="profit-details-product"
                    />
                {/if}
            {/snippet}
        </RowDetailsPanel>
    {:else if data.tab === 'sales'}
        <RowDetailsPanel
            {lang}
            param="row"
            fromLoad={data.opened as TSale | null}
            idOf={(sale: TSale) => String(sale.id)}
            pick={(loaded) => loaded.opened as TSale | null | undefined}
            refresh={(id) => data.sales?.sales.find((sale) => String(sale.id) === id)}
            listHref={closeHref}
            title={(sale: TSale) => t('sales.details.title', lang, { number: sale.number })}
            dataTest="profit-details"
        >
            {#snippet children(sale: TSale)}
                <SaleDetails {lang} {sale} chargeNames={profit?.chargeNames ?? []} dataTest="profit-details-sale" />
            {/snippet}
        </RowDetailsPanel>
    {/if}
</Stack>
