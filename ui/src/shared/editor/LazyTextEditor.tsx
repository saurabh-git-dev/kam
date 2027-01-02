import { lazy, Suspense, useEffect, useState, type ComponentProps, type CSSProperties } from "react"
import type { TextEditor as Loaded } from "./TextEditor"
import { cn } from "@kam/ui"
import { box, inlineBox, topBar } from "./TextEditor/chrome"
import { CommentBar, CommentText, commentBox } from "./TextEditor/CommentBox"

type Props = ComponentProps<typeof Loaded>

const load = () => import("./TextEditor")
const Editor = lazy(() => load().then((module) => ({ default: module.TextEditor })))

/**
 * The text editor, loaded once writing starts. An empty box waits, looking the same, until it is pointed at, touched or
 * focused, or until the page is idle; a box with text, or one that takes the focus, loads at once. Reading the item
 * never waits for the editor.
 */
export function TextEditor(props: Props) {
    const waits = !props.defaultValue && !props.autoFocus && !props.live && !props.at
    const [started, setStarted] = useState(!waits)
    const [focus, setFocus] = useState(false)
    useEffect(() => {
        if (started) return
        let on = true
        const begin = () => void load().then(() => on && setStarted(true))
        const idle = window.requestIdleCallback?.(begin, { timeout: 3000 })
        const later = idle === undefined ? window.setTimeout(begin, 1500) : undefined
        return () => {
            on = false
            if (idle !== undefined) window.cancelIdleCallback(idle)
            window.clearTimeout(later)
        }
    }, [started])
    const waiting = <Waiting {...props} start={() => (setFocus(true), setStarted(true))} />
    if (!started) return waiting
    return (
        <Suspense fallback={waiting}>
            <Editor {...props} autoFocus={props.autoFocus || focus} />
        </Suspense>
    )
}

function Waiting({
    label,
    name,
    defaultValue = "",
    rows = 6,
    inline = false,
    toolbar = true,
    markdown = false,
    people,
    corner,
    top,
    start,
}: Props & { start: () => void }) {
    const boxed = corner !== undefined
    const text = (
        <div
            // oxlint-disable-next-line better-tailwindcss/no-unknown-classes -- the editor's own class gives the box its height and placeholder
            className="tiptap kam-prose"
            role="textbox"
            tabIndex={0}
            aria-label={label}
            aria-multiline="true"
            data-placeholder={
                people
                    ? "Type @ to mention someone, # for a work item, / for blocks…"
                    : "Type # for a work item, / for blocks…"
            }
            // After the tap's click: a panel that closes on a touch outside it takes a box swapped before it as outside.
            onFocus={() => setTimeout(start)}
            onPointerDown={() => void load()}
        />
    )
    return (
        <div
            className={inline ? inlineBox : cn(box, boxed && commentBox)}
            data-top={(boxed && !!top) || undefined}
            style={{ "--editor-height": rows * 1.65 + "em" } as CSSProperties}
            onPointerEnter={() => void load()}
        >
            <input type="hidden" name={name} value={defaultValue} />
            {!inline && !boxed && toolbar && !markdown && (
                <div className={topBar} aria-hidden>
                    <span className="h-7" />
                </div>
            )}
            {boxed && (
                <CommentBar boxed open={false} top={top}>
                    {null}
                </CommentBar>
            )}
            {boxed ? <CommentText corner={corner}>{text}</CommentText> : text}
        </div>
    )
}
