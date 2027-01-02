import { useImperativeHandle, useRef, useState, type FormEvent, type Ref } from "react"
import type { Template } from "../../../projects/Templates"
import type { Label, State } from "../../boardDisplay"

export type Fields = {
    title: string
    templateId: string
    stateId: string
    priority: string
    assigneeIds: string[]
    labelIds: string[]
    moduleId: string
    cycleId: string
    watch: boolean
}
export type NewItemHandle = { open: (stateId?: string) => void }

const empty: Fields = {
    title: "",
    templateId: "",
    stateId: "",
    priority: "none",
    assigneeIds: [],
    labelIds: [],
    moduleId: "",
    cycleId: "",
    watch: false,
}
const anotherKey = "kam.newItem.another"

export function useNewItem({
    ref,
    templates,
    labels,
    backlog,
    busy,
    save,
}: {
    ref: Ref<NewItemHandle>
    templates: Template[]
    labels: Label[]
    backlog: State
    busy: boolean
    save: (body: object, done: () => void) => void
}) {
    const [open, setOpen] = useState(false)
    // The dialog's frame, where the pickers open so they stay above it.
    const [dialog, setDialog] = useState<HTMLElement | null>(null)
    const title = useRef<HTMLInputElement>(null)
    const [item, setItem] = useState(empty)
    const [another, setAnother] = useState(() => localStorage.getItem(anotherKey) === "true")
    const set = (next: Partial<Fields>) => setItem({ ...item, ...next })
    useImperativeHandle(ref, () => ({
        open: (stateId = "") => {
            setItem((before) => ({ ...before, stateId }))
            setOpen(true)
        },
    }))
    const template = templates.find((one) => one.id === item.templateId)

    function chooseTemplate(id: string) {
        const next = templates.find((one) => one.id === id)
        // What someone already chose stays. Only what came from the template before goes.
        const own = item.labelIds.filter((one) => !template?.labelIds.includes(one))
        const known = (next?.labelIds ?? []).filter((one) =>
            labels.some((label) => label.id === one),
        )
        const ownTitle = item.title.trim() && item.title !== template?.title
        const ownPriority = item.priority !== (template?.priority ?? "none")
        set({
            templateId: id,
            title: ownTitle ? item.title : (next?.title ?? ""),
            priority: ownPriority ? item.priority : (next?.priority ?? "none"),
            labelIds: [...new Set([...known, ...own])],
        })
    }

    function submit(event: FormEvent) {
        event.preventDefault()
        if (busy || !item.title.trim()) return
        save(
            {
                title: item.title,
                stateId: item.stateId || backlog.id,
                priority: item.priority,
                assigneeIds: item.assigneeIds,
                labelIds: item.labelIds,
                watch: item.watch,
                withoutLabelIds:
                    template?.labelIds.filter((one) => !item.labelIds.includes(one)) ?? [],
                ...(item.templateId && { templateId: item.templateId }),
                ...(item.moduleId && { moduleId: item.moduleId }),
                ...(item.cycleId && { cycleId: item.cycleId }),
            },
            () => {
                if (!another) {
                    setItem(empty)
                    setOpen(false)
                    return
                }
                setItem((before) => ({ ...before, title: "" }))
                requestAnimationFrame(() => title.current?.focus())
            },
        )
    }

    return {
        open,
        setOpen,
        dialog,
        setDialog,
        title,
        item,
        set,
        template,
        chooseTemplate,
        submit,
        another,
        keepOpen(on: boolean) {
            setAnother(on)
            localStorage.setItem(anotherKey, String(on))
        },
    }
}
