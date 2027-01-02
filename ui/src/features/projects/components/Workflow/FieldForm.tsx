import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Input,
    NativeSelect,
    NativeSelectOption,
} from "@kam/ui"
import { Plus, X } from "@kam/ui/icons"
import { useId, useState } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fieldKinds, type Field } from "../../../items/Fields"
import { form } from "./styles"

type Choice = { id?: string; name: string }
export type FieldBody = { name: string; hint: string; kind: Field["kind"]; options?: Choice[] }

export function FieldForm({
    field,
    busy,
    error,
    save,
    close,
}: {
    field?: Field
    busy: boolean
    error: Error | null
    save: (body: FieldBody) => void
    close: () => void
}) {
    const id = useId()
    const [kind, setKind] = useState<Field["kind"]>(field?.kind ?? "text")
    const [choices, setChoices] = useState<Choice[]>(
        field?.options.filter((one) => !one.archived) ?? [{ name: "" }, { name: "" }],
    )
    const choose = kind === "choice" || kind === "choices"
    const rename = (i: number, name: string) =>
        setChoices(choices.map((old, at) => (at === i ? { ...old, name } : old)))
    let action = "Create field"
    if (busy) action = "Saving…"
    else if (field) action = "Save"
    return (
        <Dialog open onOpenChange={(open) => !open && !busy && close()}>
            <DialogContent size="sm">
                <DialogHeader>
                    <DialogTitle>{field ? "Edit field" : "New field"}</DialogTitle>
                </DialogHeader>
                <form
                    className="contents"
                    onSubmit={(event) => {
                        event.preventDefault()
                        const typed = new FormData(event.currentTarget)
                        save({
                            name: String(typed.get("name")),
                            hint: String(typed.get("hint")),
                            kind,
                            options: choose ? choices.filter((one) => one.name.trim()) : undefined,
                        })
                    }}
                >
                    <DialogBody className={form}>
                        <div>
                            <label htmlFor={id + "name"}>Name</label>
                            <Input
                                id={id + "name"}
                                name="name"
                                required
                                autoFocus
                                maxLength={40}
                                defaultValue={field?.name}
                            />
                        </div>
                        <div>
                            <label htmlFor={id + "kind"}>Type</label>
                            <NativeSelect
                                id={id + "kind"}
                                value={kind}
                                disabled={!!field}
                                onChange={(event) => setKind(event.target.value as Field["kind"])}
                            >
                                {Object.entries(fieldKinds).map(([value, name]) => (
                                    <NativeSelectOption key={value} value={value}>
                                        {name}
                                    </NativeSelectOption>
                                ))}
                            </NativeSelect>
                            {field && <small>The type is set when a field is created.</small>}
                        </div>
                        {choose && (
                            <fieldset>
                                <legend>Choices</legend>
                                <div className="mt-2 grid gap-2">
                                    {choices.map((one, i) => (
                                        <div
                                            key={one.id ?? "new" + i}
                                            className="flex items-center gap-2"
                                        >
                                            <Input
                                                aria-label={"Choice " + (i + 1)}
                                                maxLength={60}
                                                value={one.name}
                                                onChange={(event) => rename(i, event.target.value)}
                                            />
                                            <Button
                                                type="button"
                                                variant="ghost"
                                                size="icon-sm"
                                                title="Remove"
                                                aria-label={"Remove choice " + (i + 1)}
                                                onClick={() =>
                                                    setChoices(choices.filter((_, at) => at !== i))
                                                }
                                            >
                                                <X size={14} />
                                            </Button>
                                        </div>
                                    ))}
                                    <Button
                                        type="button"
                                        size="sm"
                                        variant="outline"
                                        className="justify-self-start"
                                        onClick={() => setChoices([...choices, { name: "" }])}
                                    >
                                        <Plus /> Add choice
                                    </Button>
                                </div>
                                {field && (
                                    <small>Items that already have a removed choice keep it.</small>
                                )}
                            </fieldset>
                        )}
                        <div>
                            <label htmlFor={id + "hint"}>Hint</label>
                            <Input
                                id={id + "hint"}
                                name="hint"
                                maxLength={200}
                                defaultValue={field?.hint}
                                placeholder="What goes in here"
                            />
                            <small>
                                Shown when someone points at the name. You can leave it empty.
                            </small>
                        </div>
                        <ErrorText error={error} />
                    </DialogBody>
                    <DialogFooter>
                        <Button type="button" variant="outline" disabled={busy} onClick={close}>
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
