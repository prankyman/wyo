<script lang="ts">
    import { localizePath, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { zoneClockText } from '$lib/i18n/zone';

    /**
     * The line directly under the top bar, at the left: the time on the clock of the zone the owner chose, the zone's city and its
     * distance from Greenwich («14:05 · Красноярск, UTC+7»), small and in a quiet tone (the ink colour at 70 % opacity, which on
     * the page's background keeps a contrast of more than 4.5 to 1). It changes on the turn of every minute. While the owner has
     * never chosen a zone, wyo counts in Moscow's time and the line says so, with a link to the section «Часовой пояс» of
     * «Настройки». It stands outside the top bar, so it never makes the bar taller.
     */
    interface IProps {
        lang: TLocale;
        /** The zone's IANA name, such as `Asia/Krasnoyarsk`. */
        zone: string;
        /** Whether the owner chose the zone; false while Moscow's is counted in because none was chosen. */
        chosen: boolean;
    }

    let { lang, zone, chosen }: IProps = $props();

    const MINUTE = 60_000;
    let now = $state(new Date());

    // The next tick is set for the start of the next minute, so the line changes when the clock does and not up to a minute later.
    $effect(() => {
        let timer: ReturnType<typeof setTimeout>;
        const arm = () => {
            timer = setTimeout(
                () => {
                    now = new Date();
                    arm();
                },
                MINUTE - (Date.now() % MINUTE)
            );
        };
        arm();
        return () => clearTimeout(timer);
    });
</script>

<p class="text-xs text-ink-800 opacity-70" data-test="zone-clock" data-zone={zone}>
    {zoneClockText(zone, lang, now)}
    {#if !chosen}
        ·
        <a href="{localizePath('/settings', lang)}#settings-time" class="underline" data-test="zone-clock-choose"
            >{t('shell.zoneClock.notChosen', lang)}</a
        >
    {/if}
</p>
