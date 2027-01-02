import type { ReactNode } from "react"
import { productName } from "../../../../shared/lib/product"
import { usePreferences } from "../../../../shared/api/hooks/preferences"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import type { Me } from "../../../../shared/lib/me"
import { Section, Summary, type Fact } from "../../../settings/SettingsParts"
import { TimeZone } from "../../TimeZone"
import { AppearanceFields } from "./Appearance"
import type { PreferencesForm } from "./form"
import { FormatsFields } from "./Formats"
import { LayoutFields } from "./Layout"
import { WritingFields } from "./Writing"

/** The person's own preferences as a form, or null while they load. */
export function usePreferencesForm(): { form: PreferencesForm | null; state: ReactNode } {
    const prefs = usePreferences()
    const state = (
        <>
            <ErrorText error={prefs.error} />
            {prefs.loading && <LoadingRows label="Loading your preferences" />}
        </>
    )
    if (!prefs.preferences) return { form: null, state }
    return {
        form: {
            value: prefs.preferences,
            own: prefs.own,
            set: prefs.change,
            reset: (path) => prefs.reset(path),
            disabled: prefs.saving,
        },
        state,
    }
}

const theme = { system: "System", light: "Light", dark: "Dark" }

function PreferencesPage({
    title,
    about,
    facts,
    children,
}: {
    title: string
    about: string
    facts: (form: PreferencesForm) => Fact[]
    children: (form: PreferencesForm) => ReactNode
}) {
    const { form, state } = usePreferencesForm()
    return (
        <Section title={title} about={about}>
            {state}
            {form && (
                <>
                    <Summary facts={facts(form)} />
                    {children(form)}
                </>
            )}
        </Section>
    )
}

const saved = "Saved on your account, so every device gets it."

export const AppearancePage = () => (
    <PreferencesPage
        title="Appearance"
        about={`How ${productName} looks for you. ` + saved}
        facts={({ value }) => {
            const a = value.appearance ?? {}
            return [
                { label: "Theme", value: theme[a.theme ?? "system"] },
                { label: "Density", value: a.density === "compact" ? "Compact" : "Comfortable" },
                {
                    label: "Text size",
                    value: { small: "Small", medium: "Medium", large: "Large" }[
                        a.textSize ?? "medium"
                    ],
                },
            ]
        }}
    >
        {(form) => <AppearanceFields {...form} />}
    </PreferencesPage>
)

export const LayoutPage = () => (
    <PreferencesPage
        title="Layout"
        about={"Where things are, for you only. " + saved}
        facts={({ value }) => {
            const l = value.layout ?? {}
            return [
                { label: "Start page", value: l.startPage ?? "/projects" },
                { label: "Item panel", value: l.itemPanel === "side" ? "Side" : "Split" },
            ]
        }}
    >
        {(form) => <LayoutFields {...form} />}
    </PreferencesPage>
)

export const WritingPage = () => (
    <PreferencesPage
        title="Writing"
        about={"How writing comments works for you. " + saved}
        facts={({ value }) => [
            { label: "Comment toolbar", value: value.writing?.toolbar ?? "buttons" },
        ]}
    >
        {(form) => <WritingFields {...form} />}
    </PreferencesPage>
)

export const ProfilePage = ({ me }: { me: Me }) => (
    <PreferencesPage
        title="Profile"
        about="Who you are here, your time zone and how dates and times are written."
        facts={() => [
            { label: "Name", value: me.name || me.email },
            { label: "Email", value: me.email },
            { label: "Time zone", value: me.timeZone || "Not set" },
        ]}
    >
        {(form) => (
            <div className="grid gap-8">
                <TimeZone />
                <FormatsFields {...form} />
            </div>
        )}
    </PreferencesPage>
)
