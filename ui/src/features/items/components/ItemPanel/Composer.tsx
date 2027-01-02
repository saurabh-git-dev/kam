import { cn } from "@kam/ui"
import { Check } from "@kam/ui/icons"
import { useMutation } from "@tanstack/react-query"
import { useEffect, useMemo, useState } from "react"
import { editCommentOptions } from "../../../../shared/api/hooks/items"
import { FileForm } from "../../../../shared/editor/FileForm"
import { withoutFilesText } from "../../../../shared/editor/filesText"
import type { OutboxRecord } from "../../../../shared/lib/outbox"
import { showsComments } from "../../feedFilters"
import type { ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { SharedCopyNote } from "../../SlackThreads"
import { EditStrip, firstWords, ReplyStrip } from "./ComposerModes"
import { usePanel } from "./context"
import { waitingLine } from "./WaitingComment"

/** On a phone, the composer's placeholder is short. */
const shortPlaceholder =
    "max-md:[&_.tiptap:is(:empty,:has(>p:only-child>br:only-child))]:before:[content:'Write_a_comment…']!"

const composerLook = cn(
    // oxlint-disable-next-line better-tailwindcss/no-unknown-classes -- the editor and the Reply button find it by its name: it stands at the bottom of the panel, so its box grows upwards
    "composer flex-none border-t border-line px-4 py-3 data-dragging:outline-2 data-dragging:-outline-offset-4 data-dragging:outline-primary data-dragging:outline-dashed max-md:px-3 [&>div+div]:mt-2",
    shortPlaceholder,
)

/** The newest comment of the item, while it is known. */
function newestComment({ reading, commentIds }: ItemPanelHistory) {
    return reading.pending || reading.error ? null : Math.max(0, ...commentIds)
}

/** Lets go of the comment put back in the box once the box closes. */
function useMore(more: OutboxRecord | null) {
    const { stopEditing } = usePanel().outbox
    useEffect(() => {
        if (more) return () => stopEditing(more)
    }, [more, stopEditing])
    return useMemo(
        () => more && { ...more, files: more.attachments.map((one) => one.file) },
        [more],
    )
}

/**
 * The one comment box, at the bottom of the panel. It writes a comment, a reply once Reply is pressed, or changes a
 * comment once Edit is. While it changes one, what it held before waits, hidden, and comes back afterwards.
 */
export function Composer({ added }: { added: () => void }) {
    const { editing } = usePanel().commenting
    return (
        <>
            <NewComment added={added} hidden={editing !== null} />
            {editing !== null && <EditComment key={editing} id={editing} />}
        </>
    )
}

function NewComment({ added, hidden }: { added: () => void; hidden: boolean }) {
    const { url, detail, drafts, people, filter, setFilter, history, outbox, commenting } =
        usePanel()
    const { replying } = commenting
    // A new turn opens an empty box, after a reply, without the scroll to the newest that `added` brings.
    const [turn, setTurn] = useState(0)
    const more = useMore(outbox.editing)
    const to = history.comments.find((one) => one.id === replying)
    const stop = () => commenting.setReplying(null)
    return (
        <FileForm
            key={turn}
            hidden={hidden}
            className={composerLook}
            itemURL={url}
            canAttach={!!detail?.attachmentsEnabled}
            available={detail?.attachments}
            draft={drafts + "new"}
            draftFields={replying === null ? undefined : { replyTo: replying }}
            more={more ?? undefined}
            label="Comment"
            rows={matchMedia("(min-width: 1280px)").matches ? 4 : 3}
            required
            people={people}
            submit={replying === null ? "Comment" : "Reply"}
            top={replying !== null && <ReplyStrip id={replying} to={to} stop={stop} />}
            escape={replying === null ? undefined : stop}
            expandable={
                replying === null
                    ? { title: "New comment" }
                    : {
                          title: "Replying to " + (to?.name ?? "an earlier comment"),
                          detail: to && firstWords(to),
                      }
            }
            handOver={async (written) => {
                const after = newestComment(history)
                // A reply goes to the end of its thread, whichever message of it it answers.
                const thread = replying === null ? null : (to?.replyTo ?? replying)
                const reply =
                    replying === null || thread === null ? null : { replyTo: replying, thread }
                const sent = await outbox.write(written, after, reply)
                if (outbox.editing) outbox.stopEditing(outbox.editing)
                if (!showsComments(filter)) setFilter("Activity")
                if (!reply) return added()
                stop()
                commenting.openThread(reply.thread)
                commenting.glow({ localId: sent, thread: reply.thread, after })
                setTurn(turn + 1)
                requestAnimationFrame(() =>
                    document
                        .getElementById(waitingLine(sent))
                        ?.scrollIntoView({ block: "center", behavior: "smooth" }),
                )
            }}
        />
    )
}

function EditComment({ id }: { id: number }) {
    const { url, detail, people, refresh, commenting, history } = usePanel()
    const editComment = useMutation(editCommentOptions(url))
    const h = history.comments.find((one) => one.id === id)
    const stop = () => commenting.setEditing(null)
    if (!h) return null
    return (
        <FileForm
            className={composerLook}
            itemURL={url}
            canAttach={!!detail?.attachmentsEnabled}
            available={detail?.attachments}
            label="Edit comment"
            defaultValue={withoutFilesText(h.newValue)}
            rows={4}
            required
            autoFocus
            people={people}
            existing={detail?.attachments.filter((f) => f.commentId === h.id)}
            note={<SharedCopyNote itemURL={url} commentId={h.id} />}
            submit="Save comment"
            sendIcon={<Check size={16} />}
            top={<EditStrip entry={h} stop={stop} />}
            escape={stop}
            expandable={{ title: "Editing comment", detail: firstWords(h) }}
            save={async (body, files, removeFiles) => {
                await editComment
                    .mutateAsync({ comment: h.id, body: { body, files, removeFiles } })
                    .catch((problem) => {
                        throw new Error("Could not save the comment. Reload and try again.", {
                            cause: problem,
                        })
                    })
                await refresh()
                stop()
            }}
        />
    )
}
