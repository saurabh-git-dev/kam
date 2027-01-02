import { useMutation } from "@tanstack/react-query"
import { afterEvent, farLook, postBody, postHead, postLook } from "./styles"
import type { ReactNode } from "react"
import { editCommentOptions } from "../../../../shared/api/hooks/items"
import { Faces } from "../../../../shared/components/People"
import { FileForm } from "../../../../shared/editor/FileForm"
import { withoutFilesText } from "../../../../shared/editor/filesText"
import { CommentFiles } from "../../../../shared/files/Attachments"
import { Shimmer } from "../../../board/Shimmer"
import { PilotPrivate, PilotWaiting } from "../../../pilot/PilotReply"
import { ActivityChange } from "../../ActivityChange"
import { SharedCopyNote } from "../../SlackThreads"
import { Answers, Byline, mergedBody } from "./Byline"
import { CommentActions } from "./CommentActions"
import { PilotFace } from "./PilotFace"
import { Reactions } from "./Reactions"
import { usePanel, type Entry } from "./context"

/** A comment as a card: who and when with the actions in its header, then the text, its files and reactions. */
export function HistoryEntry({ entry: h, below }: { entry: Entry; below?: ReactNode }) {
    const { url, detail, states, labels, workspace, history, commenting } = usePanel()
    const { unreadComments, newFrom } = usePanel()
    const unread = unreadComments.includes(h.id)
    const editing = commenting.editing === h.id
    const files = detail?.attachments ?? []
    const comment = h.field === "comment"
    const line = (
        <li
            id={comment ? "comment-" + h.id : undefined}
            className={
                "group/entry mb-3 [--face:--spacing(5.5)] " +
                afterEvent +
                " " +
                farLook +
                (unread ? " relative rounded-lg" : "")
            }
        >
            {unread && <Shimmer />}
            <article className={postLook}>
                <div className={postHead}>
                    {history.answers.has(h.id) ? (
                        <PilotFace entry={h} />
                    ) : (
                        <Faces people={[{ id: h.actorId, name: h.name }]} />
                    )}
                    <span className="min-w-0 flex-1">
                        <Byline entry={h} />
                    </span>
                    <span className="flex flex-none items-center">
                        <CommentActions entry={h} />
                    </span>
                </div>
                <div className={postBody}>
                    {h.replyTo && <Answers one={h} all={history.comments} />}
                    {editing ? (
                        <EditComment entry={h} />
                    ) : (
                        (mergedBody(h, history.mergeRefs) ?? (
                            <ActivityChange
                                states={states}
                                labels={labels}
                                field={h.field}
                                oldValue={h.oldValue}
                                newValue={h.newValue}
                                oldPerson={h.oldPerson}
                                newPerson={h.newPerson}
                                pilot={history.answers.has(h.id)}
                            />
                        ))
                    )}
                    {comment && !editing && (
                        <CommentFiles
                            files={files.filter((f) => f.commentId === h.id)}
                            base={url + "/attachments/"}
                        />
                    )}
                    {comment && !editing && <Reactions entry={h} />}
                    {comment && (
                        <>
                            <PilotWaiting reply={history.replyTo(h.id)} />
                            <PilotPrivate reply={history.answers.get(h.id)} workspace={workspace} />
                        </>
                    )}
                </div>
            </article>
            {below}
        </li>
    )
    if (newFrom !== h.id) return line
    return (
        <>
            <NewLine />
            {line}
        </>
    )
}

/** Over the first comment the person had not read when they came to it. */
const NewLine = () => (
    <li
        data-new-line
        className="mb-2 flex items-center gap-2 text-xs font-medium text-primary-text before:h-px before:flex-1 before:bg-current after:h-px after:flex-1 after:bg-current"
    >
        New
    </li>
)

function EditComment({ entry: h }: { entry: Entry }) {
    const { url, detail, drafts, people, refresh, commenting } = usePanel()
    const editComment = useMutation(editCommentOptions(url))
    return (
        <FileForm
            className="mt-2"
            itemURL={url}
            canAttach={!!detail?.attachmentsEnabled}
            available={detail?.attachments}
            draft={drafts + "edit:" + h.id}
            label="Edit comment"
            defaultValue={withoutFilesText(h.newValue)}
            rows={4}
            required
            autoFocus
            people={people}
            existing={detail?.attachments.filter((f) => f.commentId === h.id)}
            note={<SharedCopyNote itemURL={url} commentId={h.id} />}
            submit="Save comment"
            save={async (body, files, removeFiles) => {
                await editComment
                    .mutateAsync({ comment: h.id, body: { body, files, removeFiles } })
                    .catch((problem) => {
                        throw new Error("Could not save the comment. Reload and try again.", {
                            cause: problem,
                        })
                    })
                await refresh()
                commenting.setEditing(null)
            }}
            cancel={() => commenting.setEditing(null)}
        />
    )
}
