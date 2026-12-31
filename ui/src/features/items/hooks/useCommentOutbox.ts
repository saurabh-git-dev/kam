import { useCallback, useEffect, useState, useSyncExternalStore } from "react"
import { itemKeys } from "../../../shared/api/hooks/items"
import { useAction } from "../../../shared/api/useAction"
import { useMe } from "../../../shared/lib/me"
import type { OutboxRecord, Written } from "../../../shared/lib/outbox"
import { commentOutbox } from "../commentOutbox"

type Run = { localId: string; how: "send" | "retry" | "recover" }

/** The person's comments on the item that kam does not have yet, and what they can do with them. */
export function useCommentOutbox(url: string, onSave: () => void, outbox = commentOutbox) {
    const me = useMe().data
    const all = useSyncExternalStore(outbox.subscribe, outbox.list)
    // The comment put back in the form.
    const [editing, setEditing] = useState<OutboxRecord | null>(null)
    const { mutate } = useAction(
        {
            mutationKey: ["comment", url],
            // The outbox says itself what fails. Without a connection the mutation would wait and send by itself later.
            networkMode: "always",
            mutationFn: ({ localId, how }: Run) => outbox[how](localId),
        },
        [itemKeys.detail(url)],
        (_, { localId }) => {
            outbox.drop(localId)
            onSave()
        },
    )
    const author = me?.id
    useEffect(() => {
        if (!author) return
        void outbox.load(url, author).then((cutShort) => {
            for (const localId of cutShort) mutate({ localId, how: "recover" })
        })
    }, [outbox, url, author, mutate])
    return {
        me,
        waiting: all.filter((one) => one.item === url && one.author === author),
        /** Shows the comment at once and sends it in the background. `after` is the newest comment, if known. */
        write: async (
            written: Written,
            after: number | null,
            to: { replyTo: number; thread: number } | null = null,
        ) => {
            const localId = await outbox.add({
                author: me!.id,
                item: url,
                replyTo: to?.replyTo ?? null,
                thread: to?.thread ?? null,
                body: written.body,
                attachments: written.files.map((file) => ({ file })),
                images: written.images,
                after,
            })
            mutate({ localId, how: "send" })
            return localId
        },
        retry: (localId: string) => mutate({ localId, how: "retry" }),
        remove: (localId: string) => void outbox.remove(localId),
        editing,
        edit: (one: OutboxRecord) => {
            setEditing(one)
            void outbox.remove(one.localId)
        },
        /** The form that took it closed. Another comment may be in a form by then. */
        stopEditing: useCallback(
            (one: OutboxRecord) => setEditing((now) => (now === one ? null : now)),
            [],
        ),
    }
}
export type ItemOutbox = ReturnType<typeof useCommentOutbox>
