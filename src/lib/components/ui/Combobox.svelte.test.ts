import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { pushState } from '$app/navigation';
import { page, resetPage } from '$test/support/page-state.svelte';
import { stubHistoryBack } from '$test/support/navigation';
import Combobox from './Combobox.svelte';
import type { IComboboxItem } from './types';

// The touch screen's sheet reads `page.state` (the shallow history entry its `pushState` wrote) and `Button` reads `navigating`.
vi.mock('$app/state', async () => {
    const state = await import('$test/support/page-state.svelte');
    return { page: state.page, navigating: state.navigating };
});
vi.mock('$app/navigation', async () => (await import('$test/support/navigation')).pageStateNavigationModule);

const items: IComboboxItem[] = [
    { value: 'cat1', label: 'Leggings', sublabel: 'Knitwear' },
    { value: 'cat2', label: 'Leggings', sublabel: 'Trousers & Pants' },
    { value: 'cat3', label: 'Jumpers' }
];

function renderCombobox(props: Partial<Record<keyof import('./types').IComboboxProps, unknown>> = {}) {
    return render(Combobox, {
        props: {
            items,
            value: '',
            placeholder: 'Select category',
            searchPlaceholder: 'Search',
            emptyText: 'No results',
            'data-test': 'combo',
            ...props
        } as import('./types').IComboboxProps
    });
}

