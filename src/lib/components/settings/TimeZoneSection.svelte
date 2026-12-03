<script lang="ts">
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import { t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { meta } from '$lib/stores/meta.svelte';
    import type { TSettingsGroup } from '$lib/validation/settings-group';
    import SettingsSection from './SettingsSection.svelte';

    /**
     * «Часовой пояс» of «Настройки»: the group `time` of the settings registry, drawn by `SettingsSection` like any group (one
     * drop-down of the zones the wyo server offers, with its own «Сохранить»). It adds two things only this group needs: while
     * the owner has never chosen a zone, a note that wyo counts in Moscow's time (drawn once the wyo server has said which zone is chosen); and, once the wyo server has kept a zone, the
     * meta store takes it, so the line under the top bar and every date written afterwards follow at once, with no reload.
     */
    interface IProps {
        lang: TLocale;
        group: TSettingsGroup;
        /** Told the group as the wyo server stored it, after a save. */
        onSaved?: (group: TSettingsGroup) => void;
    }

    let { lang, group, onSaved }: IProps = $props();

    function saved(stored: TSettingsGroup): void {
        const zone = stored.settings.find((setting) => setting.key === 'time.zone')?.value;
        if (typeof zone === 'string') meta.setTimeZone(zone);
        onSaved?.(stored);
    }
</script>

<SettingsSection {lang} {group} onSaved={saved}>
    {#snippet extra()}
        {#if meta.timeZoneKnown && !meta.timeZone.chosen}
            <NoteBox tone="info" dataTest="settings-time-not-chosen">{t('settings.time.zone.notChosen', lang)}</NoteBox>
        {/if}
    {/snippet}
</SettingsSection>
