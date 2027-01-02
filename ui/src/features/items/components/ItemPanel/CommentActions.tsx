import { IconButton, toast } from "@kam/ui"
import {
    Copy,
    History,
    Link2,
    Maximize2,
    MoreHorizontal,
    Pencil,
    Reply,
    Share2,
    Trash2,
} from "@kam/ui/icons"
import { useState } from "react"
import { editCommentOptions, itemKeys, itemsApi } from "../../../../shared/api/hooks/items"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Copied, useCopied } from "../../../../shared/components/Loading"
import { confirm } from "../../../../shared/lib/confirm"
import { copy } from "../../../../shared/lib/copy"
import { withoutFilesText } from "../../../../shared/editor/filesText"
import { pilotMarkdown } from "../../../../shared/editor/pilotText"
import { ActionMenu, type MenuEntry } from "../../../board/components/ProjectBoard/ActionMenu"
import { useNarrowPanel } from "../../hooks/useNarrowPanel"
import { SharedComment, useShareComment } from "../../SlackThreads"
import { usePanel, type Entry } from "./context"
import { startEdit, startReply } from "./ComposerModes"
import { ReactButton } from "./Reactions"
import { VersionList, VersionsDialog } from "./TextVersions"

export function CommentActions({ entry: h }: { entry: Entry }) {
    const { url, canComment, commenting } = usePanel()
    if (h.field !== "comment" || commenting.editing === h.id) return null
    return (
        <>
            <SharedComment itemURL={url} commentId={h.id} />
            {/* Opacity, so the header never shifts; kept shown while one of their menus is open or an error shows. */}
            <span className="flex items-center opacity-0 transition-opacity duration-120 group-focus-within/entry:opacity-100 group-hover/entry:opacity-100 has-aria-expanded:opacity-100 has-[[role=alert]]:opacity-100 motion-reduce:transition-none pointer-coarse:opacity-100">
                <ReactButton entry={h} />
                {canComment && (
                    <IconButton
                        label={"Reply to " + h.name}
                        tip="Reply"
                        onClick={() => startReply(commenting, h.id)}
                    >
                        <Reply size={14} />
                    </IconButton>
                )}
                <CommentMenu entry={h} />
            </span>
        </>
    )
}

function CommentMenu({ entry: h }: { entry: Entry }) {
    const { url, at, itemLink, canComment, canManage, write, detail, history, commenting } =
        usePanel()
    const share = useShareComment(url, h.id)
    // On a phone the copy buttons are in the menu, so the name and the time keep the card's header to one line.
    const phone = useNarrowPanel()
    const [copied, setCopied] = useCopied()
    const [copyError, setCopyError] = useState<Error | null>(null)
    const [versions, setVersions] = useState(false)
    const done = () => (phone ? toast({ title: "Copied" }) : setCopied())
    const copyNow = (text: string | Promise<string>) =>
        Promise.resolve(text).then(copy).then(done, setCopyError)
    const text = withoutFilesText(h.newValue)
    const copyText = () => copyNow(history.answers.has(h.id) ? pilotMarkdown(text) : text)
    const copyLink = () => copyNow(itemLink + "#comment-" + h.id)
    const entries: MenuEntry[] = [
        ...(phone
            ? [
                  { label: "Copy text", icon: Copy, run: copyText },
                  { label: "Copy link", icon: Link2, run: copyLink },
              ]
            : []),
        { label: "Open in a large view", icon: Maximize2, run: () => commenting.setReading(h.id) },
        ...(canComment && h.mine
            ? [{ label: "Edit", icon: Pencil, run: () => startEdit(commenting, h.id) }]
            : []),
        ...(history.revised.includes(h.id)
            ? [{ label: "Versions", icon: History, run: () => setVersions(true) }]
            : []),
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
                        about: "It’s marked as deleted, not erased.",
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
            {!phone && (
                <>
                    <IconButton
                        className="relative"
                        label={"Copy the text of the comment by " + h.name}
                        tip="Copy text"
                        onClick={copyText}
                    >
                        <Copy size={14} />
                        <Copied show={copied} />
                    </IconButton>
                    <IconButton
                        label={"Copy a link to the comment by " + h.name}
                        tip="Copy link"
                        onClick={copyLink}
                    >
                        <Link2 size={14} />
                    </IconButton>
                </>
            )}
            <ActionMenu
                title="Comment"
                entries={entries}
                narrow
                trigger={
                    <IconButton
                        className="relative"
                        label={"More for the comment by " + h.name}
                        tip="More"
                        disabled={write.isPending || share.change.isPending}
                    >
                        <MoreHorizontal size={14} />
                    </IconButton>
                }
            />
            <ErrorText error={copyError ?? share.change.error} />
            {versions && (
                <CommentVersions
                    entry={h}
                    mine={canComment && h.mine}
                    close={() => setVersions(false)}
                />
            )}
        </>
    )
}

function CommentVersions({
    entry,
    mine,
    close,
}: {
    entry: Entry
    mine: boolean
    close: () => void
}) {
    const { url, history } = usePanel()
    const restore = useAction(editCommentOptions(url), [itemKeys.detail(url)], close)
    return (
        <VersionsDialog title={"Versions of the comment by " + entry.name} close={close}>
            <VersionList
                url={url}
                comment={entry.id}
                pilot={history.answers.has(entry.id)}
                busy={restore.isPending}
                restore={
                    mine
                        ? (body) => restore.mutate({ comment: entry.id, body: { body } })
                        : undefined
                }
            />
            <ErrorText error={restore.error} />
        </VersionsDialog>
    )
}
