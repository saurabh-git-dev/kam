import { useEffect, useRef, useState } from "react"
import { readDraft, saveDraft } from "../lib/drafts"

const draftMinutes = 5

/**
 * The text of a form, with the copy of what was not sent that this browser keeps under `draft` for a few minutes.
 * `fields` are kept with the text; a change to them keeps the copy again.
 */
export function useFormText(
    draft: string | undefined,
    defaultValue: string | undefined,
    fields?: Record<string, unknown>,
) {
    const [back] = useState(() => (draft && readDraft<{ text: string }>(draft)?.text) || undefined)
    const [text, setText] = useState(back ?? defaultValue ?? "")
    // What the editor opens with. A new turn opens it again.
    const [opened, setOpened] = useState({ text: back ?? defaultValue, turn: 0 })
    // What is in the editor and not sent yet. The time starts again when the person leaves.
    const unsent = useRef(back)
    const also = useRef(fields)
    const keep = (written?: string) => {
        unsent.current = written
        if (draft)
            saveDraft(draft, written ? { ...also.current, text: written } : undefined, draftMinutes)
    }
    const fieldsText = JSON.stringify(fields ?? {})
    useEffect(() => {
        also.current = JSON.parse(fieldsText)
        if (draft && unsent.current)
            saveDraft(draft, { ...also.current, text: unsent.current }, draftMinutes)
    }, [draft, fieldsText])
    useEffect(() => {
        if (!draft) return
        const leave = () =>
            unsent.current &&
            saveDraft(draft, { ...also.current, text: unsent.current }, draftMinutes)
        window.addEventListener("pagehide", leave)
        return () => {
            window.removeEventListener("pagehide", leave)
            leave()
        }
    }, [draft])
    /** Opens the editor again with more text below what is there. */
    const append = (more: string) => {
        const all = [text, more].filter((one) => one.trim()).join("\n\n")
        setText(all)
        setOpened({ text: all, turn: opened.turn + 1 })
    }
    /** Opens the editor again with what it holds, such as in another place. */
    const reopen = () => setOpened({ text, turn: opened.turn + 1 })
    return { text, setText, opened, restored: !!back, keep, append, reopen }
}
