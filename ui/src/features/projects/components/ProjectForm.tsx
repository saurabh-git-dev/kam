import { useId, useState, type FormEvent, type ReactNode } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { DialogBody, Input } from "@kam/ui"
import { createProjectOptions, projectKeys } from "../../../shared/api/hooks/projects"
import { showOnboardingOptions } from "../../../shared/api/hooks/settings"
import { productName } from "../../../shared/lib/product"
import { markFields, Refused } from "../../../shared/lib/request"
import { useCopySettings } from "../hooks/useCopySettings"
import { CopySettingsFields } from "./CopySettingsFields"
import { PresetField } from "./PresetField"

const Fields = ({ dialog, children }: { dialog: boolean; children: ReactNode }) =>
    dialog ? <DialogBody>{children}</DialogBody> : children

export function ProjectForm({
    workspace,
    dialog = false,
    children,
    onDone,
}: {
    workspace: string
    /** The fields are a dialog's body and `children` its footer. */
    dialog?: boolean
    children: (saving: boolean) => ReactNode
    onDone: () => void
}) {
    const client = useQueryClient()
    const create = useMutation(createProjectOptions())
    const copy = useCopySettings(workspace)
    const [saving, setSaving] = useState(false)
    const [error, setError] = useState("")
    // A preset sets the project up itself, so it and copying from a project exclude each other.
    const [preset, setPreset] = useState("")
    const id = useId()
    async function save(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const form = event.currentTarget
        const data = new FormData(form)
        setSaving(true)
        setError("")
        try {
            await create.mutateAsync({
                key: String(data.get("key")),
                name: String(data.get("name")),
                ...(preset ? { preset } : copy.fields),
            })
            await client.invalidateQueries({ queryKey: projectKeys.workspace(workspace) })
            await client.invalidateQueries({ queryKey: showOnboardingOptions().queryKey })
            onDone()
        } catch (problem) {
            setError(
                problem instanceof Refused && problem.status
                    ? markFields(form, problem)
                    : `Unable to reach ${productName}.`,
            )
        } finally {
            setSaving(false)
        }
    }
    return (
        <form className={dialog ? "contents" : undefined} onSubmit={save}>
            <Fields dialog={dialog}>
                <label htmlFor={id + "name"}>
                    Project name
                    <Input id={id + "name"} name="name" maxLength={120} required autoFocus />
                </label>
                <label htmlFor={id + "key"}>
                    Project key
                    <Input
                        id={id + "key"}
                        name="key"
                        pattern="[A-Za-z]{2,6}"
                        title="Two to six letters"
                        placeholder="ATL"
                        required
                    />
                </label>
                <PresetField
                    value={preset}
                    onChange={setPreset}
                    fieldId={id + "preset"}
                    disabled={saving}
                />
                {!preset && (
                    <CopySettingsFields copy={copy} fieldId={id + "copy"} disabled={saving} />
                )}
                {error && <p role="alert">{error}</p>}
            </Fields>
            {children(saving)}
        </form>
    )
}
