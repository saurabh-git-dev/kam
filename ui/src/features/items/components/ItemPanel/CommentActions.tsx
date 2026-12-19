import { Button } from "@kam/ui"
import { Maximize2, Pencil, Reply, Trash2 } from "@kam/ui/icons"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { confirm } from "../../../../shared/lib/confirm"
import { CopyLink, CopyText } from "../../../../shared/components/linked"
import { withoutFilesText } from "../../../../shared/editor/FileForm"
import { pilotMarkdown } from "../../../../shared/editor/pilotText"
import { ShareComment } from "../../SlackThreads"
import { usePanel, type Entry } from "./context"

/** The buttons of a comment: read it large, copy it, and for who may comment reply, edit, share and delete. */
export function CommentActions({ entry: h }: { entry: Entry }) {
    const { url, at, itemLink, canComment, canManage, write, detail, history, commenting } =
        usePanel()
    if (h.field !== "comment" || commenting.editing === h.id) return null
    return (
        <>
            <Button
                variant="ghost"
                size="icon-sm"
                title="Open in a large view"
                aria-label={"Open the comment by " + h.name + " in a large view"}
                onClick={() => commenting.setReading(h.id)}
            >
                <Maximize2 size={14} />
            </Button>
            <CopyLink label="Copy link to comment" link={() => itemLink + "#comment-" + h.id} />
            <CopyText
                label={"Copy the comment by " + h.name + " as Markdown"}
                title="Copy as Markdown"
                text={() =>
                    history.answers.has(h.id)
                        ? pilotMarkdown(withoutFilesText(h.newValue))
                        : withoutFilesText(h.newValue)
                }
                done="Markdown copied"
            />
            {canComment && (
                <>
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        title="Reply"
                        aria-label={"Reply to " + h.name}
                        onClick={() => commenting.setReplying(h.id)}
                    >
                        <Reply size={14} />
                    </Button>
                    {h.mine && (
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            title="Edit comment"
                            aria-label="Edit comment"
                            onClick={() => commenting.setEditing(h.id)}
                        >
                            <Pencil size={14} />
                        </Button>
                    )}
                    <ShareComment itemURL={url} commentId={h.id} />
                    {(h.mine || canManage) && (
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            className="hover:text-red-500"
                            title="Delete comment"
                            aria-label="Delete comment"
                            disabled={write.isPending}
                            onClick={() =>
                                confirm(
                                    {
                                        title: detail?.attachments.some((f) => f.commentId === h.id)
                                            ? "Delete this comment and its files?"
                                            : "Delete this comment?",
                                        about: "This can’t be undone. Copies shared to Slack stay there.",
                                        action: "Delete",
                                        danger: true,
                                    },
                                    () =>
                                        write.mutate({
                                            run: () =>
                                                itemsApi.removeComment({
                                                    ...at,
                                                    comment: String(h.id),
                                                    body: {},
                                                }),
                                        }),
                                )
                            }
                        >
                            <Trash2 size={14} />
                        </Button>
                    )}
                </>
            )}
        </>
    )
}
