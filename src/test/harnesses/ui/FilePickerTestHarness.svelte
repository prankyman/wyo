<script lang="ts">
    import FilePicker from '$lib/components/ui/FilePicker.svelte';

    /** A form holding one `FilePicker` bound to its files, as a page draws it. */
    interface IProps {
        onPick?: (files: File[]) => void;
    }

    let { onPick }: IProps = $props();
    let files = $state<File[]>([]);
</script>

<form data-test="harness-form">
    <FilePicker lang="ru" accept="image/*" multiple name="photos" bind:files {onPick} testId="photos" />
    <button type="button" data-test="empty" onclick={() => (files = [])}>empty</button>
    <button type="reset" data-test="reset">reset</button>
</form>
