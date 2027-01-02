import { farLook, postBody, postHead, postLook } from "./styles"
import type { ReactNode } from "react"
import { cn } from "@kam/ui"
import { Faces } from "../../../../shared/components/People"
import { CommentFiles } from "../../../../shared/files/Attachments"
import { Shimmer } from "../../../board/Shimmer"
import { PilotPrivate, PilotWaiting } from "../../../pilot/PilotReply"
import { ActivityChange } from "../../ActivityChange"
import { Answers, Byline, mergedBody } from "./Byline"
import { CommentActions } from "./CommentActions"
import { Reactions } from "./Reactions"
import { sentLook } from "./ComposerModes"
import { usePanel, type Entry } from "./context"

/** A comment as a card: who and when with the actions in its header, then the text, its files and reactions. */
export function HistoryEntry({ entry: h, below }: { entry: Entry; below?: ReactNode }) {
    const { url, detail, states, labels, workspace, history, commenting } = usePanel()
    const { unreadComments, newFrom } = usePanel()
    const unread = unreadComments.includes(h.id)
    // The comment the box at the bottom answers or changes is outlined, and one it changes is faint meanwhile.
    const editing = commenting.editing === h.id
    const chosen = editing || (commenting.editing === null && commenting.replying === h.id)
    const sent = commenting.sent
    const justSent =
        !!sent && h.mine && h.replyTo === sent.thread && (sent.after === null || h.id > sent.after)
    const files = detail?.attachments ?? []
    const comment = h.field === "comment"
    const line = (
        <li
            id={comment ? "comment-" + h.id : undefined}
            className={
                "group/entry mb-3 scroll-mb-24 [--face:--spacing(5.5)] " +
                farLook +
                (unread ? " relative rounded-lg" : "")
            }
        >
            {unread && <Shimmer />}
            <article
                className={cn(
                    postLook,
                    chosen && "border-primary ring-2 ring-primary-soft",
                    justSent && sentLook,
                )}
            >
                <div className={postHead}>
                    <Faces people={[{ id: h.actorId, name: h.name }]} />
                    <span className="min-w-0 flex-1">
                        <Byline entry={h} />
                        {editing && (
                            <span className="text-xs text-primary-text"> · editing below</span>
                        )}
                    </span>
                    <span className="flex flex-none items-center opacity-60 group-focus-within/entry:opacity-100 group-hover/entry:opacity-100 pointer-coarse:opacity-100">
                        <CommentActions entry={h} />
                    </span>
                </div>
                <div className={postBody}>
                    {h.replyTo && <Answers one={h} all={history.comments} />}
                    <div className={cn(editing && "text-ink-faint [&_.kam-prose]:text-ink-faint!")}>
                        {mergedBody(h, history.mergeRefs) ?? (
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
                        )}
                    </div>
                    {comment && (
                        <CommentFiles
                            files={files.filter((f) => f.commentId === h.id)}
                            base={url + "/attachments/"}
                        />
                    )}
                    {comment && <Reactions entry={h} />}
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
