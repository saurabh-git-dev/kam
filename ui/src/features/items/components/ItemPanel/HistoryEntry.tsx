import { useMutation } from "@tanstack/react-query"
import { entryLook, farLook } from "./styles"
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
import { Reactions } from "./Reactions"
import { usePanel, type Entry } from "./context"

export function HistoryEntry({ entry: h, below }: { entry: Entry; below?: ReactNode }) {
    const { url, detail, states, labels, workspace, current, history, commenting } = usePanel()
    const { unreadComments, newFrom } = usePanel()
    const unread = unreadComments.includes(h.id)
    const editing = commenting.editing === h.id
    const files = detail?.attachments ?? []
    const line = (
        <li
            id={h.field === "comment" ? "comment-" + h.id : undefined}
            className={
                entryLook + " group/entry " + farLook + (unread ? " relative rounded-md" : "")
            }
        >
            {unread && <Shimmer />}
            <Faces people={[{ id: h.actorId, name: h.name }]} />
            <div className="min-w-0 flex-1">
                <div className="flex items-start gap-1">
                    <div className="min-w-0 flex-1">
                        <Byline entry={h} />
                        {h.replyTo && (
                            <Answers
                                one={h}
                                all={history.comments}
                                always={current === "Activities"}
                            />
                        )}
                    </div>
                    <div className="flex max-w-1/2 flex-wrap items-center text-muted-foreground [&_button:not([role=dialog]_*)]:size-5.5 max-[721px]:[&_button:not([role=dialog]_*)]:h-9 max-[721px]:[&_button:not([role=dialog]_*)]:w-8">
                        {" "}
                        <CommentActions entry={h} />
                    </div>
                </div>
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
                {h.field === "comment" && !editing && (
                    <CommentFiles
                        files={files.filter((f) => f.commentId === h.id)}
                        base={url + "/attachments/"}
                    />
                )}
                {h.field === "comment" && !editing && <Reactions entry={h} />}
                {h.field === "comment" && (
                    <>
                        <PilotWaiting reply={history.replyTo(h.id)} />
                        <PilotPrivate reply={history.answers.get(h.id)} workspace={workspace} />
                    </>
                )}
                {below}
            </div>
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
        className="mb-2 flex items-center gap-2 text-[11px] font-medium text-accent before:h-px before:flex-1 before:bg-current after:h-px after:flex-1 after:bg-current"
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
