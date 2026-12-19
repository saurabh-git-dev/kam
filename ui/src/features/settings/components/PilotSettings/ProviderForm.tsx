import type { AIProvider } from "@kam/api"
import { useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { Trash2 } from "@kam/ui/icons"
import {
    aIProviderModelsOptions,
    checkAIProviderOptions,
    removeAIProviderOptions,
    saveAIProviderOptions,
} from "../../../../shared/api/hooks/pilot"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { usePilotSettingsSave, useReadPilotAgain } from "../../hooks/usePilotSettingsSave"
import type { AIProviderPage } from "./providers"
import { IconAction } from "../../SettingsParts"
import { productName } from "../../../../shared/lib/product"

/** The key of one provider, and the model for one where the admin picks it. */
export function ProviderForm({ about, saved }: { about: AIProviderPage; saved?: AIProvider }) {
    const [key, setKey] = useState("")
    const [model, setModel] = useState(saved?.model ?? "")
    const choose = !!about.choosesModel
    const body = (enabled: boolean) => ({
        key: key.trim(),
        enabled,
        ...(choose && { model }),
    })
    const save = usePilotSettingsSave(saveAIProviderOptions(about.id), () => setKey(""))
    const models = useMutation(aIProviderModelsOptions(about.id))
    const readAgain = useReadPilotAgain()
    const check = useMutation({ ...checkAIProviderOptions(about.id), onSettled: readAgain })
    const remove = usePilotSettingsSave(removeAIProviderOptions(about.id))
    const problem = save.error ?? models.error ?? check.error ?? remove.error
    const busy = save.isPending || remove.isPending
    return (
        <form
            className="grid max-w-lg gap-4"
            onSubmit={(event) => {
                event.preventDefault()
                check.reset()
                save.mutate(body(saved?.enabled ?? true))
            }}
        >
            <label>
                API key
                <input
                    type="password"
                    autoComplete="off"
                    value={key}
                    required={!saved}
                    minLength={20}
                    maxLength={300}
                    placeholder={saved ? "Saved, ends in " + saved.keyHint : about.placeholder}
                    onChange={(event) => setKey(event.target.value)}
                />
                <small className="text-muted">
                    {about.keys} {productName} stores it encrypted and never shows it again.
                </small>
            </label>
            {choose && (
                <>
                    <label>
                        Model
                        <span className="flex gap-2">
                            <input
                                value={model}
                                required
                                list="provider-models"
                                autoComplete="off"
                                onChange={(event) => setModel(event.target.value)}
                            />
                            <Button
                                type="button"
                                variant="outline"
                                className="mt-1"
                                disabled={models.isPending || (!saved && key.trim().length < 20)}
                                onClick={() => models.mutate({ key: key.trim() })}
                            >
                                {models.isPending ? "Loading…" : "Load models"}
                            </Button>
                        </span>
                        <datalist id="provider-models">
                            {models.data?.map((one) => (
                                <option key={one.id} value={one.id}>
                                    {one.name}
                                </option>
                            ))}
                        </datalist>
                        <small className="text-muted">
                            {models.data
                                ? models.data.length + " models. Type to search."
                                : "Choose one that can use tools, because Pilot looks everything up with them."}
                        </small>
                    </label>
                    {about.note && <p className="text-muted">{about.note}</p>}
                    <p className="text-muted">
                        Pilot's instructions were written and tested with Claude. Try some questions
                        before you rely on another model.
                    </p>
                </>
            )}
            <div className="flex flex-wrap gap-2">
                <Button type="submit" disabled={busy}>
                    {save.isPending ? "Checking…" : "Save"}
                </Button>
                {saved && (
                    <>
                        <Button
                            type="button"
                            variant="outline"
                            disabled={check.isPending}
                            onClick={() => check.mutate()}
                        >
                            Check key
                        </Button>
                        <Button
                            type="button"
                            variant="outline"
                            disabled={busy}
                            onClick={() => save.mutate(body(!saved.enabled))}
                        >
                            {saved.enabled ? "Turn off" : "Turn on"}
                        </Button>
                        <IconAction
                            type="button"
                            label="Remove"
                            variant="destructive"
                            disabled={busy}
                            onClick={() =>
                                confirm(
                                    {
                                        title: "Remove the key of " + about.label + "?",
                                        action: "Remove",
                                        danger: true,
                                    },
                                    () => remove.mutate(),
                                )
                            }
                        >
                            <Trash2 />
                        </IconAction>
                    </>
                )}
            </div>
            <ErrorText error={problem} />
            {check.isSuccess && <p role="status">The key works.</p>}
            {save.isSuccess && !save.isPending && <p role="status">Saved</p>}
        </form>
    )
}