describe('Combobox', () => {
    it('renders a real input trigger, not a button', () => {
        renderCombobox();

        const trigger = screen.getByTestId('combo-trigger');
        expect(trigger.tagName).toBe('INPUT');
        expect(trigger).toHaveAttribute('role', 'combobox');
        expect(screen.getByTestId('combo-caret')).toBeInTheDocument();
    });

    it('renders the placeholder when nothing is selected', () => {
        renderCombobox({ placeholder: 'Select category' });

        expect(screen.getByTestId('combo-trigger')).toHaveAttribute('placeholder', 'Select category');
    });

    it('opens the list and shows all items on trigger click', async () => {
        renderCombobox();

        await fireEvent.click(screen.getByTestId('combo-trigger'));

        expect(await screen.findByTestId('combo-option-cat1')).toBeInTheDocument();
        expect(screen.getByTestId('combo-option-cat2')).toBeInTheDocument();
        expect(screen.getByTestId('combo-option-cat3')).toBeInTheDocument();
    });

    it('draws the open list above a side panel (z-60), so a picker inside a panel can be chosen from', async () => {
        renderCombobox();

        await fireEvent.click(screen.getByTestId('combo-trigger'));

        expect(await screen.findByTestId('combo-content')).toHaveClass('z-[65]');
    });

    it('shows a dim sublabel only for items that have one', async () => {
        renderCombobox();

        await fireEvent.click(screen.getByTestId('combo-trigger'));

        expect(within(screen.getByTestId('combo-option-cat1')).getByText('Knitwear')).toBeInTheDocument();
        expect(within(screen.getByTestId('combo-option-cat2')).getByText('Trousers & Pants')).toBeInTheDocument();
        expect(screen.queryByTestId('combo-option-cat3-sublabel')).not.toBeInTheDocument();
    });

    it('filters the list by typed query across label and sublabel', async () => {
        renderCombobox();

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.click(trigger);
        await fireEvent.input(trigger, { target: { value: 'trousers' } });

        expect(screen.getByTestId('combo-option-cat2')).toBeInTheDocument();
        expect(screen.queryByTestId('combo-option-cat1')).not.toBeInTheDocument();
        expect(screen.queryByTestId('combo-option-cat3')).not.toBeInTheDocument();
    });

    it('shows emptyText when no item matches the query', async () => {
        renderCombobox();

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.click(trigger);
        await fireEvent.input(trigger, { target: { value: 'zzzznope' } });

        expect(await screen.findByTestId('combo-empty')).toHaveTextContent('No results');
    });

    it('selecting an item updates the bound value, hidden input and the input trigger text', async () => {
        const { component } = renderCombobox({
            value: '',
            name: 'categoryId'
        });

        await fireEvent.click(screen.getByTestId('combo-trigger'));
        const option = screen.getByTestId('combo-option-cat2');
        await fireEvent.pointerDown(option);
        await fireEvent.pointerUp(option);

        const hidden = screen.getByTestId('combo-hidden-input') as HTMLInputElement;
        const trigger = screen.getByTestId('combo-trigger') as HTMLInputElement;

        expect(hidden.value).toBe('cat2');
        expect(hidden.name).toBe('categoryId');
        expect(trigger.value).toBe('Leggings / Trousers & Pants');
        expect(component).toBeTruthy();
    });

    it('renders no hidden input when name is not provided', () => {
        renderCombobox({ value: 'cat3' });

        expect(screen.queryByTestId('combo-hidden-input')).not.toBeInTheDocument();
    });

    it('disables the trigger but still emits the hidden input with the current value', () => {
        renderCombobox({
            value: 'cat3',
            name: 'categoryId',
            disabled: true
        });

        expect(screen.getByTestId('combo-trigger')).toBeDisabled();
        const hidden = screen.getByTestId('combo-hidden-input') as HTMLInputElement;
        expect(hidden.value).toBe('cat3');
    });

    it('keyboard ArrowDown and Enter selects the first item', async () => {
        renderCombobox({ name: 'categoryId' });

        const trigger = screen.getByTestId('combo-trigger') as HTMLInputElement;
        trigger.focus();

        await fireEvent.keyDown(trigger, { key: 'ArrowDown' });
        await fireEvent.keyDown(trigger, { key: 'Enter' });

        const hidden = screen.getByTestId('combo-hidden-input') as HTMLInputElement;
        expect(hidden.value).toBe('cat1');
        expect(trigger.value).toBe('Leggings / Knitwear');
    });

    it('Escape closes the list without changing the value', async () => {
        renderCombobox({ value: '', name: 'categoryId' });

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.click(trigger);
        expect(await screen.findByTestId('combo-content')).toBeInTheDocument();

        await fireEvent.keyDown(trigger, { key: 'Escape' });

        expect(screen.queryByTestId('combo-content')).not.toBeInTheDocument();
        const hidden = screen.getByTestId('combo-hidden-input') as HTMLInputElement;
        expect(hidden.value).toBe('');
    });

    it('renders the label and sublabel in the trigger for an initial value with a sublabel', () => {
        renderCombobox({ value: 'cat1' });

        expect((screen.getByTestId('combo-trigger') as HTMLInputElement).value).toBe('Leggings / Knitwear');
    });

    it('calls onSearch with the typed query and skips client-side filtering', async () => {
        const onSearch = vi.fn();
        // Deliberately pass a single item that does NOT match the typed query — if the
        // built-in client-side filter were still active, it would be hidden.
        renderCombobox({ items: [items[0]], onSearch });

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.click(trigger);
        await fireEvent.input(trigger, { target: { value: 'zzzznope' } });

        expect(onSearch).toHaveBeenCalledWith('zzzznope');
        expect(screen.getByTestId('combo-option-cat1')).toBeInTheDocument();
    });

    it('renders items supplied by the caller as-is when onSearch is provided, even without typing', async () => {
        renderCombobox({ items: [items[2]], onSearch: vi.fn() });

        await fireEvent.click(screen.getByTestId('combo-trigger'));

        expect(screen.getByTestId('combo-option-cat3')).toBeInTheDocument();
        expect(screen.queryByTestId('combo-option-cat1')).not.toBeInTheDocument();
    });

    it('runs a bar along the top of the open list while a search is under way, and says nothing is found only after', async () => {
        const { rerender } = renderCombobox({ items: [], onSearch: vi.fn(), loading: true });
        await fireEvent.click(screen.getByTestId('combo-trigger'));

        expect(screen.getByTestId('combo-loading')).toBeInTheDocument();
        expect(screen.queryByTestId('combo-empty')).not.toBeInTheDocument();

        await rerender({ loading: false });
        expect(screen.queryByTestId('combo-loading')).not.toBeInTheDocument();
        expect(screen.getByTestId('combo-empty')).toHaveTextContent('No results');
    });

    it('sets aria-label on the trigger when ariaLabel is provided', () => {
        renderCombobox({ ariaLabel: 'Choose a category' });

        expect(screen.getByTestId('combo-trigger')).toHaveAttribute('aria-label', 'Choose a category');
    });

    // The box is 44 px tall by default and its caret is a 44 px wide tap target, with the text kept clear of it. The sizes are
    // measured in a real browser by the phone sweep; here the markup that draws them is proven, because jsdom lays nothing out.
    it('is a 44 px tall box by default, its caret a 44 px wide tap target and the text kept clear of it', () => {
        renderCombobox();

        const trigger = screen.getByTestId('combo-trigger');
        expect(trigger).toHaveClass('min-h-11', 'pr-12');
        const caret = screen.getByTestId('combo-caret');
        expect(caret).toHaveClass('flex', 'w-11', 'items-center', 'justify-center');
        expect(caret).not.toHaveClass('px-3');
    });

    it('marks a refused value: a red border and aria-invalid on the typing field', () => {
        renderCombobox({ invalid: true });

        const trigger = screen.getByTestId('combo-trigger');
        expect(trigger).toHaveAttribute('aria-invalid', 'true');
        expect(trigger).toHaveClass('border-stop-600');
    });

    it('keeps the 44 px height when a screen adds classes of its own', () => {
        renderCombobox({ inputClass: 'bg-warn-50' });

        expect(screen.getByTestId('combo-trigger')).toHaveClass('min-h-11', 'bg-warn-50');
    });

    it('selects the existing trigger text on focus, so typing replaces it instead of inserting into it', async () => {
        renderCombobox({ value: 'cat1' });

        const trigger = screen.getByTestId('combo-trigger') as HTMLInputElement;
        expect(trigger.value).toBe('Leggings / Knitwear');

        await fireEvent.focus(trigger);
        // jsdom does not model visible text selection, but it does track selectionStart/End —
        // a full select() sets both to the string length, proving the whole value is selected.
        expect(trigger.selectionStart).toBe(0);
        expect(trigger.selectionEnd).toBe(trigger.value.length);
    });

    it('highlights an item on hover with a light gray background class', async () => {
        renderCombobox();

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.click(trigger);
        const option = screen.getByTestId('combo-option-cat1');
        await fireEvent.pointerMove(option);

        expect(option).toHaveAttribute('data-highlighted');
        expect(option.className).toContain('data-highlighted:bg-ink-100');
    });

    it('opens the list while typing when openAsYouType is true', async () => {
        renderCombobox({ openAsYouType: true, onSearch: vi.fn() });

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.input(trigger, { target: { value: 'le' } });

        expect(await screen.findByTestId('combo-content')).toBeInTheDocument();
    });

    it('does not open the list while typing when openAsYouType is false', async () => {
        renderCombobox();

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.input(trigger, { target: { value: 'le' } });

        expect(screen.queryByTestId('combo-content')).not.toBeInTheDocument();
    });

    it('calls onSelect with the selected value and label', async () => {
        const onSelect = vi.fn();
        renderCombobox({ onSelect });

        await fireEvent.click(screen.getByTestId('combo-trigger'));
        const option = screen.getByTestId('combo-option-cat2');
        await fireEvent.pointerDown(option);
        await fireEvent.pointerUp(option);

        expect(onSelect).toHaveBeenCalledWith('cat2', 'Leggings / Trousers & Pants');
    });

    it('calls onEnter with the typed query when Enter is pressed and no option is selected', async () => {
        const onEnter = vi.fn();
        renderCombobox({ items: [], openAsYouType: true, onEnter });

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.input(trigger, { target: { value: 'zzzznope' } });
        await fireEvent.keyDown(trigger, { key: 'Enter' });

        expect(onEnter).toHaveBeenCalledWith('zzzznope');
    });

    // A finder's rule: Enter with nothing chosen searches by the typed text. The list highlights its first match by itself once
    // it has arrived, and that is not the person's choice: Enter took the first suggestion instead of the text whenever the
    // suggestions came before the key.
    it('with onEnter, Enter searches by the typed text even when the list has already highlighted its first match by itself', async () => {
        const onEnter = vi.fn();
        const onSelect = vi.fn();
        renderCombobox({ openAsYouType: true, onEnter, onSelect });

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.input(trigger, { target: { value: 'leg' } });
        await waitFor(() => expect(screen.getByTestId('combo-option-cat1')).toHaveAttribute('data-highlighted'));
        await fireEvent.keyDown(trigger, { key: 'Enter' });

        expect(onEnter).toHaveBeenCalledWith('leg');
        expect(onEnter).toHaveBeenCalledTimes(1);
        expect(onSelect).not.toHaveBeenCalled();
    });

    it('with onEnter, Enter takes the highlighted match once the person moved the highlight with the arrow keys', async () => {
        const onEnter = vi.fn();
        const onSelect = vi.fn();
        renderCombobox({ openAsYouType: true, onEnter, onSelect });

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.input(trigger, { target: { value: 'leg' } });
        await waitFor(() => expect(screen.getByTestId('combo-option-cat1')).toHaveAttribute('data-highlighted'));
        await fireEvent.keyDown(trigger, { key: 'ArrowDown' });
        await waitFor(() => expect(screen.getByTestId('combo-option-cat2')).toHaveAttribute('data-highlighted'));
        await fireEvent.keyDown(trigger, { key: 'Enter' });

        expect(onSelect).toHaveBeenCalledWith('cat2', 'Leggings / Trousers & Pants');
        expect(onEnter).not.toHaveBeenCalled();
    });

    it('with onEnter, typing again after moving the highlight makes Enter search by the text again', async () => {
        const onEnter = vi.fn();
        const onSelect = vi.fn();
        renderCombobox({ openAsYouType: true, onEnter, onSelect });

        const trigger = screen.getByTestId('combo-trigger');
        await fireEvent.input(trigger, { target: { value: 'leg' } });
        await waitFor(() => expect(screen.getByTestId('combo-option-cat1')).toHaveAttribute('data-highlighted'));
        await fireEvent.keyDown(trigger, { key: 'ArrowDown' });
        await fireEvent.input(trigger, { target: { value: 'legg' } });
        await waitFor(() => expect(screen.getByTestId('combo-option-cat1')).toHaveAttribute('data-highlighted'));
        await fireEvent.keyDown(trigger, { key: 'Enter' });

        expect(onEnter).toHaveBeenCalledWith('legg');
        expect(onSelect).not.toHaveBeenCalled();
    });
});

