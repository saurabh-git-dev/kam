import { useEffect, useRef, type RefObject } from "react"
import type { Editor } from "@tiptap/react"
import { uploading } from "../../files/TextFiles"

/** The form around the editor: resetting it restores the text, and it is not sent while the text is not ready. */
export function useTextEditorForm(
    root: RefObject<HTMLDivElement | null>,
    editor: Editor | null,
    {
        value,
        required,
        limit,
        reset,
        report,
    }: {
        value: string
        required: boolean
        limit: number
        reset: () => void
        report: (notice: string) => void
    },
) {
    // The form keeps its listeners while the text changes. They read what is current when they run.
    const now = useRef({ value, required, limit, reset, report })
    useEffect(() => {
        now.current = { value, required, limit, reset, report }
    })
    useEffect(() => {
        const form = root.current?.closest("form")
        if (!form || !editor) return
        const restore = () => now.current.reset()
        function validate(event: Event) {
            const { value: text, required: needed, limit: most, report: say } = now.current
            if (editor && uploading(editor)) {
                event.preventDefault()
                event.stopImmediatePropagation()
                say("Wait until the file is uploaded.")
            } else if ((needed && !text.trim()) || text.length > most) {
                event.preventDefault()
                event.stopImmediatePropagation()
                say(
                    text.length > most
                        ? "Shorten the text to " + most.toLocaleString() + " characters."
                        : "Write a comment before posting.",
                )
            }
        }
        form.addEventListener("reset", restore)
        form.addEventListener("submit", validate, true)
        return () => {
            form.removeEventListener("reset", restore)
            form.removeEventListener("submit", validate, true)
        }
    }, [root, editor])
}
