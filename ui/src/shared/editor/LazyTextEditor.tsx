import { lazy, Suspense, useState, type ComponentProps, type CSSProperties } from "react"
import type { TextEditor as Loaded } from "./TextEditor"
import { box, inlineBox, topBar } from "./TextEditor/chrome"

type Props = ComponentProps<typeof Loaded>

const load = () => import("./TextEditor")
const Editor = lazy(() => load().then((module) => ({ default: module.TextEditor })))

/**
 * The text editor, loaded once writing starts. An empty box waits, looking the same, until it is pointed at, touched or
 * focused; a box with text, or one that takes the focus, loads at once.
 */
export function TextEditor(props: Props) {
    const waits = !props.defaultValue && !props.autoFocus && !props.live && !props.at
    const [started, setStarted] = useState(!waits)
    const [focus, setFocus] = useState(false)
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
    start,
}: Props & { start: () => void }) {
    return (
        <div
            className={inline ? inlineBox : box}
            style={{ "--editor-height": rows * 1.65 + "em" } as CSSProperties}
            onPointerEnter={() => void load()}
        >
            <input type="hidden" name={name} value={defaultValue} />
            {!inline && toolbar && !markdown && (
                <div className={topBar} aria-hidden>
                    <span className="h-7" />
                </div>
            )}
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
                onFocus={start}
                onPointerDown={start}
            />
        </div>
    )
}
