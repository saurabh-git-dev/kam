import { Button } from "@kam/ui"
import {
    Copy,
    Link2,
    Maximize2,
    MoreHorizontal,
    Pencil,
    Reply,
    Share2,
    Trash2,
} from "@kam/ui/icons"
import { useState } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Copied, useCopied } from "../../../../shared/components/Loading"
import { confirm } from "../../../../shared/lib/confirm"
import { copy } from "../../../../shared/lib/copy"
import { withoutFilesText } from "../../../../shared/editor/FileForm"
import { pilotMarkdown } from "../../../../shared/editor/pilotText"
import { ActionMenu, type MenuEntry } from "../../../board/components/ProjectBoard/ActionMenu"
import { SharedComment, useShareComment } from "../../SlackThreads"
import { usePanel, type Entry } from "./context"

/** The buttons of a comment: read it large, reply, and a menu with the rest. */
export function CommentActions({ entry: h }: { entry: Entry }) {
    const { url, canComment, commenting } = usePanel()
    if (h.field !== "comment" || commenting.editing === h.id) return null
    return (
        <>
            <SharedComment itemURL={url} commentId={h.id} />
            <Button
                variant="ghost"
                size="icon-sm"
                title="Open in a large view"
                aria-label={"Open the comment by " + h.name + " in a large view"}
                onClick={() => commenting.setReading(h.id)}
            >
                <Maximize2 size={14} />
            </Button>
            {canComment && (
                <Button
                    variant="ghost"
                    size="icon-sm"
                    title="Reply"
                    aria-label={"Reply to " + h.name}
                    onClick={() => commenting.setReplying(h.id)}
                >
                    <Reply size={14} />
                </Button>
            )}
            <CommentMenu entry={h} />
        </>
    )
}

function CommentMenu({ entry: h }: { entry: Entry }) {
    const { url, at, itemLink, canComment, canManage, write, detail, history, commenting } =
        usePanel()
    const share = useShareComment(url, h.id)
    const [copied, setCopied] = useCopied()
    const [copyError, setCopyError] = useState<Error | null>(null)
    const copyNow = (text: string | Promise<string>) =>
        Promise.resolve(text).then(copy).then(setCopied, setCopyError)
    const text = withoutFilesText(h.newValue)
    const entries: MenuEntry[] = [
        ...(canComment && h.mine
            ? [{ label: "Edit", icon: Pencil, run: () => commenting.setEditing(h.id) }]
            : []),
        {
            label: "Copy text",
            icon: Copy,
            run: () => copyNow(history.answers.has(h.id) ? pilotMarkdown(text) : text),
        },
        { label: "Copy link", icon: Link2, run: () => copyNow(itemLink + "#comment-" + h.id) },
        ...(canComment ? share.entries.map((e) => ({ ...e, icon: Share2 })) : []),
    ]
    if (canComment && (h.mine || canManage))
        entries.push("-", {
            label: "Delete",
            icon: Trash2,
            danger: true,
            run: () =>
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
                ),
        })
    return (
        <>
            <ActionMenu
                title="Comment"
                entries={entries}
                narrow
                trigger={
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="relative"
                        title="More"
                        aria-label={"More for the comment by " + h.name}
                        disabled={write.isPending || share.change.isPending}
                    >
                        <MoreHorizontal size={14} />
                        <Copied show={copied} />
                    </Button>
                }
            />
            <ErrorText error={copyError ?? share.change.error} />
        </>
    )
}
