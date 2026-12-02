import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import type { TSetting } from '$lib/validation/settings-group';
import SettingChoiceField from './SettingChoiceField.svelte';

/** One setting of the registry that is a choice among texts: a labelled drop-down with a «?» and the texts of each choice. */
const BASE: TSetting = {
    key: 'tax.base',
    kind: 'choice',
    value: 'revenue',
    defaultValue: 'revenue',
    choices: ['revenue', 'profit']
};

describe('SettingChoiceField', () => {
    it('draws the setting’s label with its «?», one option per choice in its own words, and the chosen one selected', () => {
        render(SettingChoiceField, { props: { lang: 'ru', setting: BASE, name: 'base', value: 'profit' } });

        expect(screen.getByTestId('setting-base-field')).toHaveTextContent('С чего считается налог');
        expect(screen.getByTestId('setting-base-help-button').getAttribute('aria-label')).toContain(
            'Выберите, с чего считается ваш налог'
        );
        const box = screen.getByTestId('setting-base') as HTMLSelectElement;
        expect(Array.from(box.options).map((option) => [option.value, option.textContent])).toEqual([
            ['revenue', 'С выручки'],
            ['profit', 'С прибыли']
        ]);
        expect(box.value).toBe('profit');
    });

    it('tells the form the choice a person made', async () => {
        const onChange = vi.fn();
        render(SettingChoiceField, {
            props: { lang: 'ru', setting: BASE, name: 'base', value: 'revenue', onChange }
        });

        await fireEvent.change(screen.getByTestId('setting-base'), { target: { value: 'profit' } });

        expect(onChange).toHaveBeenCalledExactlyOnceWith('profit');
    });

    it('draws the refusal under the box', () => {
        render(SettingChoiceField, {
            props: { lang: 'ru', setting: BASE, name: 'base', value: 'revenue', error: 'Значение не подходит.' }
        });

        expect(screen.getByTestId('setting-base-field')).toHaveTextContent('Значение не подходит.');
        expect(screen.getByTestId('setting-base')).toHaveAttribute('aria-invalid', 'true');
    });
});
