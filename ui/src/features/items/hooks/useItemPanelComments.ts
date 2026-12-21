import { useState } from "react"
import { draftsOf } from "../../../shared/lib/drafts"

export function useItemPanelComments(drafts: string) {
    const unsent = (kind: string) => Number(draftsOf(drafts + kind)[0]) || null
    const [editing, setEditing] = useState<number | null>(() => unsent("edit:"))
    const [reading, setReading] = useState<number | null>(null)
    const [replying, setReplying] = useState<number | null>(() => unsent("reply:"))
    const [openThreads, setOpenThreads] = useState<ReadonlySet<number>>(new Set())
    return {
        editing,
        setEditing,
        reading,
        setReading,
        replying,
        setReplying,
        openThreads,
        toggleThread: (thread: number) =>
            setOpenThreads((old) => {
                const next = new Set(old)
                if (!next.delete(thread)) next.add(thread)
                return next
            }),
        openThread: (thread: number) => setOpenThreads((old) => new Set(old).add(thread)),
    }
}
export type CommentState = ReturnType<typeof useItemPanelComments>

export function draftKey(email: string, url: string) {
    return email + ":" + url + "/comments:"
}
