import { Pencil, Reply, X } from "@kam/ui/icons"
import type { ReactNode } from "react"
import { withoutFilesText } from "../../../../shared/editor/filesText"
import { plainText } from "../../../../shared/lib/plainText"
import type { CommentState } from "../../hooks/useItemPanelComments"
import type { Entry } from "./context"

/** A reply that was just sent glows green for a moment where it landed, as comment-box.css draws it. */
export const sentLook = "comment-sent"

/** The first words of a comment, for a line that names it. */
export const firstWords = (entry: Entry) => plainText(withoutFilesText(entry.newValue)).slice(0, 80)

/** The comment box at the bottom of the panel, where every comment, reply and edit is written. */
const shownBox = "form.composer:not([hidden])"

/** Moves the focus to the end of the comment box at the bottom, which opens the keyboard on a phone. */
export function focusComposer() {
    const text = document.querySelector<HTMLElement>(shownBox + " [role=textbox]")
    if (!text) return
    text.scrollIntoView({ block: "nearest" })
    text.focus({ preventScroll: true })
    const end = document.createRange()
    end.selectNodeContents(text)
    end.collapse(false)
    getSelection()?.removeAllRanges()
    getSelection()?.addRange(end)
}

/** Keeps the comment the box answers or changes in view, clear of the strip and tools over the box's top. */
const keepClear = (id: number) =>
    requestAnimationFrame(() =>
        document.getElementById("comment-" + id)?.scrollIntoView({ block: "nearest" }),
    )

/** Reply turns the box at the bottom to answer the comment, keeping its text. An edit under way ends first. */
export function startReply(commenting: CommentState, id: number) {
    const editing = commenting.editing !== null
    commenting.setEditing(null)
    commenting.setReplying(id)
    // The focus moves within the tap, so a phone opens its keyboard; after an edit the box shows only once drawn.
    if (editing) requestAnimationFrame(focusComposer)
    else focusComposer()
    keepClear(id)
}

/** Edit turns the box at the bottom to change the comment. What it held waits until the edit ends. */
export function startEdit(commenting: CommentState, id: number) {
    commenting.setEditing(id)
    keepClear(id)
}

/** Shows the comment the box answers or changes. */
export function showComment(id: number) {
    document
        .getElementById("comment-" + id)
        ?.scrollIntoView({ block: "center", behavior: "smooth" })
}

/** The strip across the top of the box that says what it writes: a light wash of the accent, with ✕ at its end. */
function ModeStrip({
    icon,
    children,
    show,
    stop,
    stopLabel,
}: {
    icon: ReactNode
    children: ReactNode
    show: () => void
    stop: () => void
    stopLabel: string
}) {
    return (
        <div className="flex h-7 items-center gap-1 rounded-t-lg bg-primary-soft pr-0.5 pl-2.5 text-xs text-ink-soft">
            <button
                type="button"
                className="flex h-full min-w-0 flex-1 items-center gap-1.5 text-left focus-ring [&_svg]:flex-none [&_svg]:text-primary-text"
                onClick={show}
            >
                {icon}
                <span className="truncate">{children}</span>
            </button>
            <button
                type="button"
                className="grid size-6 flex-none place-items-center rounded-md text-ink-faint focus-ring hover:bg-hover hover:text-ink pointer-coarse:size-7"
                aria-label={stopLabel}
                onClick={stop}
            >
                <X size={13} />
            </button>
        </div>
    )
}

/** "Replying to Name: first words", across the top of the box. A click shows that comment; ✕ keeps the text as a comment. */
export function ReplyStrip({ id, to, stop }: { id: number; to?: Entry; stop: () => void }) {
    return (
        <ModeStrip
            icon={<Reply size={12} aria-hidden />}
            show={() => showComment(id)}
            stop={stop}
            stopLabel="Stop replying"
        >
            <span className="max-md:hidden">Replying to </span>
            <b className="font-semibold text-ink">{to?.name ?? "an earlier comment"}</b>
            {to && ": " + firstWords(to)}
        </ModeStrip>
    )
}

/** "Editing: first words", across the top of the box while it changes a comment. ✕ leaves the comment as it was. */
export function EditStrip({ entry, stop }: { entry: Entry; stop: () => void }) {
    return (
        <ModeStrip
            icon={<Pencil size={12} aria-hidden />}
            show={() => showComment(entry.id)}
            stop={stop}
            stopLabel="Stop editing"
        >
            Editing: {firstWords(entry)}
        </ModeStrip>
    )
}
