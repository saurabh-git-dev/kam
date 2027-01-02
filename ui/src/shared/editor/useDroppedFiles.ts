import { useState } from "react"

const overText = (target: EventTarget) => target instanceof Element && !!target.closest(".tiptap")

/**
 * Files pasted or dropped anywhere on a form but its text, which puts them in the text itself. `accepts` says whether
 * the form takes them now.
 */
export function useDroppedFiles(
    accepts: (data: DataTransfer) => boolean,
    add: (files: Iterable<File>) => void,
) {
    const [dragging, setDragging] = useState(false)
    return {
        "data-dragging": dragging || undefined,
        onPasteCapture(event: React.ClipboardEvent) {
            // Spreadsheets and documents put a picture next to their text. Only a picture on its own is a file.
            if (
                overText(event.target) ||
                !accepts(event.clipboardData) ||
                event.clipboardData.types.includes("text/plain")
            )
                return
            event.preventDefault()
            event.stopPropagation()
            add(event.clipboardData.files)
        },
        onDragOver(event: React.DragEvent) {
            if (!accepts(event.dataTransfer)) return
            event.preventDefault()
            setDragging(true)
        },
        onDragLeave(event: React.DragEvent) {
            if (!event.currentTarget.contains(event.relatedTarget as Node | null))
                setDragging(false)
        },
        onDropCapture(event: React.DragEvent) {
            setDragging(false)
            if (overText(event.target) || !accepts(event.dataTransfer)) return
            event.preventDefault()
            event.stopPropagation()
            add(event.dataTransfer.files)
        },
    }
}
