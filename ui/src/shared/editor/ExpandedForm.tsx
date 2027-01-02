import {
    useEffect,
    useState,
    type CSSProperties,
    type KeyboardEvent,
    type ReactNode,
    type RefObject,
} from "react"
import type { Editor } from "@tiptap/react"
import {
    Button,
    Dialog,
    DialogBody,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    IconButton,
} from "@kam/ui"
import { X } from "@kam/ui/icons"
import { keysOf } from "../keyboard/keyMap"
import { chordOf, keysText } from "../keyboard/keys"

/** What a large comment box says at its top: what it writes, such as "Replying to Ada", and the words it is about. */
export type Expandable = { title: string; detail?: ReactNode }

/** Where the cursor stands in the editor of a form. Tiptap keeps the editor on its element. */
function caretIn(form: HTMLFormElement | null) {
    const text = form?.querySelector<HTMLElement & { editor?: Editor }>(".tiptap")
    return text?.editor?.isDestroyed ? undefined : text?.editor?.state.selection.from
}

/**
 * Whether a form's comment box is large. The form stays the same, with its text and files; its editor opens again in
 * the other place, with the cursor where it was. `reopen` starts that next turn of the editor. Esc makes a large box
 * small again, and does `escape` in a small one.
 */
export function useExpanded(
    form: RefObject<HTMLFormElement | null>,
    turn: number,
    reopen: () => void,
    expandable: boolean,
    escape?: () => void,
) {
    const [expanded, setExpanded] = useState(false)
    const [caret, setCaret] = useState<{ turn: number; at: number | true }>()
    function toggle() {
        setCaret({ turn: turn + 1, at: caretIn(form.current) ?? true })
        reopen()
        setExpanded(!expanded)
    }
    return {
        expanded,
        toggle,
        /** Where the cursor starts in the editor that opens now, when it came from the other place. */
        caret: caret?.turn === turn ? caret.at : undefined,
        onKeyDown(event: KeyboardEvent) {
            if (expandable && chordOf(event) === keysOf("editor-expand")) {
                event.preventDefault()
                toggle()
            }
            // The editor marks every Escape as its own; a menu it has open stops the key before it comes here.
            if (event.key !== "Escape" || !(escape || expanded)) return
            event.stopPropagation()
            if (expanded) toggle()
            else escape?.()
        },
    }
}

/** The part of a phone's screen the keyboard leaves, so the button that sends stays above it. */
function useSeenScreen() {
    const [seen, setSeen] = useState<CSSProperties>()
    useEffect(() => {
        const view = window.visualViewport
        if (!view) return
        const measure = () =>
            setSeen({
                "--seen-height": view.height + "px",
                "--seen-top": view.offsetTop + "px",
            } as CSSProperties)
        measure()
        view.addEventListener("resize", measure)
        view.addEventListener("scroll", measure)
        return () => {
            view.removeEventListener("resize", measure)
            view.removeEventListener("scroll", measure)
        }
    }, [])
    return seen
}

/** A comment box made large: a window 800px wide on a larger screen, the whole screen on a phone. */
export function ExpandedDialog({
    collapse,
    children,
}: {
    collapse: () => void
    children: ReactNode
}) {
    const seen = useSeenScreen()
    return (
        <Dialog open onOpenChange={(open) => !open && collapse()}>
            <DialogContent
                kind="editor"
                showCloseButton={false}
                // oxlint-disable-next-line better-tailwindcss/no-unknown-classes -- its height and the phone's whole screen are in comment-box.css
                className="comment-expanded z-55 gap-0 overflow-hidden"
                overlayClassName="z-52"
                style={seen}
            >
                {children}
            </DialogContent>
        </Dialog>
    )
}

export function ExpandedHeader({ title, detail }: Expandable) {
    return (
        <DialogHeader className="flex-row items-center gap-3 border-b border-line pb-3 max-md:py-1.5 max-md:pr-1.5">
            <div className="min-w-0 flex-1">
                <DialogTitle className="truncate pr-0 text-base">{title}</DialogTitle>
                {detail && <DialogDescription className="truncate">{detail}</DialogDescription>}
            </div>
            <DialogClose render={<IconButton label="Close" className="max-md:size-10" />}>
                <X />
            </DialogClose>
        </DialogHeader>
    )
}

/** The text, filling the window and scrolling inside it, with its tools always shown over it. */
export function ExpandedBody({ children }: { children: ReactNode }) {
    return <DialogBody className="flex flex-col py-3 max-md:px-3">{children}</DialogBody>
}

/** Under the text: its files, what is happening, the keys that send, and the buttons. */
export function ExpandedFooter({
    files,
    collapse,
    send,
}: {
    files: ReactNode
    collapse: () => void
    send: ReactNode
}) {
    return (
        <DialogFooter className="flex-row flex-wrap items-center gap-2 max-md:px-3 max-md:py-2">
            <div className="min-w-0 flex-1">{files}</div>
            <small className="text-ink-faint max-md:hidden">{keysText("mod+enter")}</small>
            <Button type="button" variant="secondary" onClick={collapse}>
                Collapse
            </Button>
            <span className="flex">{send}</span>
        </DialogFooter>
    )
}
