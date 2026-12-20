import { useQuery } from "@tanstack/react-query"
import { useState, type ReactNode } from "react"
import { textVersionsOptions } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Faces, Name } from "../../../../shared/components/People"
import { withoutFilesText } from "../../../../shared/editor/FileForm"
import { Markdown } from "../../../../shared/editor/Markdown"
import { CommentFiles } from "../../../../shared/files/Attachments"
import { agoText, fullText } from "../../../../shared/lib/dates"
import { usePanel, type Entry } from "./context"
import { DeletedDialog } from "./DeletedComment"
import { entryLook } from "./styles"
import { VersionList, VersionsDialog } from "./TextVersions"

/** The comment entries of the history: written, edited and deleted. Each names its comment. */
export const commentFields = new Set(["comment", "comment edited", "comment deleted"])

export const linkLook = "underline underline-offset-2 hover:text-(--link)"

/** A comment in the Activity tab: one line, whose word "comment" opens it. */
export function CommentEvent({ entry: h, below }: { entry: Entry; below?: ReactNode }) {
    const { history } = usePanel()
    const [open, setOpen] = useState(false)
    const id = h.field === "comment" ? h.id : Number(h.newValue)
    const live = history.live.has(id)
    const gone = history.deleted.find((one) => one.id === id)
    const word = (text: string) =>
        live || gone ? (
            <button type="button" className={linkLook} onClick={() => setOpen(true)}>
                {text}
            </button>
        ) : (
            <span title="Deleted for good">{text}</span>
        )
    let said: ReactNode = <>{word("commented")} on the item</>
    if (h.field === "comment edited") said = <>edited a {word("comment")}</>
    else if (h.field === "comment deleted") said = <>deleted a {word("comment")}</>
    else if (h.replyTo) said = <>replied to a {word("comment")}</>
    return (
        <EventLine entry={h} said={said}>
            {below}
            {open && live && <CommentDialog id={id} close={() => setOpen(false)} />}
            {open && !live && gone && <DeletedDialog comment={gone} close={() => setOpen(false)} />}
        </EventLine>
    )
}

/** One line of the Activity tab: who, what they did, and when. */
export function EventLine({
    entry: h,
    said,
    children,
}: {
    entry: Entry
    said: ReactNode
    children?: ReactNode
}) {
    return (
        <li className={entryLook}>
            <Faces people={[{ id: h.actorId, name: h.name }]} />
            <div className="min-w-0 flex-1">
                <strong>
                    <Name badge id={h.actorId} name={h.name} />
                </strong>{" "}
                <span className="text-muted">{said}</span> ·{" "}
                <time dateTime={h.at} title={fullText(h.at)}>
                    {agoText(h.at)}
                </time>
                {children}
            </div>
        </li>
    )
}

/** A comment by itself, read when it is opened: its text and files, who wrote it when, and its versions if it was edited. */
function CommentDialog({ id, close }: { id: number; close: () => void }) {
    const { url, detail } = usePanel()
    const versions = useQuery(textVersionsOptions(url, id))
    const first = versions.data?.at(-1)
    return (
        <VersionsDialog
            title={first ? "Comment by " + first.editor : "Comment"}
            about={
                first && (
                    <time dateTime={first.editedAt} title={fullText(first.editedAt)}>
                        {agoText(first.editedAt)}
                    </time>
                )
            }
            close={close}
        >
            <ErrorText error={versions.error} />
            {!versions.data && !versions.error && <p className="text-sm text-muted">Loading…</p>}
            {versions.data?.[0] && <Markdown text={withoutFilesText(versions.data[0].body)} />}
            <CommentFiles
                files={(detail?.attachments ?? []).filter((f) => f.commentId === id)}
                base={url + "/attachments/"}
            />
            {(versions.data?.length ?? 0) > 1 && (
                <>
                    <h3 className="text-sm font-semibold">Versions</h3>
                    <VersionList url={url} comment={id} />
                </>
            )}
        </VersionsDialog>
    )
}
