import type { DeletedCommentsRow } from "@kam/api"
import { Button } from "@kam/ui"
import { useState, type ReactNode } from "react"
import {
    itemKeys,
    purgeCommentOptions,
    restoreCommentOptions,
} from "../../../../shared/api/hooks/items"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { confirm } from "../../../../shared/lib/confirm"
import { agoText, fullText } from "../../../../shared/lib/dates"
import { usePanel } from "./context"
import { VersionList, VersionsDialog } from "./TextVersions"

/** A deleted comment in its place in the thread: one faded line, with its replies `below`. */
export function DeletedComment({
    comment,
    below,
}: {
    comment: DeletedCommentsRow
    below?: ReactNode
}) {
    const [open, setOpen] = useState(false)
    return (
        <li id={"comment-" + comment.id} className="py-1">
            <button
                type="button"
                className="flex w-full items-center gap-3 text-xs text-muted hover:text-foreground"
                onClick={() => setOpen(true)}
            >
                <span className="h-px grow bg-line" />
                {comment.author}'s comment was deleted
                <span className="h-px grow bg-line" />
            </button>
            {below}
            {open && <DeletedDialog comment={comment} close={() => setOpen(false)} />}
        </li>
    )
}

/** What the comment said, who deleted it and when, and bringing it back or deleting it for good. */
export function DeletedDialog({
    comment,
    close,
}: {
    comment: DeletedCommentsRow
    close: () => void
}) {
    const { url, canManage } = usePanel()
    const refresh = [itemKeys.detail(url)]
    const restore = useAction(restoreCommentOptions(url), refresh, close)
    const purge = useAction(purgeCommentOptions(url), refresh, close)
    const busy = restore.isPending || purge.isPending
    const when = comment.deletedAt
    return (
        <VersionsDialog
            title={comment.author + "'s deleted comment"}
            about={
                <>
                    Deleted by {comment.deletedBy || "someone who is gone"}{" "}
                    <time dateTime={when} title={fullText(when)}>
                        {agoText(when)}
                    </time>
                    .
                </>
            }
            close={close}
        >
            <VersionList url={url} comment={comment.id} />
            <ErrorText error={restore.error ?? purge.error} />
            {(comment.mine || canManage) && (
                <div className="flex justify-end gap-2">
                    {canManage && (
                        <Button
                            variant="destructive"
                            disabled={busy}
                            onClick={() =>
                                confirm(
                                    {
                                        title: "Delete this comment for good?",
                                        about: "Its text and versions go, and the line in the thread too. Its replies stay.",
                                        action: "Delete for good",
                                        danger: true,
                                    },
                                    () => purge.mutate(comment.id),
                                )
                            }
                        >
                            Delete for good
                        </Button>
                    )}
                    <Button disabled={busy} onClick={() => restore.mutate(comment.id)}>
                        Restore
                    </Button>
                </div>
            )}
        </VersionsDialog>
    )
}
