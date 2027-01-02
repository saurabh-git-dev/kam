import { Kbd, cn } from "@kam/ui"
import { useEffect, useRef, useState, type KeyboardEvent } from "react"

export const headingLook =
    "min-w-0 flex-1 font-heading text-xl leading-snug font-extrabold wrap-anywhere text-ink"

const blankTitle = "A work item needs a title. Esc puts the old one back."

/** The title as a field in the same place and type as the heading: Enter saves it, Escape or an unchanged title leaves it. */
export function TitleEditor({
    title,
    draft = title,
    failure,
    save,
    leave,
}: {
    title: string
    /** The text to start from, when a save of it failed. */
    draft?: string
    failure?: Error | null
    save: (next: string) => void
    leave: () => void
}) {
    const [text, setText] = useState(draft)
    const [blank, setBlank] = useState(false)
    const box = useRef<HTMLTextAreaElement>(null)
    // Set once the field is left, so the blur of its removal saves nothing.
    const left = useRef(false)
    useEffect(() => {
        const field = box.current
        field?.focus()
        field?.setSelectionRange(field.value.length, field.value.length)
    }, [])
    const finish = () => {
        if (left.current) return
        const next = text.trim()
        if (!next) return setBlank(true)
        left.current = true
        if (next === title) return leave()
        save(next)
    }
    const keys = (event: KeyboardEvent<HTMLTextAreaElement>) => {
        if (event.key === "Enter") {
            // A title is one line, so Shift+Enter adds none either.
            event.preventDefault()
            if (!event.shiftKey) finish()
        } else if (event.key === "Escape") {
            // The panel would close on the same key.
            event.preventDefault()
            event.stopPropagation()
            left.current = true
            leave()
        }
    }
    const error = blank ? blankTitle : failure?.message
    return (
        <div className="min-w-0 flex-1">
            <div
                className={cn(
                    "relative flex after:absolute after:inset-x-0 after:-bottom-0.5 after:h-0.5",
                    error ? "after:bg-bad" : "after:bg-primary",
                )}
            >
                <textarea
                    aria-label="Title"
                    aria-invalid={!!error}
                    aria-describedby="item-title-hint"
                    rows={1}
                    maxLength={250}
                    value={text}
                    ref={box}
                    onChange={(e) => {
                        setText(e.target.value.replace(/\r?\n/g, " "))
                        setBlank(false)
                    }}
                    onKeyDown={keys}
                    onBlur={finish}
                    className={cn(
                        headingLook,
                        "mt-0 field-sizing-content w-full resize-none overflow-hidden rounded-none border-0 bg-transparent p-0 outline-none focus-visible:shadow-none",
                    )}
                />
            </div>
            <p id="item-title-hint" className="mt-1.5 text-xs text-ink-faint">
                <Kbd>Enter</Kbd> save · <Kbd>Esc</Kbd> cancel
            </p>
            {error && (
                <p role="alert" className="mt-1 p-0 text-sm text-bad">
                    {error}
                </p>
            )}
        </div>
    )
}
