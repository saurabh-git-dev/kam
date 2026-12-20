import { useState, type ReactNode } from "react"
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
    const { detail, history } = usePanel()
    const [open, setOpen] = useState(false)
    const id = h.field === "comment" ? h.id : Number(h.newValue)
    const live = history.comments.find((one) => one.id === id)
    const gone = detail?.deletedComments.find((one) => one.id === id)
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
            {open && live && <CommentDialog entry={live} close={() => setOpen(false)} />}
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

/** A comment by itself: its text and files, who wrote it when, and its versions if it was edited. */
function CommentDialog({ entry: h, close }: { entry: Entry; close: () => void }) {
    const { url, detail } = usePanel()
    return (
        <VersionsDialog
            title={"Comment by " + h.name}
            about={
                <time dateTime={h.at} title={fullText(h.at)}>
                    {agoText(h.at)}
                </time>
            }
            close={close}
        >
            <Markdown text={withoutFilesText(h.newValue)} />
            <CommentFiles
                files={(detail?.attachments ?? []).filter((f) => f.commentId === h.id)}
                base={url + "/attachments/"}
            />
            {h.editedAt && (
                <>
                    <h3 className="text-sm font-semibold">Versions</h3>
                    <VersionList url={url} comment={h.id} />
                </>
            )}
        </VersionsDialog>
    )
}
