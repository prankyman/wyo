<script lang="ts">
    import { untrack } from 'svelte';
    import { api } from '$lib/api/api';
    import Field from '$lib/components/ui/Field.svelte';
    import NumberField from '$lib/components/ui/NumberField.svelte';
    import SectionForm from '$lib/components/ui/SectionForm.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import { spaForm } from '$lib/forms/super-form';
    import type { ISectionSuperForm } from '$lib/forms/section-form';
    import { tError } from '$lib/i18n/form-error';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import {
        choiceField,
        fieldNameOf,
        refusalOfGroup,
        type TSetting,
        type TSettingsGroup
    } from '$lib/validation/settings-group';
    import { hundredthsToPercentText, percentTextToHundredths, taxRateField } from '$lib/validation/tax-rate';
    import { z } from 'zod';
    import SettingChoiceField from './SettingChoiceField.svelte';

    /**
     * «Налог» of «Настройки»: the group `tax` of the settings registry as a folded section with its own «Сохранить». The owner
     * types the rate as per cent with up to two decimals («6» or «6,5»; empty means no tax) and chooses what the tax is counted
     * from («С выручки» or «С прибыли»). The wyo server keeps the rate as whole hundredths of a per cent (600 is 6 %), so the box's
     * text is turned into hundredths on the way out and back on the way in (`tax-rate.ts`). The choice is drawn by
     * `SettingChoiceField`, as any other choice of the registry is. The form is checked in the browser and checked again by the wyo
     * server, which is the authority.
     */
    interface IProps {
        lang: TLocale;
        group: TSettingsGroup;
        /** Told the group as the wyo server stored it, after a save. */
        onSaved?: (group: TSettingsGroup) => void;
    }

    let { lang, group, onSaved }: IProps = $props();

    // The form is made once, from the group as it was when the section was drawn: the person's typing is never replaced by a
    // later answer.
    // svelte-ignore state_referenced_locally
    const taxGroup = group;
    const id = 'settings-tax';
    const RATE = 'tax.rate';
    const BASE = 'tax.base';
    const settingOf = (key: string): TSetting | undefined => taxGroup.settings.find((setting) => setting.key === key);
    const baseSetting = settingOf(BASE);

    interface ITaxValues {
        rate: string;
        base: string;
    }

    const made = spaForm(
        z.object({ rate: taxRateField(), base: choiceField(baseSetting?.choices ?? []) }),
        {
            // The form's starting text, read once: the language is read without following it, as the form is made once.
            rate: hundredthsToPercentText(
                Number(settingOf(RATE)?.value ?? 0),
                untrack(() => lang)
            ),
            base: String(baseSetting?.value ?? '')
        },
        {
            id: `${id}-form`,
            resetForm: false,
            saved: 'section',
            send: async (values) => {
                const typed = values as unknown as ITaxValues;
                const result = await api.put<TSettingsGroup>('/api/v1/settings/tax', {
                    values: { [RATE]: percentTextToHundredths(typed.rate), [BASE]: typed.base }
                });
                if (result.ok) {
                    onSaved?.(result.data);
                    return result;
                }
                return { ...result, refusal: refusalOfGroup(taxGroup, result.refusal) };
            }
        }
    );
    const { form, errors } = made;
    const section = made as unknown as ISectionSuperForm;
    const rateName = fieldNameOf(taxGroup, RATE);
    const baseName = fieldNameOf(taxGroup, BASE);
</script>

<SectionForm
    {lang}
    {id}
    title={t('settings.group.tax.title', lang)}
    help={t('settings.group.tax.help', lang)}
    form={section}
>
    <Stack>
        <Field
            label={t('settings.tax.rate.label', lang)}
            help={t('settings.tax.rate.help', lang)}
            for="setting-{rateName}-box"
            testId="setting-{rateName}"
            dataTest="setting-{rateName}-field"
            error={tError($errors.rate, lang)}
        >
            <NumberField
                id="setting-{rateName}-box"
                name={rateName}
                {lang}
                decimals={2}
                value={String($form.rate ?? '')}
                oninput={(event) => ($form.rate = event.currentTarget.value)}
                class="sm:max-w-xs"
                dataTest="setting-{rateName}"
            />
        </Field>
        {#if baseSetting}
            <SettingChoiceField
                {lang}
                setting={baseSetting}
                name={baseName}
                value={String($form.base ?? '')}
                onChange={(chosen) => ($form.base = chosen)}
                error={tError($errors.base, lang)}
            />
        {/if}
    </Stack>
</SectionForm>
