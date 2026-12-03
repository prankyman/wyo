<script lang="ts">
    import { Combobox } from 'bits-ui';
    import { pushState } from '$app/navigation';
    import { page } from '$app/state';
    import { getLocale, t } from '$lib/i18n/i18n';
    import CaretDownIcon from 'phosphor-svelte/lib/CaretDown';
    import XIcon from 'phosphor-svelte/lib/XIcon';
    import { onMount } from 'svelte';
    import Button from './Button.svelte';
    import ModalWindow from './ModalWindow.svelte';
    import { FOCUS_RING, PRESS_FEEDBACK } from './press';
    import { filterComboboxItems } from './combobox-filter';
    import { cn } from '$lib/utils/cn';
    import { INPUT_CLASS, INVALID_CLASS } from './field-classes';
    import type { IComboboxItem, IComboboxProps } from './types';

    let {
        items,
        value = $bindable(''),
        name,
        id,
        placeholder = '',
        searchPlaceholder,
        emptyText = '',
        disabled = false,
        invalid = false,
        'data-test': dataTest,
        ariaLabel,
        onSearch,
        openAsYouType = false,
        onSelect,
        onEnter,
        inputClass = '',
        showCaret = true,
        loading = false
    }: IComboboxProps = $props();

    let open = $state(false);
    let search = $state('');
    let inputText = $state('');
    // The person moved the highlight with the arrow keys since they last typed: only then is the highlighted match their choice.
    let movedHighlight = false;

    const selected = $derived(items.find((item) => item.value === value));

    function itemDisplay(item: IComboboxItem): string {
        return item.sublabel ? `${item.label} / ${item.sublabel}` : item.label;
    }

    const displayValue = $derived(selected ? itemDisplay(selected) : '');

    const filtered = $derived.by(() => {
        if (onSearch) return items;
        return filterComboboxItems(items, search);
    });

    $effect.pre(() => {
        if (!open) {
            inputText = displayValue;
            search = '';
        }
    });

    function testId(suffix: string): string | undefined {
        return dataTest ? `${dataTest}-${suffix}` : undefined;
    }

    function handleSelect(v: string) {
        if (!v) return;
        const item = items.find((i) => i.value === v);
        onSelect?.(v, item ? itemDisplay(item) : v);
    }

    function callInputHandler(props: Record<string, unknown>, name: string, e: Event) {
        const handler = props[name];
        if (typeof handler === 'function') {
            (handler as (e: Event) => void)(e);
        }
    }

    // On a touch screen the field is a button that opens a sheet from the bottom; only a clean tap opens it (a button's click
    // never fires on a scroll), and the keyboard rises only when the sheet's search box is tapped. The phone's «назад» closes
    // the sheet (a shallow history entry).
    let touch = $state(false);
    let sheetOpen = $state(false);
    const sheetId = `combobox-sheet-${Math.random().toString(36).slice(2)}`;

    onMount(() => {
        if (typeof window.matchMedia !== 'function') return;
        const coarse = window.matchMedia('(pointer: coarse)');
        touch = coarse.matches;
        const onChange = (e: MediaQueryListEvent) => (touch = e.matches);
        coarse.addEventListener('change', onChange);
        return () => coarse.removeEventListener('change', onChange);
    });

    function openSheet() {
        if (disabled) return;
        search = '';
        onSearch?.('');
        sheetOpen = true;
        // The page's own entry stays under the sheet's (an open side panel's `details`): dropped, the panel put it back over the
        // sheet's and the sheet lost its entry. A plain copy: the browser stores the entry by copying it.
        pushState('', { ...$state.snapshot(page.state), comboboxSheet: sheetId });
    }

    /**
     * Closes the sheet; the promise settles once its history entry is gone. A choice is handed over only then: a page that
     * navigates on a choice (a finder that filters its list) would otherwise have its navigation cancelled by the sheet's own
     * step back in the history.
     */
    function closeSheet(): Promise<void> {
        sheetOpen = false;
        return leaveHistory();
    }

    function pick(item: IComboboxItem) {
        value = item.value;
        void closeSheet().then(() => handleSelect(item.value));
    }

    // «Назад» on the phone (a browser step through the history) closes the sheet. A page that navigates by itself while the
    // sheet is open — a search that re-asks the server through `goto` — does NOT: it sends no `popstate`, so the sheet stays
    // (the sheet would otherwise flash and vanish, because the page's own `goto` wiped its entry).
    $effect(() => {
        if (!sheetOpen) return;
        const onBack = () => {
            sheetOpen = false;
        };
        window.addEventListener('popstate', onBack);
        return () => window.removeEventListener('popstate', onBack);
    });

    // The sheet's history entry goes when the sheet closes by itself (Escape, the backdrop) or by a pick or the ✕.
    function leaveHistory(): Promise<void> {
        if (page.state.comboboxSheet !== sheetId) return Promise.resolve();
        return new Promise((resolve) => {
            // The router handles the same `popstate` first; the choice follows on the next turn. A browser that never
            // answers (none known) still gets the choice after a second.
            const done = () => {
                clearTimeout(fallback);
                window.removeEventListener('popstate', done);
                setTimeout(resolve, 0);
            };
            const fallback = setTimeout(done, 1000);
            window.addEventListener('popstate', done);
            history.back();
        });
    }
