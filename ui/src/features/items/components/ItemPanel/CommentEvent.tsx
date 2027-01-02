import { useQuery } from "@tanstack/react-query"
import { useState, type ReactNode } from "react"
import { textVersionsOptions } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Faces, Name } from "../../../../shared/components/People"
import { withoutFilesText } from "../../../../shared/editor/filesText"
import { Markdown } from "../../../../shared/editor/Markdown"
import { CommentFiles } from "../../../../shared/files/Attachments"
import { DateText } from "../../../../shared/components/DateText"
import { usePanel, type Entry } from "./context"
import { lineFace, lineLook } from "./styles"
import { VersionList, VersionsDialog } from "./TextVersions"

export const commentFields = new Set([
    "comment",
    "comment edited",
    "comment deleted",
    "comment restored",
    "reaction",
])

export const linkLook = "underline underline-offset-2 hover:text-primary-text"

export function CommentEvent({ entry: h, below }: { entry: Entry; below?: ReactNode }) {
    const [open, setOpen] = useState(false)
    const id = h.commentId ?? h.id
    const word = (text: string) =>
        id ? (
            <button type="button" className={linkLook} onClick={() => setOpen(true)}>
                {text}
            </button>
        ) : (
            <span title="Deleted for good">{text}</span>
        )
    let said: ReactNode = <>{word("commented")} on the item</>
    if (h.field === "comment edited") said = <>edited a {word("comment")}</>
    else if (h.field === "comment deleted") said = <>deleted a {word("comment")}</>
    else if (h.field === "comment restored") said = <>restored a {word("comment")}</>
    else if (h.field === "reaction") said = reacted(h, word("comment"))
    else if (h.replyTo) said = <>replied to a {word("comment")}</>
    return (
        <EventLine entry={h} said={said}>
            {below}
            {open && <CommentDialog id={id} deleted={h.commentGone} close={() => setOpen(false)} />}
        </EventLine>
    )
}

/** "reacted 👍 to Ann's comment", or the reaction taken back, where "comment" opens it. */
function reacted(h: Entry, comment: ReactNode) {
    const whose = (h.commentAuthor || "someone") + "'s "
    return h.newValue ? (
        <>
            reacted {h.newValue} to {whose}
            {comment}
        </>
    ) : (
        <>
            removed reaction {h.oldValue} from {whose}
            {comment}
        </>
    )
}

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
        <li className={lineLook}>
            <span className={lineFace}>
                <Faces people={[{ id: h.actorId, name: h.name }]} />
            </span>
            <div className="min-w-0 flex-1">
                <strong>
                    <Name badge id={h.actorId} name={h.name} />
                </strong>{" "}
                {said} · <DateText at={h.at} form="recent" />
                {children}
            </div>
        </li>
    )
}

function CommentDialog({
    id,
    deleted,
    close,
}: {
    id: number
    deleted: boolean
    close: () => void
}) {
    const { url, detail, history } = usePanel()
    const pilot = history.answers.has(id)
    const versions = useQuery(textVersionsOptions(url, id))
    const first = versions.data?.at(-1)
    return (
        <VersionsDialog
            title={first ? "Comment by " + first.editor : "Comment"}
            about={first && <DateText at={first.editedAt} />}
            close={close}
        >
            <ErrorText error={versions.error} />
            {deleted && (
                <p className="text-sm text-ink-faint">
                    {versions.data?.length === 0
                        ? "This comment was deleted for good."
                        : "This comment is deleted. The Comments tab can bring it back."}
                </p>
            )}
            {!versions.data && !versions.error && (
                <p className="text-sm text-ink-faint">Loading…</p>
            )}
            {versions.data?.[0] && (
                <Markdown text={withoutFilesText(versions.data[0].body)} pilot={pilot} />
            )}
            <CommentFiles
                files={(detail?.attachments ?? []).filter((f) => f.commentId === id)}
                base={url + "/attachments/"}
            />
            {(versions.data?.length ?? 0) > 1 && (
                <>
                    <h3 className="text-sm font-semibold">Versions</h3>
                    <VersionList url={url} comment={id} pilot={pilot} />
                </>
            )}
        </VersionsDialog>
    )
}
