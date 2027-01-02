import { useEffect, useRef, useState } from "react"
import { readDraft, saveDraft } from "../lib/drafts"
import type { AttachedFile } from "../lib/outbox"

const draftMinutes = 5

type Kept = { text: string; files?: AttachedFile[] }

/**
 * The text of a form, with the copy of what was not sent that this browser keeps under `draft` for a few minutes. The
 * copy names the attached files that reached kam already, by their ids, as the text names its pasted images. `fields`
 * are kept with it; a change to them keeps the copy again.
 */
export function useFormText(
    draft: string | undefined,
    defaultValue: string | undefined,
    fields?: Record<string, unknown>,
) {
    const [back] = useState(() => (draft ? readDraft<Kept>(draft) : null) ?? undefined)
    const backText = back?.text || undefined
    const [text, setText] = useState(backText ?? defaultValue ?? "")
    // What the editor opens with. A new turn opens it again.
    const [opened, setOpened] = useState({ text: backText ?? defaultValue, turn: 0 })
    // What is in the form and not sent yet. The time starts again when the person leaves.
    const unsent = useRef<Kept>({ text: backText ?? "", files: back?.files })
    const also = useRef(fields)
    const save = () => {
        const { files = [] } = unsent.current
        const value = unsent.current.text || files.length ? unsent.current : undefined
        if (draft) saveDraft(draft, value && { ...also.current, ...value }, draftMinutes)
    }
    const fieldsText = JSON.stringify(fields ?? {})
    useEffect(() => {
        also.current = JSON.parse(fieldsText)
        save()
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [draft, fieldsText])
    useEffect(() => {
        if (!draft) return
        window.addEventListener("pagehide", save)
        return () => {
            window.removeEventListener("pagehide", save)
            save()
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [draft])
    /** Opens the editor again with more text below what is there. */
    const append = (more: string) => {
        const all = [text, more].filter((one) => one.trim()).join("\n\n")
        setText(all)
        setOpened({ text: all, turn: opened.turn + 1 })
    }
    return {
        text,
        setText,
        opened,
        append,
        /** Opens the editor again with what it holds, such as in another place. */
        reopen: () => setOpened({ text, turn: opened.turn + 1 }),
        restored: !!backText || !!back?.files?.length,
        /** The attached files the copy came back with. Only those that reached kam are kept. */
        restoredFiles: back?.files ?? [],
        /** Keeps the text, or none. */
        keep: (written?: string) => {
            unsent.current = { ...unsent.current, text: written ?? "" }
            save()
        },
        keepFiles: (files: AttachedFile[]) => {
            const uploaded = files.flatMap(({ name, id }) => (id ? [{ name, id }] : []))
            unsent.current = { ...unsent.current, files: uploaded }
            save()
        },
        /** Drops the copy, text and files, as the form is sent or closed. */
        forget: () => {
            unsent.current = { text: "" }
            save()
        },
    }
}
