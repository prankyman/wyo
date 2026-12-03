<script lang="ts">
    import { api } from '$lib/api/api';
    import ButtonWithHelp from '$lib/components/ui/ButtonWithHelp.svelte';
    import ConfirmationModal from '$lib/components/ui/ConfirmationModal.svelte';
    import DisclosureForm from '$lib/components/ui/DisclosureForm.svelte';
    import FactList from '$lib/components/ui/FactList.svelte';
    import FormAnswer from '$lib/components/ui/FormAnswer.svelte';
    import HeadingWithHelp from '$lib/components/ui/HeadingWithHelp.svelte';
    import HelpLinkList from '$lib/components/ui/HelpLinkList.svelte';
    import NoteBox from '$lib/components/ui/NoteBox.svelte';
    import Stack from '$lib/components/ui/Stack.svelte';
    import StatusBadgeWithHelp from '$lib/components/ui/StatusBadgeWithHelp.svelte';
    import type { TTone } from '$lib/components/ui/status-tones';
    import { ApiAction } from '$lib/forms/api-action.svelte';
    import { formatDateTime } from '$lib/i18n/format-date';
    import { hasMessage, t } from '$lib/i18n/i18n';
    import type { TLocale } from '$lib/i18n/types';
    import { accountRefusalLookup, accountTextKey } from '$lib/marketplaces/refusals';
    import KeyForm from './KeyForm.svelte';
    import type { TAccount, TMarketplace } from './types';

    /**
     * An account's optional second key, on its card, for a marketplace whose adapter lists `secondKeyFields` (the key of its
     * advertising cabinet). Everything it says is the marketplace's own family of texts `marketplace.<code>.second_key.*` — its
     * title and «?», its introduction and steps (`KeyHelpSteps`), its fields, its link, what removing the key keeps — and the
     * general `accounts.secondKey.*`; it names no marketplace. Without a key it says so in a badge, shows the steps and the
     * form (`KeyForm` with `second`). With one it shows the state (accepted or not accepted), the field that is not secret in
     * full, the last four characters of the secret and never more, the time of the last check, and, when the marketplace
     * refused it, why, in its own words of the refusal's code (`marketplace.<code>.refusal.<code>` with its `{text}`, else the
     * general text). «Заменить» opens the same form; «Удалить ключ» asks first in a window.
     *
     * Every answer is told to the page (`onChanged`), which holds the list; the section keeps nothing of its own.
     */
    interface IProps {
        lang: TLocale;
        account: TAccount;
        marketplace: TMarketplace;
        /** The account as the wyo server now holds it: after a save and after a removal. */
        onChanged: (account: TAccount) => void;
        /** The section is `<id>`; `account-<account id>-second-key` when left out. */
        id?: string;
    }

    let { lang, account, marketplace, onChanged, id = `account-${account.id}-second-key` }: IProps = $props();

    const action = new ApiAction();
    let asking = $state(false);

    const key = $derived(account.secondKey);
    const family = $derived(`marketplace.${marketplace.code}.second_key`);
    /** The one field of the key that is not secret, which the card shows in full. */
    const shownField = $derived(marketplace.secondKeyFields.find((field) => !field.secret));
    const linkHref = $derived(`${family}.link.href`);

    const TONE: Readonly<Record<'none' | 'checked' | 'refused', TTone>> = {
        none: 'off',
        checked: 'ok',
        refused: 'stop'
    };
    const keyState = $derived(key?.state ?? 'none');

    const facts = $derived.by(() => {
        if (!key) return [];
        const items: { key: string; label: string; value: string; help?: string }[] = [];
        if (shownField)
            items.push({
                key: 'shown',
                label: t(`${family}.${shownField.name}.label`, lang),
                value: key.shown,
                help: t(`${family}.${shownField.name}.help`, lang)
            });
        items.push({
            key: 'key',
            label: t('accounts.fact.key', lang),
            value: t('accounts.fact.key.value', lang, { last4: key.last4 }),
            help: t('accounts.fact.key.help', lang)
        });
        items.push({
            key: 'lastCheck',
            label: t('accounts.secondKey.fact.lastCheck', lang),
            value: formatDateTime(key.lastCheckAt, lang),
            help: t('accounts.secondKey.fact.lastCheck.help', lang)
        });
        return items;
    });

    /** The marketplace's refusal of the key in its own words, else the general words that send to the journal. */
    const refusal = $derived.by(() => {
        if (!key || key.state !== 'refused') return null;
        const found = key.refusalCode ? accountTextKey('refusal', key.refusalCode, marketplace.code, lang) : null;
        const params: Record<string, string | number> = {};
        if (key.refusalText !== undefined) params.text = key.refusalText;
        if (key.refusalStatus !== undefined) params.status = key.refusalStatus;
        return t(found ?? 'accounts.refusal.unknown', lang, params);
    });

    async function remove(): Promise<void> {
        const result = await action.run(
            () => api.delete<TAccount>(`/api/v1/accounts/${account.id}/second-key`),
            'accounts.secondKey.removed',
            accountRefusalLookup(marketplace.code)
        );
        if (result?.ok) onChanged(result.data);
    }
</script>

<section class="border-t border-ink-200 pt-3" data-test={id} aria-labelledby="{id}-heading">
    <Stack>
        <HeadingWithHelp
            text={t(`${family}.title`, lang)}
            help={t(`${family}.help`, lang)}
            level="h3"
            look="section"
            id="{id}-heading"
            headingTestId="{id}-heading-text"
            testId="{id}-help"
        />
        <StatusBadgeWithHelp
            label={t(`accounts.secondKey.state.${keyState}`, lang)}
            tone={TONE[keyState]}
            help={t(`accounts.secondKey.state.${keyState}.help`, lang)}
            testId="{id}-state"
        />
        {#if hasMessage(linkHref, lang)}
            <HelpLinkList
                links={[{ label: t(`${family}.link`, lang), href: t(linkHref, lang) }]}
                testId="{id}-links"
                linkTestId="{id}-link"
            />
        {/if}
        {#if key}
            <FactList items={facts} dataTest="{id}-facts" />
            {#if refusal}
                <NoteBox tone="error" dataTest="{id}-refusal">{refusal}</NoteBox>
            {/if}
            <DisclosureForm
                {lang}
                label={t('accounts.secondKey.replace', lang)}
                testId="{id}-replace"
                openerTestId="{id}-replace-open"
            >
                <KeyForm {lang} {marketplace} {account} second id="{id}-replace-form" onSaved={onChanged} />
            </DisclosureForm>
            <div>
                <ButtonWithHelp
                    variant="danger-outline"
                    pending={action.pending}
                    dataTest="{id}-remove"
                    help={t('accounts.secondKey.remove.help', lang)}
                    helpLabel={t('accounts.secondKey.remove', lang)}
                    helpTestId="{id}-remove-help"
                    onclick={() => (asking = true)}
                >
                    {t('accounts.secondKey.remove', lang)}
                </ButtonWithHelp>
            </div>
        {:else}
            <KeyForm {lang} {marketplace} {account} second id="{id}-form" onSaved={onChanged} />
        {/if}
        <FormAnswer saved={action.saved} error={action.error} dataTest="{id}-answer" standalone />
    </Stack>
</section>

<ConfirmationModal
    bind:open={asking}
    title={t('accounts.secondKey.removeWindow.title', lang, { name: account.name })}
    message={t(`${family}.remove`, lang)}
    confirmText={t('accounts.secondKey.removeWindow.confirm', lang)}
    cancelText={t('app.common.cancel', lang)}
    dataTest="{id}-remove-window"
    onConfirm={() => {
        void remove();
    }}
/>
