import type { ReactNode } from "react"
import { Button, Dialog, DialogContent, DialogTitle } from "@kam/ui"
import { ChevronLeft, ChevronRight } from "@kam/ui/icons"
import { CommentFiles, type Attachment } from "../../shared/files/Attachments"
import { Faces } from "../../shared/components/People"
import { Markdown } from "../../shared/editor/Markdown"

type Comment = { id: number; actorId: string; name: string; newValue: string }

/** One comment with much more room, and the ones before and after it. Fills the screen of a phone. */
export function CommentDialog<T extends Comment>({
    comments,
    open,
    show,
    about,
    files,
    base,
    pilot,
    body,
}: {
    /** In the order they are read. */
    comments: T[]
    /** The comment to show. Nothing opens for one that is gone. */
    open: number | null
    show: (id: number | null) => void
    about: (one: T) => ReactNode
    files: Attachment[]
    base: string
    pilot: (id: number) => boolean
    /** Words shown in place of the comment's own, such as the bot's merge comment with its pull request. */
    body?: (one: T) => ReactNode
}) {
    const at = comments.findIndex((one) => one.id === open)
    const one = comments[at]
    if (!one) return null
    return (
        <Dialog open onOpenChange={(next) => !next && show(null)}>
            {/* Its top stays in place, so the arrows do not move away under the mouse. */}
            <DialogContent
                className="z-55 flex h-dvh max-w-none flex-col gap-0 rounded-none p-0 sm:top-[6dvh] sm:h-auto sm:max-h-[88dvh] sm:max-w-4xl sm:translate-y-0 sm:rounded-xl"
                overlayClassName="z-52"
            >
                <header className="flex items-center gap-3 border-b border-line py-3 pr-12 pl-4 sm:pl-6">
                    <Faces people={[{ id: one.actorId, name: one.name }]} />
                    <DialogTitle className="sr-only">Comment by {one.name}</DialogTitle>
                    <div className="min-w-0 flex-1 leading-snug">{about(one)}</div>
                    {comments.length > 1 && (
                        <div className="flex flex-none items-center gap-1 text-xs text-muted">
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                aria-label="Previous comment"
                                title="Previous comment"
                                disabled={at === 0}
                                onClick={() => show(comments[at - 1].id)}
                            >
                                <ChevronLeft />
                            </Button>
                            <span aria-live="polite" className="whitespace-nowrap tabular-nums">
                                {at + 1} of {comments.length}
                            </span>
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                aria-label="Next comment"
                                title="Next comment"
                                disabled={at === comments.length - 1}
                                onClick={() => show(comments[at + 1].id)}
                            >
                                <ChevronRight />
                            </Button>
                        </div>
                    )}
                </header>
                {/* A new one starts at its top. A link inside kam leads away from here, so it also closes this. */}
                {/* oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions -- a link followed inside closes the dialog; Enter on a link clicks it too */}
                <div
                    key={one.id}
                    role="region"
                    aria-label="Comment"
                    tabIndex={0}
                    className="min-h-0 flex-1 overflow-y-auto p-4 outline-none sm:px-6 sm:py-5"
                    onClick={(e) => {
                        const link = (e.target as Element).closest("a")
                        if (
                            link &&
                            link.target !== "_blank" &&
                            !e.ctrlKey &&
                            !e.metaKey &&
                            !e.shiftKey
                        )
                            show(null)
                    }}
                >
                    {body?.(one) ?? <Markdown text={one.newValue} pilot={pilot(one.id)} />}
                    <CommentFiles
                        files={files.filter((file) => file.commentId === one.id)}
                        base={base}
                    />
                </div>
            </DialogContent>
        </Dialog>
    )
}
