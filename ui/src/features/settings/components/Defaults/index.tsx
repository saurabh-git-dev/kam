import type { Preferences } from "@kam/api"
import { productName } from "../../../../shared/lib/product"
import { Button } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import {
    defaultsOptions,
    featureKeys,
    saveDefaultsOptions,
} from "../../../../shared/api/hooks/features"
import { preferencesKeys } from "../../../../shared/api/hooks/preferences"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { AppearanceFields } from "../../../account/components/Preferences/Appearance"
import type { PreferencesForm } from "../../../account/components/Preferences/form"
import { FormatsFields } from "../../../account/components/Preferences/Formats"
import { LayoutFields } from "../../../account/components/Preferences/Layout"
import { WritingFields } from "../../../account/components/Preferences/Writing"
import { Section, Summary, Tabbed } from "../../SettingsParts"
import { Presets } from "./Presets"

/** Lays each section of the patch over the same section of the preferences. */
const merged = (into: Preferences, patch: Preferences): Preferences =>
    Object.fromEntries(
        [...new Set([...Object.keys(into), ...Object.keys(patch)])].map((key) => {
            const section = key as keyof Preferences
            return [section, { ...into[section], ...patch[section] }]
        }),
    )

/** What new people and new projects start with. */
export function Defaults() {
    const defaults = useQuery(defaultsOptions())
    const save = useAction(saveDefaultsOptions(), [
        featureKeys.defaults,
        featureKeys.presets,
        preferencesKeys.mine,
    ])
    const data = defaults.data
    const people = data?.people ?? {}
    const form: PreferencesForm = {
        value: people,
        set: (patch) => save.mutate({ people: merged(people, patch) }),
        disabled: save.isPending,
    }
    const chosen = Object.keys(people).length
    return (
        <Section
            title="Defaults"
            about="What new people and new projects start with. Each person and each project can change them later."
        >
            <ErrorText error={defaults.error ?? save.error} />
            {!data ? (
                defaults.isPending && <LoadingRows label="Loading the defaults" />
            ) : (
                <>
                    <Summary
                        facts={[
                            {
                                label: "Presets for new projects",
                                value: data.projects.presets.length,
                            },
                            {
                                label: "Set for new people",
                                value: chosen ? "Yes" : `${productName}'s own`,
                            },
                        ]}
                    />
                    <Tabbed
                        label="Defaults for"
                        tabs={[
                            {
                                id: "projects",
                                label: "New projects",
                                content: <Presets presets={data.projects.presets} save={save} />,
                            },
                            {
                                id: "people",
                                label: "New people",
                                content: (
                                    <div className="grid gap-6">
                                        <p className="text-ink-faint">
                                            Everyone who hasn't chosen their own sees these.
                                        </p>
                                        <AppearanceFields {...form} />
                                        <LayoutFields {...form} />
                                        <WritingFields {...form} />
                                        <FormatsFields {...form} />
                                        {chosen > 0 && (
                                            <Button
                                                type="button"
                                                variant="outline"
                                                className="justify-self-start"
                                                disabled={save.isPending}
                                                onClick={() => save.mutate({ reset: ["people"] })}
                                            >
                                                Go back to {productName}'s defaults
                                            </Button>
                                        )}
                                    </div>
                                ),
                            },
                        ]}
                    />
                </>
            )}
        </Section>
    )
}
