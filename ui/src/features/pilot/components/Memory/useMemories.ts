import type { Memory } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { useDeferredValue, useState } from "react"
import {
    addMemoryOptions,
    changeMemoryOptions,
    memoriesOptions,
    memoryKeys,
    removeAllMemoriesOptions,
    removeMemoryOptions,
    switchMemoryOptions,
} from "../../../../shared/api/hooks/memories"
import { useAction } from "../../../../shared/api/useAction"
import { confirm } from "../../../../shared/lib/confirm"

/** The Memory page's list, its search, the memory open in the dialog, and what a row can do. */
export function useMemories(workspace: string) {
    const [search, setSearch] = useState("")
    const q = useDeferredValue(search.trim())
    const [dialog, setDialog] = useState<{ text: string; editing?: string } | null>(null)
    const list = useQuery(memoriesOptions(workspace, q))
    const refresh = [memoryKeys.all(workspace)]
    const add = useAction(addMemoryOptions(), refresh)
    const change = useAction(changeMemoryOptions(), refresh)
    const remove = useAction(removeMemoryOptions(), refresh)
    const removeAll = useAction(removeAllMemoriesOptions(), refresh)
    const turn = useAction(switchMemoryOptions(), refresh)
    const close = () => setDialog(null)
    return {
        search,
        setSearch,
        searching: q !== "",
        list,
        dialog,
        close,
        create: () => setDialog({ text: "" }),
        edit: (m: Memory) => setDialog({ text: m.text, editing: m.id }),
        save: (text: string) =>
            dialog?.editing
                ? change.mutate({ memory: dialog.editing, body: { text } }, { onSuccess: close })
                : add.mutate({ text }, { onSuccess: close }),
        saving: add.isPending || change.isPending,
        saveError: add.error ?? change.error,
        switch: (on: boolean) => turn.mutate(on),
        switching: turn.isPending,
        remove: (m: Memory) =>
            confirm(
                {
                    title: "Delete this memory?",
                    about: `Pilot forgets "${m.text}". This cannot be undone.`,
                    action: "Delete",
                    danger: true,
                },
                () => remove.mutate(m.id),
            ),
        removeAll: (count: number) =>
            confirm(
                {
                    title: `Delete all ${count} memories?`,
                    about: "Pilot forgets everything it remembers for you. This cannot be undone.",
                    action: "Delete all",
                    danger: true,
                },
                () => removeAll.mutate(),
            ),
        error: remove.error ?? removeAll.error ?? turn.error,
    }
}

export type Memories = ReturnType<typeof useMemories>
