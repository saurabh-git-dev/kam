import { useState } from "react"
import { readDraft } from "../../../shared/lib/drafts"

/** A reply that was just sent, which glows for a moment: the thread it went to and the newest comment before it. */
export type SentReply = { localId: string; thread: number; after: number | null }

export function useItemPanelComments(drafts: string) {
    // The one comment box keeps whom it answers with its text; an edit is never kept.
    const [editing, setEditing] = useState<number | null>(null)
    const [reading, setReading] = useState<number | null>(null)
    const [replying, setReplying] = useState<number | null>(
        () => readDraft<{ replyTo?: number }>(drafts + "new")?.replyTo ?? null,
    )
    const [sent, setSent] = useState<SentReply | null>(null)
    const [openThreads, setOpenThreads] = useState<ReadonlySet<number>>(new Set())
    return {
        editing,
        setEditing,
        reading,
        setReading,
        replying,
        setReplying,
        sent,
        /** Makes a reply glow, and lets it go after a moment. */
        glow: (reply: SentReply) => {
            setSent(reply)
            setTimeout(() => setSent((now) => (now === reply ? null : now)), 2500)
        },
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
