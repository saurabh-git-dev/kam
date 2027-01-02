import type { SaveTemplateInput } from "@kam/api"
import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Input,
    LabelChip,
} from "@kam/ui"
import { useId, useState } from "react"
import { PickField } from "../../../../shared/components/PickField"
import { TextEditor } from "../../../../shared/editor/TextEditor"
import { ItemPicker, labelOption } from "../../../items/ItemPickers"
import type { Template, TemplateChange } from "../../Templates"
import { form } from "../Workflow/styles"

export type TemplateLabel = { id: string; name: string; color: string; icon?: string }

const priorities = [
    ["none", "No priority"],
    ["low", "Low"],
    ["medium", "Medium"],
    ["high", "High"],
    ["urgent", "Urgent"],
]

// New template and Edit template: the same dialog as New status and New label.
export function TemplateForm({
    template,
    labels,
    pending,
    save,
    close,
}: {
    template?: Template
    labels: TemplateLabel[]
    pending: boolean
    save: (change: TemplateChange, onSuccess?: () => void) => void
    close: () => void
}) {
    const id = useId()
    const [priority, setPriority] = useState(template?.priority ?? "none")
    const [chosen, setChosen] = useState(template?.labelIds ?? [])
    const toggle = (label: string) =>
        setChosen((now) =>
            now.includes(label) ? now.filter((one) => one !== label) : [...now, label],
        )
    let action = template ? "Save" : "Create template"
    if (pending) action = "Saving…"
    return (
        <Dialog open onOpenChange={(open) => !open && !pending && close()}>
            <DialogContent size="md">
                <DialogHeader>
                    <DialogTitle>{template ? "Edit template" : "New template"}</DialogTitle>
                </DialogHeader>
                <form
                    className="contents"
                    onSubmit={(event) => {
                        event.preventDefault()
                        const fields = new FormData(event.currentTarget)
                        const text = (name: string) => String(fields.get(name) ?? "")
                        const body: SaveTemplateInput = {
                            name: text("name"),
                            title: text("title"),
                            priority: priority as SaveTemplateInput["priority"],
                            description: text("description"),
                            labelIds: chosen,
                        }
                        save({ id: template?.id, body }, close)
                    }}
                >
                    <DialogBody className={form}>
                        <div>
                            <label htmlFor={id + "name"}>Template name</label>
                            <Input
                                id={id + "name"}
                                name="name"
                                required
                                autoFocus
                                maxLength={120}
                                defaultValue={template?.name}
                            />
                        </div>
                        <div>
                            <label htmlFor={id + "title"}>Title to start with</label>
                            <Input
                                id={id + "title"}
                                name="title"
                                maxLength={250}
                                defaultValue={template?.title}
                            />
                        </div>
                        <div>
                            <label htmlFor={id + "priority"}>Priority</label>
                            <PickField
                                id={id + "priority"}
                                label="Priority"
                                value={priority}
                                options={priorities.map(([value, label]) => ({ value, label }))}
                                onChange={setPriority}
                            />
                        </div>
                        <div className="grid gap-1.5">
                            <span className="text-sm font-medium text-ink-soft">Description</span>
                            <TextEditor
                                label="Description"
                                toolbar={false}
                                name="description"
                                defaultValue={template?.description}
                            />
                        </div>
                        {labels.length > 0 && (
                            <div className="grid justify-items-start gap-1.5">
                                <ItemPicker
                                    title="Labels"
                                    name="labels"
                                    fieldId={id + "labels"}
                                    multiple
                                    busy={pending}
                                    disabled={pending}
                                    options={labels.map((one) =>
                                        labelOption(one, chosen.includes(one.id)),
                                    )}
                                    onChoose={toggle}
                                >
                                    {chosen.length ? (
                                        labels
                                            .filter((one) => chosen.includes(one.id))
                                            .map((one) => <LabelChip key={one.id} label={one} />)
                                    ) : (
                                        <span className="text-ink-faint">No labels</span>
                                    )}
                                </ItemPicker>
                            </div>
                        )}
                    </DialogBody>
                    <DialogFooter>
                        <Button
                            type="button"
                            variant="secondary"
                            disabled={pending}
                            onClick={close}
                        >
                            Cancel
                        </Button>
                        <Button type="submit" disabled={pending}>
                            {action}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    )
}
