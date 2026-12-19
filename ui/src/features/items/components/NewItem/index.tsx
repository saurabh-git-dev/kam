import { Button } from "@kam/ui"
import { Plus, Table2, X } from "@kam/ui/icons"
import type { Ref } from "react"
import type { Template } from "../../../projects/Templates"
import type { Label, State } from "../../boardDisplay"
import { ItemPicker } from "../Pickers/ItemPicker"
import { Choices, type Person } from "./Choices"
import { look } from "./styles"
import { useNewItem, type NewItemHandle } from "./useNewItem"

export type { NewItemHandle } from "./useNewItem"

/** The dialog to add a work item, opened with its ref. Ctrl+Enter adds it. */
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
        <dialog
            className="m-auto w-[min(94vw,620px)] max-w-none overflow-visible rounded-[14px] border border-line p-0"
            ref={form.setDialog}
            aria-label="New work item"
        >
            {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- Ctrl+Enter in any field sends the form */}
            <form
                className="grid max-h-[90dvh] gap-3.5 overflow-y-auto px-4.5 py-4"
                onSubmit={form.submit}
                onKeyDown={(event) => {
                    if (event.key === "Enter" && (event.ctrlKey || event.metaKey))
                        form.submit(event)
                }}
            >
                <header className="flex flex-wrap items-center gap-2">
                    <strong>New work item</strong>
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
                            <span className={template ? "truncate" : "text-muted"}>
                                {template?.name ?? "Template"}
                            </span>
                        </ItemPicker>
                    )}
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="ml-auto"
                        aria-label="Close"
                        onClick={() => dialog?.close()}
                    >
                        <X size={16} />
                    </Button>
                </header>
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
                <footer className="flex flex-wrap items-center justify-end gap-4 border-t border-line pt-3">
                    <label
                        className="mr-auto flex items-center gap-2 text-sm"
                        title="You hear of every change. Without it, only when you are assigned or mentioned."
                    >
                        <input
                            type="checkbox"
                            checked={item.watch}
                            disabled={busy}
                            onChange={(event) => set({ watch: event.target.checked })}
                        />
                        Watch this item
                    </label>
                    <label
                        className="flex items-center gap-2 text-sm"
                        title="Keeps this open for the next item, with the same choices."
                    >
                        <input
                            type="checkbox"
                            checked={form.another}
                            onChange={(event) => form.keepOpen(event.target.checked)}
                        />
                        Add another
                    </label>
                    <Button type="submit" disabled={busy || !item.title.trim()}>
                        <Plus size={15} /> Add item
                    </Button>
                </footer>
            </form>
        </dialog>
    )
}
