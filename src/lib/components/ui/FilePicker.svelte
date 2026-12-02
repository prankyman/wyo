<script lang="ts" generics="T extends Record<string, unknown>">
    import { onMount, untrack } from 'svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import Button from './Button.svelte';
    import Field from './Field.svelte';
    import HelpTooltip from './HelpTooltip.svelte';
    import { acceptsOnlyPictures, fileFieldValue, holdsNoFile, keptFiles, type IFormValues } from './file-picker';
    import { buttonClasses } from './press';

    /**
     * Every file field of the wyo interface. On a phone a field that takes pictures shows two buttons, because Android's browser
     * opens ONLY the camera when a file box asks for it (`capture`) and never the gallery: «Сфотографировать» opens the camera,
     * «Из галереи или файлов» the phone's own chooser (its gallery and file manager, several at once). A document field (a table, a
     * PDF) shows one button, «Выбрать файл». The chosen files are listed by name with «Убрать».
     *
     * - `name`: the files go into the form's own file box under this name (through `DataTransfer`), so a form posted as
     *   `multipart/form-data` carries them; without it the page reads them from `onPick` alone.
     * - `values` and `field`: the form's values store (`superForm(...).form`) and the field the files belong to. The form's values
     *   then ALWAYS hold the chosen files — the first file for a one-file field, the list for `multiple` or `list` — so the form's
     *   own check on leaving, and the zod schema, see the file and a page copies nothing at the send. Superforms keeps files in the
     *   form's values (https://superforms.rocks/concepts/files). The kept files are written again when an answer brings the values
     *   back without them.
     * - `files` is bindable: a page empties it (`files = []`) after a successful save; a form's own reset empties it too.
     */
    interface IProps {
        lang: TLocale;
        /** What the browser's chooser offers: `image/*`, `.csv,text/csv`, `.xlsx,.csv`. */
        accept: string;
        multiple?: boolean;
        /** At most this many files are kept; the rest are left out and the field says so. */
        max?: number;
        /** The form's field name the files are posted under. */
        name?: string;
        /** Show «Сфотографировать» beside the chooser; by default when `accept` takes only pictures. */
        camera?: boolean;
        /** The form's values the kept files are written into, with the name of their field. */
        values?: IFormValues<T>;
        field?: keyof T & string;
        /** The field holds a list of files (`z.array(z.instanceof(File))`), also when this picker keeps one file; by default as `multiple`. */
        list?: boolean;
        /** The chosen files; bind it to empty the field after a save. */
        files?: File[];
        /** Called with the kept files after every choice and every «Убрать». */
        onPick?: (files: File[]) => void;
        /** The field's label and «?»; left out when the page's own `Field` (whose `for` is `id`) stands around it. */
        label?: string;
        help?: string;
        /** The id of the chooser's box, for the page's own label. */
        id?: string;
        /** The chooser asks for a file (`aria-required`) while none is kept: the kept files are posted by the form's own box. */
        required?: boolean;
        /** With `label`: the form's refusal of the field, already worded, drawn under the chooser by the picker's own `Field`. */
        error?: string | null;
        disabled?: boolean;
        /** `data-test` of the chooser's box; `<testId>-camera`, `-camera-help`, `-list`, `-remove` and `-left-out` follow it. */
        testId: string;
    }

    let {
        lang,
        accept,
        multiple = false,
        max,
        name,
        camera,
        values,
        field,
        list,
        files = $bindable([]),
        onPick,
        label,
        help,
        id,
        required = false,
        error,
        disabled = false,
        testId
    }: IProps = $props();

    const uid = $props.id();
    const chooserId = $derived(id ?? `file-${uid}`);
    const withCamera = $derived(camera ?? acceptsOnlyPictures(accept));
    const limit = $derived(multiple ? (max ?? Infinity) : 1);
    const asList = $derived(list ?? multiple);

    let formBox = $state<HTMLInputElement | null>(null);
    let leftOut = $state(false);

    /** The form's own box holds exactly the kept files, so the form posts what the list shows. */
    $effect(() => {
        const kept = files;
        if (!formBox || typeof DataTransfer === 'undefined') return;
        const transfer = new DataTransfer();
        for (const file of kept) transfer.items.add(file);
        formBox.files = transfer.files;
    });

    /**
     * Writes the kept files into the form's values on every change (a person's choice taints the form like any typed box; the
     * emptied list does not). The list is the truth: an answer of the wyo server carries no file back (a refusal re-reads the form
     * without the files), so when the form's values come back empty while files are kept, they are written again, and the
     * document chosen goes with the next send. A page empties the list itself (`files = []`) after a success.
     */
    $effect(() => {
        const kept = files;
        if (!values || !field) return;
        const next = fileFieldValue(kept, asList);
        untrack(() => values.update((current) => ({ ...current, [field]: next }), { taint: !holdsNoFile(next) }));
    });
    onMount(() => {
        if (!values || !field) return;
        return values.subscribe((current) => {
            if (!holdsNoFile(current[field]) || files.length === 0) return;
            const kept = fileFieldValue(files, asList);
            values.update((now) => ({ ...now, [field]: kept }), { taint: false });
        });
    });

    onMount(() => {
        const form = formBox?.form;
        if (!form) return;
        // A form's own reset empties its boxes; the list follows, so it never names a file the form no longer holds.
        const onReset = () => {
            files = [];
        };
        form.addEventListener('reset', onReset);
        return () => form.removeEventListener('reset', onReset);
    });

    function choose(event: Event & { currentTarget: HTMLInputElement }): void {
        const box = event.currentTarget;
        const chosen = [...(box.files ?? [])];
        // The chooser is emptied at once, so choosing the same file again is a change too.
        box.value = '';
        if (chosen.length === 0) return;
        const result = keptFiles(multiple ? files : [], chosen, limit);
        leftOut = result.leftOut;
        files = result.kept;
        onPick?.(files);
    }

    function remove(index: number): void {
        files = files.filter((_, at) => at !== index);
        leftOut = false;
        onPick?.(files);
    }

    const buttonClass = buttonClasses({
        variant: 'secondary',
        size: 'md',
        fullWidth: false,
        iconOnly: false,
        extra: 'cursor-pointer has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-brand-600 has-[:disabled]:cursor-not-allowed has-[:disabled]:opacity-50'
    });
    const full = $derived(files.length >= limit && multiple);
