import { useEffect, useRef, useState } from "react"
import { readDraft, saveDraft } from "../lib/drafts"

const draftMinutes = 5

/** The text of a form, with the copy of what was not sent that this browser keeps under `draft` for a few minutes. */
export function useFormText(draft: string | undefined, defaultValue: string | undefined) {
    const [back] = useState(() => (draft && readDraft<{ text: string }>(draft)?.text) || undefined)
    const [text, setText] = useState(back ?? defaultValue ?? "")
    // What the editor opens with. A new turn opens it again.
    const [opened, setOpened] = useState({ text: back ?? defaultValue, turn: 0 })
    // What is in the editor and not sent yet. The time starts again when the person leaves.
    const unsent = useRef(back)
    const keep = (written?: string) => {
        unsent.current = written
        if (draft) saveDraft(draft, written ? { text: written } : undefined, draftMinutes)
    }
    useEffect(() => {
        if (!draft) return
        const leave = () =>
            unsent.current && saveDraft(draft, { text: unsent.current }, draftMinutes)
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
    return { text, setText, opened, restored: !!back, keep, append }
}
