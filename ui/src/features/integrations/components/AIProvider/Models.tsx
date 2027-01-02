import type { Model } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button, Switch } from "@kam/ui"
import { Pencil, Trash2 } from "@kam/ui/icons"
import {
    changeModelOptions,
    listModelsOptions,
    loadDefaultModelsOptions,
    removeModelOptions,
} from "../../../../shared/api/hooks/ai"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { confirm } from "../../../../shared/lib/confirm"
import { usePilotSettingsSave } from "../../../settings/hooks/usePilotSettingsSave"
import { IconAction, List, Listed, Row, RowText } from "../../../settings/SettingsParts"
import type { AIProviderPage } from "../../../settings/components/PilotSettings/providers"
import { aboutModel, inputOf, noPrice, priced } from "./model"
import { ModelDialog } from "./ModelDialog"

/** Every model kam knows of a provider. Pilot and the accounts choose from those that are on. */
export function Models({ about }: { about: AIProviderPage }) {
    const models = useQuery(listModelsOptions(about.id))
    const [editing, setEditing] = useState<{ model?: Model } | null>(null)
    const change = usePilotSettingsSave(changeModelOptions(about.id))
    const remove = usePilotSettingsSave(removeModelOptions(about.id))
    const defaults = usePilotSettingsSave(loadDefaultModelsOptions(about.id))
    return (
        <section aria-labelledby="ai-models" className="grid gap-2">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h3 id="ai-models" className="font-semibold">
                        Models
                    </h3>
                    <p className="text-ink-faint">
                        Prices are US dollars for a million tokens. Only a model with an input and
                        an output price can be on.
                    </p>
                </div>
                <span className="flex gap-2">
                    <Button
                        variant="outline"
                        disabled={defaults.isPending}
                        onClick={() => defaults.mutate()}
                    >
                        Restore defaults
                    </Button>
                    <Button variant="outline" onClick={() => setEditing({})}>
                        Add model
                    </Button>
                </span>
            </div>
            {defaults.data && (
                <p role="status">
                    {defaults.data.added === 0
                        ? "Every default model is there."
                        : defaults.data.added + " default models are back."}
                </p>
            )}
            <Listed
                list={models}
                empty={
                    models.data?.length === 0 &&
                    "No models. Restore the defaults, or add one that " + about.label + " has."
                }
            >
                {(list) => (
                    <List label="Models">
                        {list.map((one) => (
                            <Row key={one.id}>
                                <RowText title={one.name || one.model} about={aboutModel(one)} />
                                <OnSwitch
                                    model={one}
                                    disabled={change.isPending}
                                    onChange={(enabled) =>
                                        change.mutate({
                                            model: one.id,
                                            body: { ...inputOf(one), enabled },
                                        })
                                    }
                                />
                                <IconAction
                                    label={"Change " + (one.name || one.model)}
                                    onClick={() => setEditing({ model: one })}
                                >
                                    <Pencil />
                                </IconAction>
                                <IconAction
                                    label={"Remove " + (one.name || one.model)}
                                    danger
                                    disabled={remove.isPending}
                                    onClick={() =>
                                        confirm(
                                            {
                                                title: "Remove " + (one.name || one.model) + "?",
                                                about:
                                                    "Pilot and the accounts stop using it. Restore defaults brings back one that came with " +
                                                    about.label +
                                                    ".",
                                                action: "Remove",
                                                danger: true,
                                            },
                                            () => remove.mutate(one.id),
                                        )
                                    }
                                >
                                    <Trash2 />
                                </IconAction>
                            </Row>
                        ))}
                    </List>
                )}
            </Listed>
            <ErrorText error={change.error ?? remove.error ?? defaults.error} />
            <ModelDialog about={about} value={editing} onClose={() => setEditing(null)} />
        </section>
    )
}

function OnSwitch({
    model,
    disabled,
    onChange,
}: {
    model: Model
    disabled: boolean
    onChange: (on: boolean) => void
}) {
    const label = (model.enabled ? "Turn off " : "Turn on ") + (model.name || model.model)
    if (priced(model))
        return (
            <Switch
                aria-label={label}
                checked={model.enabled}
                disabled={disabled}
                onCheckedChange={onChange}
            />
        )
    return (
        <span className="flex items-center gap-2">
            <small className="text-xs text-ink-faint">{noPrice}</small>
            <Switch aria-label={label} checked={false} disabled />
        </span>
    )
}