</script>

{#snippet picker()}
    <div class="flex flex-col gap-1" data-test="{testId}-picker">
        <div class="flex flex-wrap items-center gap-2">
            {#if withCamera}
                <label class={buttonClass}>
                    <input
                        type="file"
                        class="sr-only"
                        {accept}
                        capture="environment"
                        disabled={disabled || full}
                        onchange={choose}
                        data-test="{testId}-camera"
                    />
                    {t('common.filePicker.camera', lang)}
                </label>
            {/if}
            <label class={buttonClass}>
                <input
                    id={chooserId}
                    type="file"
                    class="sr-only"
                    {accept}
                    {multiple}
                    aria-required={(required && files.length === 0) || undefined}
                    aria-invalid={error ? true : undefined}
                    disabled={disabled || full}
                    onchange={choose}
                    data-test={testId}
                />
                {t(
                    withCamera
                        ? 'common.filePicker.gallery'
                        : multiple
                          ? 'common.filePicker.chooseMany'
                          : 'common.filePicker.choose',
                    lang
                )}
            </label>
            {#if withCamera}
                <HelpTooltip
                    tooltip={t('common.filePicker.help', lang)}
                    ariaLabel={t('common.filePicker.camera', lang)}
                    testId="{testId}-camera-help"
                />
            {/if}
        </div>
        {#if name}
            <!-- The form's own box: hidden from people and the keyboard, filled with the kept files for the form to post. -->
            <input bind:this={formBox} type="file" {name} {multiple} class="hidden" tabindex="-1" aria-hidden="true" />
        {/if}
        {#if files.length > 0}
            <ul
                class="flex flex-col gap-1 text-sm"
                aria-label={t('common.filePicker.chosen', lang)}
                data-test="{testId}-list"
            >
                {#each files as file, index (index)}
                    <li class="flex items-center gap-2">
                        <span class="min-w-0 truncate">{file.name}</span>
                        <Button variant="link" {disabled} onclick={() => remove(index)} dataTest="{testId}-remove">
                            {t('common.filePicker.remove', lang)}
                        </Button>
                    </li>
                {/each}
            </ul>
        {/if}
        {#if leftOut}
            <span role="status" class="text-xs text-warn-800" data-test="{testId}-left-out">
                {t('common.filePicker.leftOut', lang, { max: limit })}
            </span>
        {/if}
    </div>
{/snippet}

{#if label}
    <Field {label} {help} {error} {testId} for={chooserId}>
        {@render picker()}
    </Field>
{:else}
    {@render picker()}
{/if}