/**
 * A stand-in for `window.matchMedia` that answers the touch screen query `(pointer: coarse)` with `coarse` and keeps the
 * `change` listener the component registers, so a test can fire the query changing.
 */
function stubPointer(coarse: boolean) {
    // One listener per query, as the browser keeps them: the window the sheet stands in also listens to «reduce motion»,
    // and a change of the pointer must reach the pointer's listener only.
    const listeners = new Map<string, (event: MediaQueryListEvent) => void>();
    const removeEventListener = vi.fn();
    const matchMedia = vi.fn((query: string) => ({
        matches: coarse && query === '(pointer: coarse)',
        media: query,
        addEventListener: vi.fn((_type: string, handler: (event: MediaQueryListEvent) => void) => {
            listeners.set(query, handler);
        }),
        removeEventListener
    }));
    vi.stubGlobal('matchMedia', matchMedia);
    return {
        matchMedia,
        removeEventListener,
        async change(matches: boolean) {
            listeners.get('(pointer: coarse)')?.({ matches } as MediaQueryListEvent);
            await tick();
        }
    };
}

async function openSheet() {
    await fireEvent.click(screen.getByTestId('combo-trigger'));
    return screen.getByTestId('combo-sheet');
}

describe('Combobox on a touch screen', () => {
    beforeEach(() => {
        vi.mocked(pushState).mockClear();
        stubPointer(true);
    });

    afterEach(() => {
        vi.unstubAllGlobals();
        vi.restoreAllMocks();
        resetPage();
        document.body.style.overflow = '';
    });

    it('draws a button with the placeholder, the field attributes and a caret instead of the typing field', () => {
        renderCombobox({ id: 'category', ariaLabel: 'Choose a category', name: 'categoryId' });

        const trigger = screen.getByTestId('combo-trigger');
        expect(trigger.tagName).toBe('BUTTON');
        expect(trigger).toHaveAttribute('type', 'button');
        expect(trigger).toHaveAttribute('id', 'category');
        expect(trigger).toHaveAttribute('aria-label', 'Choose a category');
        expect(trigger).toHaveAttribute('aria-haspopup', 'dialog');
        expect(trigger).toHaveTextContent('Select category');
        expect(trigger.querySelector('svg')).not.toBeNull();
        expect(screen.getByTestId('combo-hidden-input')).toHaveAttribute('name', 'categoryId');
        expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
    });

    it('marks a refused value on the button with the red border', () => {
        renderCombobox({ invalid: true });

        expect(screen.getByTestId('combo-trigger')).toHaveClass('border-stop-600');
    });

    it('shows the selected item as label / sublabel, without a caret when asked', () => {
        renderCombobox({ value: 'cat1', showCaret: false, inputClass: 'bg-warn-50' });

        const trigger = screen.getByTestId('combo-trigger');
        expect(trigger).toHaveTextContent('Leggings / Knitwear');
        expect(trigger).not.toHaveTextContent('Select category');
        expect(trigger.querySelector('svg')).toBeNull();
        expect(trigger).toHaveClass('bg-warn-50');
    });

    // A search box inside an open side panel, on a phone. The sheet's history entry dropped the panel's (`details`); the panel
    // put its own back over the sheet's, the sheet lost its entry, and the steps back that followed left the list for the page
    // before it.
    it('keeps the open panel in the history entry its sheet adds', async () => {
        const details = { param: 'new', id: 'order', value: { clientId: 'c1' }, loaded: { label: 'choices' } };
        page.state = { details };
        renderCombobox({ ariaLabel: 'Choose a category' });

        await openSheet();

        expect(pushState).toHaveBeenCalledWith('', {
            details,
            comboboxSheet: expect.stringMatching(/^combobox-sheet-/)
        });
        expect(page.state.details).toEqual(details);
    });

    it('does nothing on a tap while disabled', async () => {
        const onSearch = vi.fn();
        renderCombobox({ disabled: true, onSearch });

        const trigger = screen.getByTestId('combo-trigger');
        expect(trigger).toBeDisabled();
        await fireEvent.click(trigger);

        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();
        expect(pushState).not.toHaveBeenCalled();
        expect(onSearch).not.toHaveBeenCalled();
    });

    it('opens the sheet on a tap: history entry pushed, search cleared, page frozen, every control and option drawn', async () => {
        document.body.style.overflow = 'auto';
        const onSearch = vi.fn();
        renderCombobox({
            value: 'cat3',
            onSearch,
            searchPlaceholder: 'Find a category',
            ariaLabel: 'Choose a category'
        });

        const dialog = await openSheet();

        expect(pushState).toHaveBeenCalledWith('', { comboboxSheet: expect.stringMatching(/^combobox-sheet-/) });
        expect(page.state.comboboxSheet).toMatch(/^combobox-sheet-/);
        expect(onSearch).toHaveBeenCalledWith('');
        expect(document.body.style.overflow).toBe('hidden');
        expect(dialog).toHaveAttribute('role', 'dialog');
        expect(dialog).toHaveAttribute('aria-modal', 'true');
        expect(dialog).toHaveAttribute('aria-label', 'Choose a category');
        expect(screen.getByTestId('combo-sheet-search')).toHaveAttribute('placeholder', 'Find a category');
        expect(screen.getByTestId('combo-sheet-search')).toHaveValue('');
        expect(screen.getByTestId('combo-sheet-close')).toHaveAttribute('aria-label', 'Закрыть');
        // The options come as the caller gave them (onSearch set), the chosen one is highlighted.
        expect(within(screen.getByTestId('combo-option-cat1')).getByText('Knitwear')).toBeInTheDocument();
        expect(screen.getByTestId('combo-option-cat3')).toHaveClass('bg-ink-100');
        expect(screen.getByTestId('combo-option-cat1')).not.toHaveClass('bg-ink-100');
        expect(screen.getByTestId('combo-option-cat3').querySelectorAll('span')).toHaveLength(1);
        // The window's focus lands on the ✕ (first in the order), so the keyboard does not rise before the search box is tapped.
        await waitFor(() => expect(screen.getByTestId('combo-sheet-close')).toHaveFocus());
        expect(screen.getByTestId('combo-sheet-search')).not.toHaveFocus();
    });

    it('labels the dialog with the placeholder and the search box with the standard text when the caller gives neither', async () => {
        renderCombobox({ searchPlaceholder: undefined });

        const dialog = await openSheet();

        expect(dialog).toHaveAttribute('aria-label', 'Select category');
        expect(screen.getByTestId('combo-sheet-search')).toHaveAttribute('placeholder', 'Поиск');
    });

    it('filters the options by the typed text across label and sublabel, and says so when none match', async () => {
        renderCombobox();
        await openSheet();

        const search = screen.getByTestId('combo-sheet-search');
        await fireEvent.input(search, { target: { value: 'trousers' } });
        expect(screen.getByTestId('combo-option-cat2')).toBeInTheDocument();
        expect(screen.queryByTestId('combo-option-cat1')).not.toBeInTheDocument();
        expect(screen.queryByTestId('combo-option-cat3')).not.toBeInTheDocument();

        await fireEvent.input(search, { target: { value: 'zzzznope' } });
        expect(screen.getByTestId('combo-empty')).toHaveTextContent('No results');
    });

    it('with onSearch, passes the typed text on and shows the items as given; the running bar replaces the empty text while loading', async () => {
        const onSearch = vi.fn();
        const { rerender } = renderCombobox({ items: [items[0]], onSearch, loading: true });
        await openSheet();

        await fireEvent.input(screen.getByTestId('combo-sheet-search'), { target: { value: 'zzzznope' } });
        expect(onSearch).toHaveBeenLastCalledWith('zzzznope');
        expect(screen.getByTestId('combo-option-cat1')).toBeInTheDocument();
        expect(screen.getByTestId('combo-sheet').querySelector('.combobox-loading-runner')).not.toBeNull();

        await rerender({ items: [], loading: true });
        expect(screen.queryByTestId('combo-empty')).not.toBeInTheDocument();

        await rerender({ loading: false });
        expect(screen.getByTestId('combo-sheet').querySelector('.combobox-loading-runner')).toBeNull();
        expect(screen.getByTestId('combo-empty')).toHaveTextContent('No results');
    });

    it('picks an option: sets the value, tells onSelect the label, and goes back in history to close', async () => {
        const back = stubHistoryBack();
        const onSelect = vi.fn();
        renderCombobox({ name: 'categoryId', onSelect });
        await openSheet();

        await fireEvent.click(screen.getByTestId('combo-option-cat2'));
        await tick();

        expect(back).toHaveBeenCalledTimes(1);
        await vi.waitFor(() => expect(onSelect).toHaveBeenCalledWith('cat2', 'Leggings / Trousers & Pants'));
        expect(screen.getByTestId('combo-hidden-input')).toHaveValue('cat2');
        expect(screen.getByTestId('combo-trigger')).toHaveTextContent('Leggings / Trousers & Pants');
        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();
    });

    it('hands a choice over only after the sheet left the history, so a navigation it starts is not cancelled', async () => {
        const order: string[] = [];
        const back = vi.spyOn(history, 'back').mockImplementation(() => {
            order.push('back');
            page.state = {};
            setTimeout(() => {
                order.push('popstate');
                window.dispatchEvent(new PopStateEvent('popstate'));
            }, 20);
        });
        const onSelect = vi.fn(() => order.push('select'));
        renderCombobox({ onSelect });
        await openSheet();

        await fireEvent.click(screen.getByTestId('combo-option-cat2'));
        expect(onSelect).not.toHaveBeenCalled();
        await vi.waitFor(() => expect(onSelect).toHaveBeenCalled());
        expect(order).toEqual(['back', 'popstate', 'select']);
        back.mockRestore();
    });

    it('hands a choice over after a second when the browser never reports the step back', async () => {
        vi.useFakeTimers();
        const back = vi.spyOn(history, 'back').mockImplementation(() => undefined);
        const onSelect = vi.fn();
        try {
            renderCombobox({ onSelect });
            await openSheet();
            await fireEvent.click(screen.getByTestId('combo-option-cat2'));
            await vi.advanceTimersByTimeAsync(999);
            expect(onSelect).not.toHaveBeenCalled();
            await vi.advanceTimersByTimeAsync(2);
            expect(onSelect).toHaveBeenCalledWith('cat2', 'Leggings / Trousers & Pants');
        } finally {
            back.mockRestore();
            vi.useRealTimers();
        }
    });

    it('closes by the close button, by a tap on the backdrop and by Escape, each through the history, and gives the page its scroll back', async () => {
        const back = stubHistoryBack();
        document.body.style.overflow = 'auto';
        renderCombobox();

        await openSheet();
        expect(document.body.style.overflow).toBe('hidden');
        await fireEvent.click(screen.getByTestId('combo-sheet-close'));
        await tick();
        expect(back).toHaveBeenCalledTimes(1);
        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();
        expect(document.body.style.overflow).toBe('auto');

        // A tap on the window's own backdrop closes it; a tap inside the sheet does not.
        const dialog = await openSheet();
        await fireEvent.click(screen.getByTestId('combo-sheet-search'));
        expect(screen.getByTestId('combo-sheet')).toBeInTheDocument();
        await fireEvent.click(dialog);
        await tick();
        expect(back).toHaveBeenCalledTimes(2);
        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();

        await openSheet();
        await fireEvent.keyDown(window, { key: 'Escape' });
        await tick();
        expect(back).toHaveBeenCalledTimes(3);
        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();
        expect(document.body.style.overflow).toBe('auto');
    });

    it('closes the sheet on its own when its history entry is already gone', async () => {
        const back = stubHistoryBack();
        renderCombobox();
        await openSheet();

        // The entry goes and the close button is tapped before the page reacts to that.
        page.state = {};
        screen.getByTestId('combo-sheet-close').click();
        await tick();

        expect(back).not.toHaveBeenCalled();
        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();
    });

    it('closes the sheet when the phone back button steps through the history, and the page scrolls again', async () => {
        renderCombobox();
        await openSheet();
        expect(document.body.style.overflow).toBe('hidden');

        page.state = {};
        window.dispatchEvent(new PopStateEvent('popstate'));
        await tick();

        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();
        expect(document.body.style.overflow).toBe('');
    });

    it('keeps the sheet open when the page navigates by itself (its search goes through goto) and wipes the history entry', async () => {
        const onSearch = vi.fn();
        renderCombobox({ onSearch });
        await openSheet();

        // `goto` replaces the page's state and sends no `popstate`: only the phone's «назад» does that.
        page.state = {};
        await tick();
        await fireEvent.input(screen.getByTestId('combo-sheet-search'), { target: { value: 'jum' } });
        await tick();

        expect(screen.getByTestId('combo-sheet')).toBeInTheDocument();
        expect(document.body.style.overflow).toBe('hidden');
        expect(onSearch).toHaveBeenLastCalledWith('jum');
    });

    it('still closes by the close button after the page navigated under it, without stepping back in the history', async () => {
        const back = stubHistoryBack();
        renderCombobox();
        await openSheet();

        page.state = {};
        await tick();
        await fireEvent.click(screen.getByTestId('combo-sheet-close'));
        await tick();

        expect(back).not.toHaveBeenCalled();
        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();
        back.mockRestore();
    });

    // With `onEnter`, Enter on the phone's search box searches by the typed text, as the computer's list does — also when the
    // list holds a single match, which arrives before or after the key by chance. Only a picker without `onEnter` takes its
    // only match on Enter.
    it('with onEnter, Enter hands the typed text to onEnter and closes, with several matches or with one', async () => {
        const back = stubHistoryBack();
        const onSelect = vi.fn();
        const onEnter = vi.fn();
        renderCombobox({ onSelect, onEnter, name: 'categoryId' });
        await openSheet();
        const search = screen.getByTestId('combo-sheet-search');

        // Several matches and a key that is not Enter, or an Enter of a composing keyboard: nothing happens.
        await fireEvent.input(search, { target: { value: 'leg' } });
        await fireEvent.keyDown(search, { key: 'a' });
        await fireEvent.keyDown(search, { key: 'Enter', isComposing: true });
        expect(onSelect).not.toHaveBeenCalled();
        expect(onEnter).not.toHaveBeenCalled();

        await fireEvent.keyDown(search, { key: 'Enter' });
        await tick();
        await vi.waitFor(() => expect(onEnter).toHaveBeenCalledWith('leg'));
        expect(onSelect).not.toHaveBeenCalled();
        expect(back).toHaveBeenCalledTimes(1);
        expect(screen.queryByTestId('combo-sheet')).not.toBeInTheDocument();

        // The sheet is opened again: one match is not taken either — the typed text is the search.
        stubPointer(true);
        await openSheet();
        const again = screen.getByTestId('combo-sheet-search');
        await fireEvent.input(again, { target: { value: 'jump' } });
        await fireEvent.keyDown(again, { key: 'Enter' });
        await tick();
        await vi.waitFor(() => expect(onEnter).toHaveBeenCalledWith('jump'));
        expect(onSelect).not.toHaveBeenCalled();
        expect(screen.getByTestId('combo-hidden-input')).toHaveValue('');
    });

    it('without onEnter, Enter picks the only match and closes', async () => {
        const back = stubHistoryBack();
        const onSelect = vi.fn();
        renderCombobox({ onSelect, name: 'categoryId' });
        await openSheet();
        const search = screen.getByTestId('combo-sheet-search');

        await fireEvent.input(search, { target: { value: 'jump' } });
        await fireEvent.keyDown(search, { key: 'Enter' });
        await tick();
        await vi.waitFor(() => expect(onSelect).toHaveBeenCalledWith('cat3', 'Jumpers'));
        expect(screen.getByTestId('combo-hidden-input')).toHaveValue('cat3');
        expect(back).toHaveBeenCalledTimes(1);
    });

    it('on Enter with several matches and no onEnter keeps the sheet open', async () => {
        renderCombobox();
        await openSheet();
        const search = screen.getByTestId('combo-sheet-search');

        await fireEvent.input(search, { target: { value: 'leg' } });
        await fireEvent.keyDown(search, { key: 'Enter' });

        expect(screen.getByTestId('combo-sheet')).toBeInTheDocument();
        expect(screen.getByTestId('combo-option-cat1')).toBeInTheDocument();
    });

    it('starts every opening with an empty search box', async () => {
        const back = stubHistoryBack();
        renderCombobox();
        await openSheet();
        await fireEvent.input(screen.getByTestId('combo-sheet-search'), { target: { value: 'jump' } });
        await fireEvent.click(screen.getByTestId('combo-sheet-close'));
        await tick();
        expect(back).toHaveBeenCalledTimes(1);

        await openSheet();

        expect(screen.getByTestId('combo-sheet-search')).toHaveValue('');
        expect(screen.getByTestId('combo-option-cat1')).toBeInTheDocument();
    });
});

describe('Combobox switching between the touch screen and the pointer', () => {
    afterEach(() => {
        vi.unstubAllGlobals();
        vi.restoreAllMocks();
        resetPage();
    });

    it('follows the touch screen query changing, and stops listening when it goes away', async () => {
        const pointer = stubPointer(false);
        const { unmount } = renderCombobox();

        expect(pointer.matchMedia).toHaveBeenCalledWith('(pointer: coarse)');
        expect(screen.getByTestId('combo-trigger').tagName).toBe('INPUT');

        await pointer.change(true);
        expect(screen.getByTestId('combo-trigger').tagName).toBe('BUTTON');

        await pointer.change(false);
        expect(screen.getByTestId('combo-trigger').tagName).toBe('INPUT');

        unmount();
        expect(pointer.removeEventListener).toHaveBeenCalledWith('change', expect.any(Function));
    });

    it('stays on the typing field when the browser has no matchMedia at all', () => {
        vi.stubGlobal('matchMedia', undefined);

        expect(() => renderCombobox()).not.toThrow();
        expect(screen.getByTestId('combo-trigger').tagName).toBe('INPUT');
    });
});
