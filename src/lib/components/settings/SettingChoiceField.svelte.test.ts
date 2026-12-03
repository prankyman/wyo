import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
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

    it('names each zone of the setting «time.zone» by its city and its distance from Greenwich, and a zone wyo has no text for by Intl', () => {
        const zone: TSetting = {
            key: 'time.zone',
            kind: 'choice',
            value: 'Europe/Moscow',
            defaultValue: 'Europe/Moscow',
            choices: ['Europe/Moscow', 'Asia/Omsk', 'Asia/Tokyo']
        };
        render(SettingChoiceField, { props: { lang: 'ru', setting: zone, name: 'zone', value: 'Asia/Omsk' } });

        const box = screen.getByTestId('setting-zone') as HTMLSelectElement;
        expect(Array.from(box.options).map((option) => [option.value, option.textContent])).toEqual([
            ['Europe/Moscow', 'Москва (UTC+3)'],
            ['Asia/Omsk', 'Омск (UTC+6)'],
            ['Asia/Tokyo', 'Япония (UTC+9)']
        ]);
        expect(box.value).toBe('Asia/Omsk');
        expect(screen.getByTestId('setting-zone-field')).toHaveTextContent('Ваш часовой пояс');
    });
});

/** Twenty-two zones, more than a plain drop-down can be read through: the setting «time.zone» as the wyo server offers it. */
const ZONES = [
    'Europe/Kaliningrad',
    'Europe/Moscow',
    'Europe/Samara',
    'Asia/Yekaterinburg',
    'Asia/Omsk',
    'Asia/Krasnoyarsk',
    'Asia/Irkutsk',
    'Asia/Yakutsk',
    'Asia/Vladivostok',
    'Asia/Magadan',
    'Asia/Kamchatka',
    'Europe/Berlin',
    'Europe/Paris',
    'Europe/London',
    'America/New_York',
    'America/Los_Angeles',
    'Asia/Tokyo',
    'Asia/Almaty',
    'Asia/Dubai',
    'Asia/Kolkata',
    'Australia/Sydney',
    'Pacific/Auckland'
];

function zoneSetting(count: number): TSetting {
    return {
        key: 'time.zone',
        kind: 'choice',
        value: 'Europe/Moscow',
        defaultValue: 'Europe/Moscow',
        choices: ZONES.slice(0, count)
    };
}

describe('SettingChoiceField with more choices than a drop-down can be read through', () => {
    beforeEach(() => {
        // The distance from Greenwich is counted for today: a winter day fixes it (Berlin UTC+1, Vladivostok UTC+10).
        vi.useFakeTimers({ toFake: ['Date'] });
        vi.setSystemTime(new Date('2026-12-03T12:00:00'));
    });

    afterEach(() => {
        vi.useRealTimers();
    });

    it.each([
        [20, 'SELECT'],
        [21, 'INPUT']
    ])('with %i choices draws the box as a %s', (count, tag) => {
        render(SettingChoiceField, {
            props: { lang: 'ru', setting: zoneSetting(count), name: 'zone', value: 'Europe/Moscow' }
        });

        const box = screen.getByTestId(tag === 'SELECT' ? 'setting-zone' : 'setting-zone-trigger');
        expect(box.tagName).toBe(tag);
        expect(screen.queryByTestId(tag === 'SELECT' ? 'setting-zone-trigger' : 'setting-zone')).toBeNull();
    });

    it('draws a search box that shows the chosen zone in its words, posts the choice under the field’s name and points the label at it', () => {
        render(SettingChoiceField, {
            props: { lang: 'ru', setting: zoneSetting(22), name: 'zone', value: 'Asia/Omsk' }
        });

        const box = screen.getByTestId('setting-zone-trigger') as HTMLInputElement;
        expect(box.value).toBe('Омск (UTC+6)');
        expect(box).toHaveAttribute('id', 'setting-zone-box');
        expect(screen.getByTestId('setting-zone-hidden-input')).toHaveAttribute('name', 'zone');
        expect(screen.getByTestId('setting-zone-hidden-input')).toHaveValue('Asia/Omsk');
        expect(screen.getByTestId('setting-zone-field')).toHaveTextContent('Ваш часовой пояс');
        expect(screen.getByTestId('setting-zone-label').getAttribute('for')).toBe('setting-zone-box');
    });

    it('finds a zone by part of its name in the drop-down and tells the form the choice', async () => {
        const onChange = vi.fn();
        render(SettingChoiceField, {
            props: { lang: 'ru', setting: zoneSetting(22), name: 'zone', value: 'Europe/Moscow', onChange }
        });

        const box = screen.getByTestId('setting-zone-trigger');
        await fireEvent.click(box);
        await fireEvent.input(box, { target: { value: 'ВЛАДИВ' } });

        expect(screen.getByTestId('setting-zone-option-Asia/Vladivostok')).toHaveTextContent('Владивосток (UTC+10)');
        expect(screen.queryByTestId('setting-zone-option-Europe/Moscow')).toBeNull();
        await fireEvent.pointerDown(screen.getByTestId('setting-zone-option-Asia/Vladivostok'));
        await fireEvent.pointerUp(screen.getByTestId('setting-zone-option-Asia/Vladivostok'));

        expect(onChange).toHaveBeenCalledExactlyOnceWith('Asia/Vladivostok');
    });

    it('finds a zone by its name in the list too, whatever the case', async () => {
        render(SettingChoiceField, {
            props: { lang: 'ru', setting: zoneSetting(22), name: 'zone', value: 'Europe/Moscow' }
        });

        const box = screen.getByTestId('setting-zone-trigger');
        await fireEvent.click(box);
        await fireEvent.input(box, { target: { value: 'europe/BERLIN' } });

        expect(screen.getByTestId('setting-zone-option-Europe/Berlin')).toHaveTextContent('Германия (UTC+1)');
        expect(screen.queryByTestId('setting-zone-option-Europe/Paris')).toBeNull();
    });

    it('says when no zone matches what was typed', async () => {
        render(SettingChoiceField, {
            props: { lang: 'ru', setting: zoneSetting(22), name: 'zone', value: 'Europe/Moscow' }
        });

        const box = screen.getByTestId('setting-zone-trigger');
        await fireEvent.click(box);
        await fireEvent.input(box, { target: { value: 'zzzznope' } });

        expect(await screen.findByTestId('setting-zone-empty')).toHaveTextContent('Ничего не найдено.');
    });

    it('draws the refusal under the search box and marks it', () => {
        render(SettingChoiceField, {
            props: {
                lang: 'ru',
                setting: zoneSetting(22),
                name: 'zone',
                value: 'Europe/Moscow',
                error: 'Значение не подходит.'
            }
        });

        expect(screen.getByTestId('setting-zone-field')).toHaveTextContent('Значение не подходит.');
        expect(screen.getByTestId('setting-zone-trigger')).toHaveAttribute('aria-invalid', 'true');
    });
});
