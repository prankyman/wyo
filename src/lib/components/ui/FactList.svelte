<script lang="ts">
    import type { Snippet } from 'svelte';
    import HelpTooltip from './HelpTooltip.svelte';

    /**
     * The facts of one record as a list of names and values — an account's seller and key, an order's article and barcodes, a
     * journal row's error. A name with a help text carries its «?» right after it. The values come already worded; a fact with
     * nothing to say is left out by the caller, never drawn empty. A value that is more than words (an amount of money with its
     * marks) is drawn by the fact's own `content`.
     */
    interface IFact {
        /** The fact's name in the list: its value is `<dataTest>-<key>`, its «?» `<dataTest>-<key>-help`. */
        key: string;
        label: string;
        value: string;
        /** What the fact is and why it is shown; without it there is no «?». */
        help?: string;
        /** Drawn in the value's place when given: the value that is more than text. */
        content?: Snippet;
    }

    interface IProps {
        items: IFact[];
        dataTest: string;
    }

    let { items, dataTest }: IProps = $props();
</script>

<dl class="grid grid-cols-1 gap-x-4 gap-y-2 text-sm sm:grid-cols-[minmax(0,14rem)_minmax(0,1fr)]" data-test={dataTest}>
    {#each items as item (item.key)}
        <dt class="flex items-center gap-1 text-xs text-ink-600 sm:text-sm">
            {item.label}
            {#if item.help}
                <HelpTooltip tooltip={item.help} ariaLabel={item.help} testId="{dataTest}-{item.key}-help" />
            {/if}
        </dt>
        <dd class="break-words text-ink-800" data-test="{dataTest}-{item.key}">
            {#if item.content}{@render item.content()}{:else}{item.value}{/if}
        </dd>
    {/each}
</dl>
