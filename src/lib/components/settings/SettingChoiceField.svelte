<script lang="ts">
    import Combobox from '$lib/components/ui/Combobox.svelte';
    import Field from '$lib/components/ui/Field.svelte';
    import SelectBox from '$lib/components/ui/SelectBox.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import type { TSetting } from '$lib/validation/settings-group';
    import { choiceLabel } from './choice-label';

    /**
     * One setting of the registry that is a choice among texts (`kind: 'choice'`): a labelled drop-down, or — with more than
     * `PLAIN_CHOICES` choices, more than a drop-down can be read through (the world's time zones) — a box with a search: typing
     * finds a choice by its words and by the choice itself (`Europe/Berlin`), whatever the case. The texts are
     * `settings.<key>.label` and `.help` for the setting and `settings.<key>.choice.<text>` for each choice (or, for a setting that names its choices another way, what `choiceLabel`
     * gives: the zones of `time.zone`), so a choice a later plan adds is drawn with no change here. «Налог» and every other section that holds a choice draw it through this component.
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

    /** A setting with more choices than this is drawn with a search box. */
    const PLAIN_CHOICES = 20;

    let { lang, setting, name, value, onChange, error = null }: IProps = $props();

    const searchable = $derived((setting.choices?.length ?? 0) > PLAIN_CHOICES);

    const options = $derived(
        (setting.choices ?? []).map((choice) => ({
            value: choice,
            label: choiceLabel(setting.key, choice, lang)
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
    {#if searchable}
        <div class="sm:max-w-xs">
            <Combobox
                id="setting-{name}-box"
                {name}
                items={options.map((option) => ({ ...option, keywords: option.value }))}
                {value}
                invalid={Boolean(error)}
                ariaLabel={t(`settings.${setting.key}.label`, lang)}
                placeholder={t('app.combobox.placeholder', lang)}
                emptyText={t('app.combobox.empty', lang)}
                data-test="setting-{name}"
                onSelect={(chosen) => onChange?.(chosen)}
            />
        </div>
    {:else}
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
    {/if}
</Field>
