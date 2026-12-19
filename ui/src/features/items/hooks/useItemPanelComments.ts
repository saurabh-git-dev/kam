import { useState } from "react"
import { draftsOf } from "../../../shared/lib/drafts"

/**
 * Which comment is being edited, answered or read in the large view, and which long threads are open. A reply or an
 * edit that was typed but not sent opens again where it was.
 */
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

/** The start of the key under which unsent comments of this item are kept for the person. */
export function draftKey(email: string, url: string) {
    return email + ":" + url + "/comments:"
}
