<script lang="ts" generics="F extends TFileFormat = TFileFormat">
    import type { TFileFormat } from '$lib/files/types';
    import Button from './Button.svelte';

    /**
     * The «CSV» and «Excel» pair of a template or an export: one download per format, side by side, each
     * `<dataTest>-<format>`. Drawn as buttons, or as plain links for an export menu (`linkClass`, the menu's look).
     *
     * A file is either fetched or written on the spot. With `hrefOf` each format is a link to the file. With `onChoose` the file
     * is written in the browser (the wyo interface builds its tables itself), so each format is a button that calls `onChoose`
     * with the chosen format and follows no link; `onChoose` wins when both are given.
     */
    interface IProps {
        /** The formats offered, in order, each with its words already translated. */
        formats: readonly { format: F; label: string }[];
        /** Where the file of a format is downloaded from. */
        hrefOf?: (format: F) => string;
        /** Called with the chosen format instead of following a link: the page writes the file in the browser. */
        onChoose?: (format: F) => void;
        dataTest: string;
        /** The browser saves the answer as a file instead of opening it (links only). */
        download?: boolean;
        /** Draws plain links (or, with `onChoose`, quiet buttons carrying it) with this look instead of buttons (the items of an export menu). */
        linkClass?: string;
        /** Classes of the row around the buttons. */
        class?: string;
    }

    let {
        formats,
        hrefOf,
        onChoose,
        dataTest,
        download = true,
        linkClass,
        class: className = 'flex flex-wrap gap-2'
    }: IProps = $props();
</script>

{#if linkClass}
    {#each formats as { format, label } (format)}
        {#if onChoose}
            <Button variant="ghost" class={linkClass} onclick={() => onChoose(format)} dataTest="{dataTest}-{format}"
                >{label}</Button
            >
        {:else}
            <a
                href={hrefOf?.(format)}
                download={download || undefined}
                class={linkClass}
                data-test="{dataTest}-{format}">{label}</a
            >
        {/if}
    {/each}
{:else}
    <div class={className}>
        {#each formats as { format, label } (format)}
            {#if onChoose}
                <Button onclick={() => onChoose(format)} variant="secondary" dataTest="{dataTest}-{format}"
                    >{label}</Button
                >
            {:else}
                <Button href={hrefOf?.(format)} {download} variant="secondary" dataTest="{dataTest}-{format}"
                    >{label}</Button
                >
            {/if}
        {/each}
    </div>
{/if}
