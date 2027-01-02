import type { Defaults, Preset, SaveDefaultsInput } from "@kam/api"
import { productName } from "../../../../shared/lib/product"
import { Button } from "@kam/ui"
import { Trash2 } from "@kam/ui/icons"
import type { UseMutationResult } from "@tanstack/react-query"
import { confirm } from "../../../../shared/lib/confirm"
import { projectFeatures } from "../../featureNames"
import { Advanced, IconAction, List, Row, RowText } from "../../SettingsParts"

const featureName = (id: string) => projectFeatures.find(([one]) => one === id)?.[1] ?? id

function about(preset: Preset) {
    const parts = [
        preset.statuses.length + " statuses",
        preset.labels.length + " labels",
        preset.fields.length + " fields",
        "opens as a " + preset.view.layout,
    ]
    if (preset.featuresOff.length)
        parts.push("turns off " + preset.featuresOff.map(featureName).join(", ").toLowerCase())
    return parts.join(" · ")
}

/** The presets to choose from when making a project: what each sets up, and a way to drop one. */
export function Presets({
    presets,
    save,
}: {
    presets: Preset[]
    save: UseMutationResult<Defaults, Error, SaveDefaultsInput>
}) {
    const remove = (preset: Preset) =>
        confirm(
            {
                title: "Remove the preset " + preset.name + "?",
                about: "Projects made from it keep their settings. New projects can't start from it.",
                action: "Remove preset",
                danger: true,
            },
            () => save.mutate({ projects: { presets: presets.filter((one) => one !== preset) } }),
        )
    return (
        <div className="grid gap-4">
            <p className="text-ink-faint">
                Someone making a project picks one of these, which gives it statuses, labels,
                fields, features and a default view, so it opens ready.
            </p>
            {presets.length ? (
                <List label="Presets">
                    {presets.map((preset) => (
                        <Row key={preset.key}>
                            <RowText title={preset.name} about={preset.about || about(preset)} />
                            <IconAction
                                label={"Remove " + preset.name}
                                danger
                                disabled={save.isPending}
                                onClick={() => remove(preset)}
                            >
                                <Trash2 />
                            </IconAction>
                        </Row>
                    ))}
                </List>
            ) : (
                <p className="text-ink-faint">
                    No presets. New projects start with {productName}'s defaults.
                </p>
            )}
            <Advanced title="What each preset sets up">
                {presets.map((preset) => (
                    <p key={preset.key}>
                        <strong className="font-medium">{preset.name}</strong>
                        <span className="block text-xs text-ink-faint">{about(preset)}</span>
                    </p>
                ))}
                <Button
                    type="button"
                    variant="outline"
                    className="justify-self-start"
                    disabled={save.isPending}
                    onClick={() => save.mutate({ reset: ["projects"] })}
                >
                    Go back to {productName}'s presets
                </Button>
            </Advanced>
        </div>
    )
}
