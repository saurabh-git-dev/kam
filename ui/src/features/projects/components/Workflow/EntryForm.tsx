import type { CreateStateInput } from "@kam/api"
import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Input,
} from "@kam/ui"
import { useId, useState, type FormEvent } from "react"
import { PickField } from "../../../../shared/components/PickField"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { IconColorButton } from "../../../../shared/components/IconColorButton"
import { workflowGroups } from "../../../items/boardDisplay"
import { form } from "./styles"
import { colors, words, type Entry, type Kind } from "./words"
import { productName } from "../../../../shared/lib/product"

export function EntryForm({
    kind,
    entry,
    busy,
    error,
    save,
    close,
}: {
    kind: Kind
    entry?: Entry
    busy: boolean
    error: Error | null
    save: (body: CreateStateInput) => void
    close: () => void
}) {
    const id = useId()
    const [name, setName] = useState(entry?.name ?? "")
    const [color, setColor] = useState(entry?.color || colors[1])
    const [icon, setIcon] = useState(entry?.icon || (kind === "labels" ? "tag" : "circle"))
    const [group, setGroup] = useState(entry?.stateGroup ?? "started")
    const one = words[kind].one
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const fields = new FormData(event.currentTarget)
        // A label has no group; a status's group can't change, so an edit sends none.
        save({
            name: name.trim(),
            color,
            icon,
            ...(kind === "states" && {
                group: fields.get("group"),
                aliases: String(fields.get("aliases"))
                    .split(",")
                    .map((alias) => alias.trim())
                    .filter(Boolean),
            }),
        } as CreateStateInput)
    }
    let action = "Create " + one
    if (busy) action = "Saving…"
    else if (entry) action = "Save"
    return (
        <Dialog open onOpenChange={(open) => !open && !busy && close()}>
            <DialogContent size="sm">
                <DialogHeader>
                    <DialogTitle>{(entry ? "Edit " : "New ") + one}</DialogTitle>
                </DialogHeader>
                <form className="contents" onSubmit={submit}>
                    <DialogBody className={form}>
                        <div>
                            <label htmlFor={id + "name"}>Name</label>
                            <span className="mt-1.5 flex items-center gap-2">
                                <IconColorButton
                                    icon={icon}
                                    color={color}
                                    colors={colors}
                                    custom
                                    onIcon={setIcon}
                                    onColor={setColor}
                                />
                                <Input
                                    className="mt-0"
                                    id={id + "name"}
                                    required
                                    autoFocus
                                    maxLength={120}
                                    value={name}
                                    onChange={(e) => setName(e.target.value)}
                                />
                            </span>
                        </div>
                        {kind === "states" && (
                            <div>
                                <label htmlFor={id + "group"}>Group</label>
                                <PickField
                                    id={id + "group"}
                                    label="Group"
                                    // A status keeps its group, so an edit sends none.
                                    name={entry ? undefined : "group"}
                                    value={group}
                                    disabled={!!entry}
                                    options={workflowGroups.map((choice) => ({
                                        value: choice.key,
                                        label: choice.name,
                                    }))}
                                    onChange={setGroup}
                                />
                                <small>
                                    {entry
                                        ? "The group is set when a status is created."
                                        : `Tells ${productName} whether work counts as open, done or cancelled.`}
                                </small>
                            </div>
                        )}
                        {kind === "states" && (
                            <div>
                                <label htmlFor={id + "aliases"}>Other names</label>
                                <Input
                                    id={id + "aliases"}
                                    name="aliases"
                                    maxLength={1600}
                                    defaultValue={entry?.aliases?.join(", ")}
                                    placeholder="wip, doing"
                                />
                                <small>
                                    Words people can use for this status in Slack, separated by
                                    commas.
                                </small>
                            </div>
                        )}
                        <ErrorText error={error} />
                    </DialogBody>
                    <DialogFooter>
                        <Button type="button" variant="secondary" disabled={busy} onClick={close}>
                            Cancel
                        </Button>
                        <Button type="submit" disabled={busy}>
                            {action}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    )
}
