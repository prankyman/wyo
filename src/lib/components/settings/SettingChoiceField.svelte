<script lang="ts">
    import Field from '$lib/components/ui/Field.svelte';
    import SelectBox from '$lib/components/ui/SelectBox.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TSetting } from '$lib/validation/settings-group';

    /**
     * One setting of the registry that is a choice among texts (`kind: 'choice'`): a labelled drop-down. The texts are
     * `settings.<key>.label` and `.help` for the setting and `settings.<key>.choice.<text>` for each choice, so a choice a later
     * plan adds is drawn with no change here. «Налог» and every other section that holds a choice draw it through this component.
     */
    interface IProps {
        lang: TLocale;
        setting: TSetting;
        /** The field's name in the form (the key without its group): the box is `setting-<name>`. */
        name: string;
        /** The chosen text. */
        value: string;
        /** Told the text a person chose. */
        onChange?: (value: string) => void;
        /** The refusal of the field, already worded. */
        error?: string | null;
    }

    let { lang, setting, name, value, onChange, error = null }: IProps = $props();

    const options = $derived(
        (setting.choices ?? []).map((choice) => ({
            value: choice,
            label: t(`settings.${setting.key}.choice.${choice}`, lang)
        }))
    );
</script>

<Field
    label={t(`settings.${setting.key}.label`, lang)}
    help={t(`settings.${setting.key}.help`, lang)}
    for="setting-{name}-box"
    testId="setting-{name}"
    dataTest="setting-{name}-field"
    {error}
>
    <SelectBox
        id="setting-{name}-box"
        {name}
        {options}
        {value}
        invalid={Boolean(error)}
        class="sm:max-w-xs"
        dataTest="setting-{name}"
        onchange={(event) => onChange?.(event.currentTarget.value)}
    />
</Field>
