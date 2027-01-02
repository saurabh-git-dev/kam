import type { ReactNode } from "react"
import { productName } from "../../../../shared/lib/product"
import { usePreferences } from "../../../../shared/api/hooks/preferences"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import type { Me } from "../../../../shared/lib/me"
import { Section, Summary, type Fact } from "../../../settings/SettingsParts"
import { TimeZone } from "../../TimeZone"
import { AppearanceFields, borders, densities, sizes, themes } from "./Appearance"
import type { PreferencesForm } from "./form"
import { dates, FormatsFields, times, weekStarts } from "./Formats"
import { LayoutFields, starts } from "./Layout"
import { toolbars, WritingFields } from "./Writing"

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

/** The label a list of options gives a value. */
const labelOf = (options: readonly (readonly [string, string])[], value: string) =>
    options.find(([one]) => one === value)?.[1] ?? value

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
                { label: "Theme", value: labelOf(themes, a.theme ?? "system") },
                { label: "Density", value: labelOf(densities, a.density ?? "comfortable") },
                { label: "Text size", value: labelOf(sizes, a.textSize ?? "medium") },
                { label: "Borders", value: labelOf(borders, a.borders ?? "soft") },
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
            return [{ label: "Start page", value: labelOf(starts, l.startPage ?? "/projects") }]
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
            {
                label: "Comment toolbar",
                value: labelOf(toolbars, value.writing?.toolbar ?? "buttons"),
            },
        ]}
    >
        {(form) => <WritingFields {...form} />}
    </PreferencesPage>
)

export const ProfilePage = ({ me }: { me: Me }) => (
    <PreferencesPage
        title="Profile"
        about="Who you are here, and your time zone."
        facts={() => [
            { label: "Name", value: me.name || me.email },
            { label: "Email", value: me.email },
            { label: "Time zone", value: me.timeZone || "Not set" },
        ]}
    >
        {() => <TimeZone />}
    </PreferencesPage>
)

export const DatesPage = () => (
    <PreferencesPage
        title="Dates"
        about={"How dates and times are written for you, and what their tooltips show. " + saved}
        facts={({ value }) => {
            const f = value.formats ?? {}
            return [
                { label: "Date", value: labelOf(dates, f.date ?? "weekday") },
                { label: "Time", value: labelOf(times, f.time ?? "24h") },
                { label: "Week starts on", value: labelOf(weekStarts, f.weekStart ?? "monday") },
                { label: "Tooltip", value: f.tip ? "Your own pattern" : productName + "'s own" },
            ]
        }}
    >
        {(form) => <FormatsFields {...form} />}
    </PreferencesPage>
)