</script>

{#if name}
    <input type="hidden" {name} {value} data-test={testId('hidden-input')} />
{/if}

{#if touch}
    <button
        type="button"
        {id}
        {disabled}
        aria-label={ariaLabel}
        aria-haspopup="dialog"
        data-test={testId('trigger')}
        onclick={openSheet}
        class={cn(INPUT_CLASS, 'relative py-2.5 pr-12 text-left', invalid && INVALID_CLASS, FOCUS_RING, inputClass)}
    >
        {#if selected}{displayValue}{:else}<span class="text-ink-400">{placeholder}</span>{/if}
        {#if showCaret}
            <span class="absolute inset-y-0 right-0 flex w-11 items-center justify-center" aria-hidden="true">
                <CaretDownIcon class="size-3.5 shrink-0 opacity-50" />
            </span>
        {/if}
    </button>
    <ModalWindow
        bind:open={sheetOpen}
        frame="none"
        placement="sheet"
        closeOnBackdrop
        ariaLabel={ariaLabel ?? placeholder}
        dataTest={testId('sheet')}
        onClose={leaveHistory}
        class="items-end"
    >
        <div class="flex h-[85dvh] w-full flex-col rounded-t-xl bg-white shadow-xl">
            <!-- The ✕ comes first in the page's order (shown on the right), so the window's focus lands on it, not on the
                 search box: the keyboard rises only when the search box is tapped. -->
            <div class="flex flex-row-reverse items-center gap-2 border-b border-ink-200 p-3">
                <Button
                    variant="ghost"
                    onclick={closeSheet}
                    ariaLabel={t('common.close', getLocale())}
                    dataTest={testId('sheet-close')}
                >
                    {#snippet icon()}<XIcon class="size-6" aria-hidden="true" />{/snippet}
                </Button>
                <input
                    type="search"
                    enterkeyhint="search"
                    autocomplete="off"
                    value={search}
                    placeholder={searchPlaceholder ?? t('app.combobox.search', getLocale())}
                    data-test={testId('sheet-search')}
                    class="min-h-11 min-w-0 flex-1 rounded border border-ink-300 px-3 text-base text-ink-900 focus:border-brand-600 focus:outline-none"
                    oninput={(e: Event & { currentTarget: HTMLInputElement }) => {
                        search = e.currentTarget.value;
                        onSearch?.(search);
                    }}
                    onkeydown={(e: KeyboardEvent) => {
                        if (e.key === 'Enter' && !e.isComposing) {
                            e.preventDefault();
                            // With `onEnter` Enter searches by the typed text, as the computer's list does: a single match
                            // that happened to arrive before the key is not a choice the person made.
                            if (onEnter) {
                                const typed = search;
                                void closeSheet().then(() => onEnter(typed));
                            } else if (filtered.length === 1) pick(filtered[0]);
                        }
                    }}
                />
            </div>
            {#if loading}
                <div aria-hidden="true" class="h-1 overflow-hidden bg-brand-100">
                    <div class="combobox-loading-runner h-full w-1/3 bg-brand-500"></div>
                </div>
            {/if}
            <div class="flex-1 overflow-y-auto overscroll-contain">
                {#if filtered.length === 0 && !loading}
                    <div data-test={testId('empty')} class="p-4 text-sm text-ink-500">{emptyText}</div>
                {:else}
                    {#each filtered as item (item.value)}
                        <button
                            type="button"
                            data-test={testId(`option-${item.value}`)}
                            class="block min-h-12 w-full border-b border-ink-100 px-4 py-3 text-left {PRESS_FEEDBACK} {FOCUS_RING} {item.value ===
                            value
                                ? 'bg-ink-100'
                                : ''}"
                            onclick={() => pick(item)}
                        >
                            <span class="text-sm text-ink-900">{item.label}</span>
                            {#if item.sublabel}
                                <span class="ml-2 text-xs text-ink-500">{item.sublabel}</span>
                            {/if}
                        </button>
                    {/each}
                {/if}
            </div>
        </div>
    </ModalWindow>
{:else}
    <!--
    A 44 px tall box by default and a caret that is a 44 px wide tap target of its own (WCAG 2.5.5); the text keeps `pr-12`
    clear of the caret. A screen's `inputClass` comes last, so it can still make the box taller or change its look.
-->
    <Combobox.Root type="single" bind:value bind:open {disabled} onValueChange={handleSelect}>
        <div class="relative w-full">
            <Combobox.Input
                {id}
                data-test={testId('trigger')}
                {placeholder}
                onclick={() => (open = true)}
                class={cn(INPUT_CLASS, 'py-2.5 pr-12', invalid && INVALID_CLASS, inputClass)}
            >
                {#snippet child({ props })}
                    {@const inputProps = props as Record<string, unknown>}
                    <input
                        {...inputProps}
                        value={inputText}
                        placeholder={selected ? undefined : placeholder}
                        aria-label={ariaLabel}
                        aria-invalid={invalid || undefined}
                        oninput={(e: Event & { currentTarget: HTMLInputElement }) => {
                            const v = e.currentTarget.value;
                            inputText = v;
                            search = v;
                            movedHighlight = false;
                            if (openAsYouType) open = true;
                            onSearch?.(v);
                            callInputHandler(inputProps, 'oninput', e);
                        }}
                        onfocus={(e: Event & { currentTarget: HTMLInputElement }) => {
                            // Opening with an existing selection must let the next keystroke
                            // replace it outright, not insert into the middle of the old label.
                            e.currentTarget.select();
                            callInputHandler(inputProps, 'onfocus', e);
                        }}
                        onkeydown={(e: KeyboardEvent) => {
                            if (e.key === 'ArrowDown' || e.key === 'ArrowUp') movedHighlight = true;
                            // With `onEnter`, Enter with nothing chosen is the typed text. The list highlights its first match by
                            // itself once the matches have arrived, and bits-ui's own handler would take that match on Enter — which
                            // is not a choice the person made. Only a highlight moved with the arrow keys is taken.
                            const typedText =
                                e.key === 'Enter' && !e.isComposing && value === '' && onEnter && !movedHighlight;
                            if (typedText) {
                                e.preventDefault();
                                open = false;
                            } else {
                                callInputHandler(inputProps, 'onkeydown', e);
                            }
                            if (e.key === 'Enter' && !e.isComposing && value === '' && onEnter) {
                                onEnter(search);
                            }
                        }}
                    />
                {/snippet}
            </Combobox.Input>
            {#if showCaret}
                <Combobox.Trigger
                    class="absolute inset-y-0 right-0 flex w-11 items-center justify-center"
                    data-test={testId('caret')}
                >
                    <CaretDownIcon class="size-3.5 shrink-0 opacity-50" />
                </Combobox.Trigger>
            {/if}
        </div>
        <!-- z-[65]: over the side panel (`ModalWindow` layer `bar`, z-60), so a picker inside a panel's form can be chosen from (the
             list would sit under the panel at z-50 and no option could be pressed). -->
        <Combobox.Portal>
            <Combobox.Content
                side="bottom"
                align="start"
                sideOffset={4}
                data-test={testId('content')}
                class="w-(--bits-combobox-anchor-width) rounded border border-ink-300 bg-white shadow-md z-[65] p-0"
            >
                <!-- The same running bar as a page change (PageChangeGuard.svelte), along the top of the list while it is searched. -->
                {#if loading}
                    <div aria-hidden="true" class="h-1 overflow-hidden bg-brand-100" data-test={testId('loading')}>
                        <div class="combobox-loading-runner h-full w-1/3 bg-brand-500"></div>
                    </div>
                {/if}
                <div class="h-72 overflow-y-auto px-3 py-2 text-sm cursor-pointer">
                    {#if filtered.length === 0 && loading}
                        <!-- Nothing to say yet: «not found» would be wrong while the answer is on its way. -->
                    {:else if filtered.length === 0}
                        <div data-test={testId('empty')} class="text-sm text-ink-500">{emptyText}</div>
                    {:else}
                        {#each filtered as item (item.value)}
                            <Combobox.Item
                                value={item.value}
                                label={itemDisplay(item)}
                                data-test={testId(`option-${item.value}`)}
                                class="block min-h-9 data-highlighted:bg-ink-100 px-1 py-2"
                            >
                                <span class="text-sm text-ink-900">{item.label}</span>
                                {#if item.sublabel}
                                    <span
                                        data-test={testId(`option-${item.value}-sublabel`)}
                                        class="ml-2 text-xs text-ink-500">{item.sublabel}</span
                                    >
                                {/if}
                            </Combobox.Item>
                        {/each}
                    {/if}
                </div>
            </Combobox.Content>
        </Combobox.Portal>
    </Combobox.Root>
{/if}

<style>
    .combobox-loading-runner {
        animation: combobox-loading-run 1.1s ease-in-out infinite;
    }

    @keyframes combobox-loading-run {
        from {
            transform: translateX(-100%);
        }
        to {
            transform: translateX(300%);
        }
    }

    /* Less motion asked for: a still bar says the same without sweeping across the list. */
    @media (prefers-reduced-motion: reduce) {
        .combobox-loading-runner {
            width: 100%;
            animation: none;
            opacity: 0.6;
        }
    }
</style>
