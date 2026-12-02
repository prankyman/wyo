<script lang="ts">
    import { z } from 'zod';
    import FilePicker from '$lib/components/ui/FilePicker.svelte';
    import { superForm, zod4Client } from '$lib/forms/super-form';

    /**
     * A superform with one file field and one list-of-files field, each drawn by a `FilePicker` that writes its kept files into
     * the form's values. The test reads the values through the `<output>` elements and presses «reset» (superforms' own reset: it
     * empties the values like an answer of the wyo server that carries no file back).
     */
    interface IProps {
        multiple?: boolean;
        /** A one-file picker whose field holds a list. */
        listOfOne?: boolean;
    }

    let { multiple = false, listOfOne = false }: IProps = $props();

    const schema = z.object({
        file: z.instanceof(File, { message: 'file.required' }),
        files: z.array(z.instanceof(File)).default([])
    });
    // The one-file field starts with no file: the schema's own «choose a file» refusal applies until one is kept.
    const initial = { file: undefined as unknown as File, files: [] as File[] };
    const superform = superForm(initial, {
        validators: zod4Client(schema),
        resetForm: false,
        dataType: 'form'
    });
    const { form, errors, enhance, reset } = superform;
</script>

<form data-test="harness-form" method="POST" enctype="multipart/form-data" use:enhance>
    {#if listOfOne}
        <FilePicker lang="ru" accept=".pdf" list values={form} field="files" name="files" testId="doc" />
    {:else if multiple}
        <FilePicker lang="ru" accept=".pdf" multiple values={form} field="files" name="files" testId="docs" />
    {:else}
        <FilePicker lang="ru" accept=".pdf" values={form} field="file" name="file" testId="doc" />
    {/if}
    <output data-test="held-file">{$form.file?.name ?? ''}</output>
    <output data-test="held-files">{$form.files.map((file) => file.name).join(',')}</output>
    <output data-test="refusal">{$errors.file?.[0] ?? ''}</output>
    <button type="button" data-test="reset" onclick={() => reset()}>reset</button>
</form>
