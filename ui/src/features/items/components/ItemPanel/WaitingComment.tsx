import { Button, cn, Spinner } from "@kam/ui"
import { Pencil, RotateCcw, Trash2, TriangleAlert } from "@kam/ui/icons"
import { Faces, Name } from "../../../../shared/components/People"
import { Markdown } from "../../../../shared/editor/Markdown"
import { PickedFile, PickedFiles } from "../../../../shared/editor/PickedFile"
import type { OutboxRecord } from "../../../../shared/lib/outbox"
import { sentLook } from "./ComposerModes"
import { usePanel } from "./context"
import { entryLook } from "./styles"
import { useSadCue } from "../../../../shared/lively/SaveError"
import { SwapMark } from "../../../../shared/lively/SwapMark"

// One error for every comment that was not sent: the sad mark shows when a comment turns to not sent.
const notSent = new Error("Not sent")

export const waitingLine = (localId: string) => "waiting-" + localId

/** A comment of the person that kam does not have yet: on its way, or not sent. */
export function WaitingComment({ comment: one }: { comment: OutboxRecord }) {
    const { outbox, commenting } = usePanel()
    const { me } = outbox
    const failed = one.state === "failed"
    const sad = useSadCue(failed ? notSent : null)
    return (
        <li
            id={waitingLine(one.localId)}
            className={cn(entryLook, commenting.sent?.localId === one.localId && sentLook)}
        >
            <Faces people={[{ id: one.author, name: me?.name ?? "" }]} />
            <div className="min-w-0 flex-1">
                <strong>
                    <Name badge id={one.author} name={me?.name ?? ""} />
                </strong>{" "}
                ·{" "}
                {failed ? (
                    <span className="inline-flex items-center gap-1 text-xs text-bad">
                        <SwapMark size={18} float cue={sad}>
                            <TriangleAlert size={12} aria-hidden />
                        </SwapMark>
                        Not sent
                    </span>
                ) : (
                    <span className="inline-flex items-center gap-1 text-xs text-ink-faint">
                        <Spinner className="size-3" />
                        Sending…
                    </span>
                )}
                <div className={failed ? "" : "opacity-60"}>
                    {one.body.trim() && <Markdown text={one.body} />}
                    {one.attachments.length > 0 && (
                        <PickedFiles>
                            {one.attachments.map(({ file, name }, index) => (
                                // Comments written before files had names carry only the file.
                                <PickedFile key={index} name={name ?? file!.name} file={file} />
                            ))}
                        </PickedFiles>
                    )}
                </div>
                {failed && <NotSent comment={one} />}
            </div>
        </li>
    )
}

function NotSent({ comment: one }: { comment: OutboxRecord }) {
    const { outbox, canComment, commenting } = usePanel()
    const edit = () => {
        outbox.edit(one)
        commenting.setEditing(null)
        commenting.setReplying(one.replyTo)
    }
    return (
        <>
            {one.problem && (
                <p role="alert" className="text-xs text-bad">
                    {one.problem}
                </p>
            )}
            <div className="mt-1.5 flex flex-wrap gap-1.5">
                <Button variant="outline" size="xs" onClick={() => outbox.retry(one.localId)}>
                    <RotateCcw />
                    Retry
                </Button>
                {canComment && (
                    <Button variant="outline" size="xs" onClick={edit}>
                        <Pencil />
                        Edit
                    </Button>
                )}
                <Button variant="outline" size="xs" onClick={() => outbox.remove(one.localId)}>
                    <Trash2 />
                    Delete
                </Button>
            </div>
        </>
    )
}
