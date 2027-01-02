import type { SaveTemplateInput } from "@kam/api"
import { Button, Input, cn } from "@kam/ui"
import { useId, useState } from "react"
import { PickField } from "../../../../shared/components/PickField"
import { confirm } from "../../../../shared/lib/confirm"
import { TextEditor } from "../../../../shared/editor/TextEditor"
import type { Template, TemplateChange } from "../../Templates"

const priorities = [
    ["none", "No priority"],
    ["low", "Low"],
    ["medium", "Medium"],
    ["high", "High"],
    ["urgent", "Urgent"],
]
const field = cn("grid gap-1.5 text-sm font-medium")

export function TemplateForm({
    template,
    labels,
    pending,
    save,
}: {
    template?: Template
    labels: { id: string; name: string }[]
    pending: boolean
    save: (change: TemplateChange, onSuccess?: () => void) => void
}) {
    const id = useId()
    const [priority, setPriority] = useState(template?.priority ?? "none")
    return (
        <form
            className="grid max-w-xl gap-3 py-3"
            onSubmit={(event) => {
                event.preventDefault()
                const form = event.currentTarget
                const fields = new FormData(form)
                const text = (name: string) => String(fields.get(name) ?? "")
                const body: SaveTemplateInput = {
                    name: text("name"),
                    title: text("title"),
                    priority: text("priority") as SaveTemplateInput["priority"],
                    description: text("description"),
                    labelIds: fields.getAll("labelIds").map(String),
                }
                save({ id: template?.id, body }, () => {
                    if (!template) form.reset()
                })
            }}
        >
            <label className={field} htmlFor={id + "name"}>
                Template name
                <Input
                    id={id + "name"}
                    name="name"
                    required
                    maxLength={120}
                    defaultValue={template?.name}
                />
            </label>
            <label className={field} htmlFor={id + "title"}>
                Title to start with
                <Input
                    id={id + "title"}
                    name="title"
                    maxLength={250}
                    defaultValue={template?.title}
                />
            </label>
            <div className={field + " w-fit"}>
                Priority
                <PickField
                    label="Priority"
                    name="priority"
                    value={priority}
                    options={priorities.map(([value, label]) => ({ value, label }))}
                    onChange={setPriority}
                />
            </div>
            <TextEditor
                label="Description"
                toolbar={false}
                name="description"
                defaultValue={template?.description}
            />
            {labels.length > 0 && (
                <fieldset className="text-sm">
                    <legend className="mb-1.5 font-medium">Labels</legend>
                    {labels.map((label) => (
                        <label key={label.id} className="mr-3 inline-flex items-center gap-1">
                            <input
                                type="checkbox"
                                className="w-auto"
                                name="labelIds"
                                value={label.id}
                                defaultChecked={template?.labelIds.includes(label.id)}
                            />
                            {label.name}
                        </label>
                    ))}
                </fieldset>
            )}
            <div className="flex gap-2">
                <Button type="submit" variant="outline" disabled={pending}>
                    {template ? "Save template" : "Add template"}
                </Button>
                {template && (
                    <Button
                        variant="ghost"
                        disabled={pending}
                        onClick={() =>
                            confirm(
                                {
                                    title: "Remove the template " + template.name + "?",
                                    action: "Remove",
                                    danger: true,
                                },
                                () => save({ id: template.id }),
                            )
                        }
                    >
                        Remove
                    </Button>
                )}
            </div>
        </form>
    )
}
