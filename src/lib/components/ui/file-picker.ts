/**
 * The decisions of `FilePicker.svelte`, kept apart so they are tested without a browser.
 */

const PICTURE_EXTENSIONS = new Set(['.jpg', '.jpeg', '.png', '.webp', '.heic', '.heif', '.gif']);

/**
 * Whether a field takes only pictures — then it offers the camera beside the chooser. `image/*`, `image/jpeg` and `.jpg` are
 * pictures; a list with a table, a PDF or anything else is a document field.
 */
export function acceptsOnlyPictures(accept: string): boolean {
    const kinds = accept
        .split(',')
        .map((kind) => kind.trim().toLowerCase())
        .filter((kind) => kind !== '');
    return kinds.length > 0 && kinds.every((kind) => kind.startsWith('image/') || PICTURE_EXTENSIONS.has(kind));
}

/** The files kept after a choice: those already kept, then the new ones, up to `limit`; `leftOut` when some did not fit. */
export function keptFiles(current: File[], added: File[], limit: number): { kept: File[]; leftOut: boolean } {
    const all = [...current, ...added];
    return { kept: all.slice(0, limit), leftOut: all.length > limit };
}

/** What a superform's values store offers a file field (`superForm(...).form`): reading, and writing with superforms' `taint`. */
export interface IFormValues<T> {
    subscribe(run: (value: T) => void): () => void;
    update(
        updater: (current: T) => T,
        options?: { taint?: boolean | 'untaint' | 'untaint-all' | 'untaint-form' }
    ): void;
}

/**
 * What the form's values hold for the kept files: the list of files for a field that holds a list (a picker with `multiple`, or a schema's `z.array` of files),
 * the first file — or nothing, so the schema's own «choose a file» refusal applies — for a field that takes one.
 */
export function fileFieldValue(files: File[], asList: boolean): File | File[] | undefined {
    return asList ? files : files[0];
}

/** Whether a form's value holds no file: nothing, `null` or an empty list. */
export function holdsNoFile(value: unknown): boolean {
    return value === undefined || value === null || (Array.isArray(value) && value.length === 0);
}
