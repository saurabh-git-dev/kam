import {
    Button,
    CheckboxField,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { Plus, Table2, X } from "@kam/ui/icons"
import type { Ref } from "react"
import type { Template } from "../../../projects/Templates"
import type { Label, State } from "../../boardDisplay"
import { ItemPicker } from "../Pickers/ItemPicker"
import { Choices, type Person } from "./Choices"
import { look } from "./styles"
import { useNewItem, type NewItemHandle } from "./useNewItem"

export type { NewItemHandle } from "./useNewItem"

export function NewItem({
    ref,
    states,
    labels,
    people,
    modules,
    cycles,
    templates,
    backlog,
    busy,
    error,
    save,
}: {
    ref: Ref<NewItemHandle>
    states: State[]
    labels: Label[]
    people: Person[]
    modules: { id: string; name: string }[]
    cycles: { id: string; name: string }[]
    templates: Template[]
    backlog: State
    busy: boolean
    error?: string
    save: (body: object, done: () => void) => void
}) {
    const form = useNewItem({ ref, templates, labels, backlog, busy, save })
    const { dialog, item, set, template } = form
    return (
        <Dialog open={form.open} onOpenChange={form.setOpen}>
            <DialogContent
                ref={form.setDialog}
                keepMounted
                showCloseButton={false}
                initialFocus={() => form.title.current}
                aria-label="New work item"
            >
                {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- Ctrl+Enter in any field sends the form */}
                <form
                    className="contents"
                    onSubmit={form.submit}
                    onKeyDown={(event) => {
                        if (event.key === "Enter" && (event.ctrlKey || event.metaKey))
                            form.submit(event)
                    }}
                >
                    <DialogHeader className="flex-row flex-wrap items-center gap-2 pb-2">
                        <DialogTitle className="pr-0 text-md">New work item</DialogTitle>
                        {templates.length > 0 && (
                            <ItemPicker
                                container={dialog}
                                disabled={busy}
                                busy={busy}
                                look={look}
                                name="template"
                                title="Template"
                                options={[
                                    { id: "", text: "No template", selected: !template },
                                    ...templates.map((one) => ({
                                        id: one.id,
                                        text: one.name,
                                        selected: one === template,
                                    })),
                                ]}
                                onChoose={form.chooseTemplate}
                            >
                                <Table2 size={14} />
                                <span className={template ? "truncate" : "text-ink-faint"}>
                                    {template?.name ?? "Template"}
                                </span>
                            </ItemPicker>
                        )}
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            className="ml-auto"
                            aria-label="Close"
                            onClick={() => form.setOpen(false)}
                        >
                            <X size={16} />
                        </Button>
                    </DialogHeader>
                    <DialogBody className="gap-3.5">
                        <input
                            ref={form.title}
                            className="m-0 border-0 bg-transparent px-0 py-1 text-[17px] font-semibold shadow-none outline-0"
                            aria-label="Work item title"
                            placeholder="What needs to be done?"
                            required
                            maxLength={250}
                            value={item.title}
                            disabled={busy}
                            onChange={(event) => set({ title: event.target.value })}
                        />
                        <Choices
                            item={item}
                            set={set}
                            states={states}
                            backlog={backlog}
                            labels={labels}
                            people={people}
                            modules={modules}
                            cycles={cycles}
                            container={dialog}
                            busy={busy}
                        />
                        {error && <p role="alert">{error}</p>}
                    </DialogBody>
                    <DialogFooter className="flex-row flex-wrap items-center justify-end gap-4">
                        <CheckboxField
                            className="mr-auto"
                            label="Watch this item"
                            title="You hear of every change. Without it, only when you are assigned or mentioned."
                            checked={item.watch}
                            disabled={busy}
                            onCheckedChange={(watch) => set({ watch })}
                        />
                        <CheckboxField
                            label="Add another"
                            title="Keeps this open for the next item, with the same choices."
                            checked={form.another}
                            onCheckedChange={form.keepOpen}
                        />
                        <Button type="submit" disabled={busy || !item.title.trim()}>
                            <Plus size={15} /> Add item
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    )
}
