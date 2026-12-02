import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import FilePickerInSuperformTestHarness from '$test/harnesses/ui/FilePickerInSuperformTestHarness.svelte';
import FilePickerTestHarness from '$test/harnesses/ui/FilePickerTestHarness.svelte';
import FilePicker from './FilePicker.svelte';

/**
 * Every file field of the wyo interface: the camera AND the gallery for pictures, one chooser for documents, the chosen files
 * listed with «Убрать», the limit and the form's own box. Pages test only what they do with the files.
 */

vi.mock('$lib/i18n/i18n', async () => (await import('$test/support/i18n')).createI18nMock());

const photo = (name: string, type = 'image/jpeg') => new File(['pixels'], name, { type });

/** A choice in the browser's chooser: the box's files, then its change. */
async function choose(testId: string, files: File[]): Promise<void> {
    await fireEvent.change(screen.getByTestId(testId), { target: { files } });
}

/** The browser's `DataTransfer` (jsdom has none): it gathers the files a box is given. */
class FakeTransfer {
    readonly list: File[] = [];
    readonly items = { add: (file: File) => void this.list.push(file) };
    get files(): File[] {
        return this.list;
    }
}

afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
});

describe('FilePicker', () => {
    it('offers the camera and the gallery for pictures, with a «?» saying why there are two', () => {
        render(FilePicker, { props: { lang: 'ru', accept: 'image/*', testId: 'photo' } });
        const camera = screen.getByTestId('photo-camera');
        const gallery = screen.getByTestId('photo');
        expect(camera).toHaveAttribute('capture', 'environment');
        expect(gallery).not.toHaveAttribute('capture');
        expect(camera.closest('label')).toHaveTextContent('Сфотографировать');
        expect(gallery.closest('label')).toHaveTextContent('Из галереи или файлов');
        expect(screen.getByTestId('photo-camera-help-button')).toBeInTheDocument();
    });

    it('offers one chooser for a document field, and the camera where a page asks for it', () => {
        const { unmount } = render(FilePicker, { props: { lang: 'ru', accept: '.csv,text/csv', testId: 'table' } });
        expect(screen.queryByTestId('table-camera')).toBeNull();
        expect(screen.getByTestId('table').closest('label')).toHaveTextContent('Выбрать файл');
        expect(screen.queryByTestId('table-camera-help-button')).toBeNull();
        unmount();

        render(FilePicker, {
            props: { lang: 'ru', accept: 'image/jpeg,application/pdf', multiple: true, camera: true, testId: 'files' }
        });
        expect(screen.getByTestId('files-camera')).toBeInTheDocument();
        expect(screen.getByTestId('files')).toHaveAttribute('multiple');
    });

    it('keeps several files across choices, lists them, and «Убрать» takes one away', async () => {
        const onPick = vi.fn();
        render(FilePicker, { props: { lang: 'ru', accept: 'image/*', multiple: true, onPick, testId: 'photos' } });
        await choose('photos', [photo('a.jpg'), photo('b.jpg')]);
        await choose('photos-camera', [photo('c.jpg')]);
        await waitFor(() => expect(screen.getByTestId('photos-list')).toHaveTextContent('c.jpg'));
        expect(onPick).toHaveBeenLastCalledWith([
            expect.objectContaining({ name: 'a.jpg' }),
            expect.anything(),
            expect.anything()
        ]);

        await fireEvent.click(screen.getAllByTestId('photos-remove')[0]);
        expect(screen.getByTestId('photos-list')).not.toHaveTextContent('a.jpg');
        expect(onPick.mock.lastCall?.[0].map((file: File) => file.name)).toEqual(['b.jpg', 'c.jpg']);
    });

    it('replaces the file of a one-file field with the next choice', async () => {
        const onPick = vi.fn();
        render(FilePicker, { props: { lang: 'ru', accept: '.pdf', onPick, testId: 'doc' } });
        await choose('doc', [photo('first.pdf', 'application/pdf')]);
        await choose('doc', [photo('second.pdf', 'application/pdf')]);
        await waitFor(() => expect(onPick).toHaveBeenCalledTimes(2));
        expect(onPick.mock.lastCall?.[0].map((file: File) => file.name)).toEqual(['second.pdf']);
    });

    it('keeps at most `max` files, says the rest were left out, and stops offering more', async () => {
        render(FilePicker, { props: { lang: 'ru', accept: 'image/*', multiple: true, max: 2, testId: 'photos' } });
        await choose('photos', [photo('a.jpg'), photo('b.jpg'), photo('c.jpg')]);
        await waitFor(() => expect(screen.getByTestId('photos-left-out')).toBeInTheDocument());
        expect(screen.getAllByTestId('photos-remove')).toHaveLength(2);
        expect(screen.getByTestId('photos')).toBeDisabled();
        expect(screen.getByTestId('photos-camera')).toBeDisabled();
    });

    it('puts the kept files into the form’s own box under its name, and asks for a file only while none is kept', async () => {
        vi.stubGlobal('DataTransfer', FakeTransfer);
        const given: unknown[] = [];
        vi.spyOn(HTMLInputElement.prototype, 'files', 'set').mockImplementation(function (
            this: HTMLInputElement,
            value
        ) {
            if (this.name === 'file') given.push([...(value as unknown as File[])].map((file) => file.name));
        });
        render(FilePicker, { props: { lang: 'ru', accept: '.csv', name: 'file', required: true, testId: 'table' } });
        const chooser = screen.getByTestId('table');
        expect(chooser).toBeRequired();
        expect(chooser).not.toHaveAttribute('name');

        await choose('table', [photo('skus.csv', 'text/csv')]);
        await waitFor(() => expect(given.at(-1)).toEqual(['skus.csv']));
        expect(screen.getByTestId('table')).not.toBeRequired();
        const box = document.querySelector('input[name="file"]');
        expect(box).toHaveAttribute('aria-hidden', 'true');
        expect(box).toHaveAttribute('tabindex', '-1');
    });

    it('draws the refusal the page gives it under its own label’s field', () => {
        render(FilePicker, {
            props: {
                lang: 'ru',
                accept: '.pdf',
                label: 'Акт',
                required: true,
                error: 'Выберите файл акта',
                id: 'act-file',
                testId: 'act'
            }
        });

        expect(screen.getByTestId('act-error')).toHaveTextContent('Выберите файл акта');
    });

    it('draws its own label and «?» when given, the label naming the chooser', () => {
        render(FilePicker, {
            props: { lang: 'ru', accept: '.pdf', label: 'Акт', help: 'Скан акта', id: 'act-file', testId: 'act' }
        });
        expect(screen.getByText('Акт').closest('label')).toHaveAttribute('for', 'act-file');
        expect(screen.getByTestId('act')).toHaveAttribute('id', 'act-file');
        expect(screen.getByTestId('act-help-button')).toBeInTheDocument();
    });

    it('is emptied by the page through its bound files and by the form’s own reset', async () => {
        const onPick = vi.fn();
        render(FilePickerTestHarness, { props: { onPick } });
        await choose('photos', [photo('a.jpg')]);
        await waitFor(() => expect(screen.getByTestId('photos-list')).toBeInTheDocument());
        await fireEvent.click(screen.getByTestId('empty'));
        expect(screen.queryByTestId('photos-list')).toBeNull();

        await choose('photos', [photo('b.jpg')]);
        await waitFor(() => expect(screen.getByTestId('photos-list')).toBeInTheDocument());
        await fireEvent.reset(screen.getByTestId('harness-form'));
        expect(screen.queryByTestId('photos-list')).toBeNull();
    });

    describe('in a superform', () => {
        const pdf = (name: string) => photo(name, 'application/pdf');

        it('writes the kept file into the form’s values, so the form’s own check sees it', async () => {
            render(FilePickerInSuperformTestHarness);
            expect(screen.getByTestId('held-file')).toHaveTextContent('');

            await choose('doc', [pdf('act.pdf')]);
            await waitFor(() => expect(screen.getByTestId('held-file')).toHaveTextContent('act.pdf'));

            await choose('doc', [pdf('second.pdf')]);
            await waitFor(() => expect(screen.getByTestId('held-file')).toHaveTextContent('second.pdf'));
        });

        it('writes a one-file picker’s file as a list when the field holds a list', async () => {
            render(FilePickerInSuperformTestHarness, { props: { listOfOne: true } });

            await choose('doc', [pdf('claim.pdf')]);
            await waitFor(() => expect(screen.getByTestId('held-files')).toHaveTextContent('claim.pdf'));
        });

        it('writes the whole list into a several-files field and follows «Убрать»', async () => {
            render(FilePickerInSuperformTestHarness, { props: { multiple: true } });

            await choose('docs', [pdf('a.pdf'), pdf('b.pdf')]);
            await waitFor(() => expect(screen.getByTestId('held-files')).toHaveTextContent('a.pdf,b.pdf'));

            await fireEvent.click(screen.getAllByTestId('docs-remove')[0]);
            await waitFor(() => expect(screen.getByTestId('held-files')).toHaveTextContent(/^b\.pdf$/));

            await fireEvent.click(screen.getByTestId('docs-remove'));
            await waitFor(() => expect(screen.getByTestId('held-files')).toHaveTextContent(/^$/));
        });

        it('writes the kept files again when an answer brings the values back without them, and empties them on a page’s clear', async () => {
            render(FilePickerInSuperformTestHarness, { props: { multiple: true } });
            await choose('docs', [pdf('a.pdf')]);
            await waitFor(() => expect(screen.getByTestId('held-files')).toHaveTextContent('a.pdf'));

            await fireEvent.click(screen.getByTestId('reset'));
            await waitFor(() => expect(screen.getByTestId('held-files')).toHaveTextContent('a.pdf'));
            expect(screen.getByTestId('docs-list')).toHaveTextContent('a.pdf');

            await fireEvent.reset(screen.getByTestId('harness-form'));
            await waitFor(() => expect(screen.queryByTestId('docs-list')).toBeNull());
            expect(screen.getByTestId('held-files')).toHaveTextContent(/^$/);
        });
    });
});
