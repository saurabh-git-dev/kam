import type { EditorView } from "@tiptap/pm/view"
import type { Editor } from "@tiptap/react"
import { safeLink } from "../../lib/safeLink"
import { looksLikeMarkdown, pastedMarkdown } from "../looseMarkdown"

export type Pasting = {
    editor: Editor | null
    inline: boolean
    /** Stores pasted files in the text. Missing where text has no place to keep files. */
    place?: (files: Iterable<File>) => void
    /** Ctrl+Shift+V was pressed: the text is pasted as it is, without reading its Markdown. */
    plain: { current: boolean }
    /** The text is kept as typed: saving does not offer to format it. */
    kept: { current: boolean | undefined }
}

/** Reads what is pasted: files, a link over selected text, Markdown, or text that only looks like Markdown. */
export function paste(view: EditorView, event: ClipboardEvent, at: Pasting): boolean {
    const { editor, inline } = at
    const clip = event.clipboardData
    // Spreadsheets and documents put a picture next to their text. Only a picture on its own is a file.
    if (at.place && clip?.files.length && !clip.types.includes("text/plain")) {
        event.preventDefault()
        at.place(clip.files)
        return true
    }
    const raw = clip?.getData("text/plain")
    // Some programs on Windows end lines with \r\r\n, which would leave an empty line after each one.
    const plain = raw?.includes("\r\r\n") ? raw.replace(/\r\r\n/g, "\n") : raw
    if (plain && plain !== raw && view.state.selection.$from.parent.type.spec.code) {
        view.dispatch(view.state.tr.insertText(plain))
        return true
    }
    if (!plain || !editor || view.state.selection.$from.parent.type.spec.code) return false
    if (!view.state.selection.empty && safeLink(plain))
        return editor.chain().setLink({ href: plain }).run()
    if (at.plain.current) {
        at.plain.current = false
        // Kept as typed: saving does not offer to format it.
        if (!inline) at.kept.current = true
        return false
    }
    // Copied from another editor here: its own HTML holds everything exactly.
    if (clip?.getData("text/html").includes("data-pm-slice")) return false
    const fromMarkdown = !!clip?.getData("text/markdown")
    const md = clip?.getData("text/markdown") || plain
    const content = pastedMarkdown(md, fromMarkdown)
    if (!content) return false
    // From a web page or a document, text that only looks like Markdown is kept as it is, and saving offers to
    // format it. Plain text, such as a copied comment, is read as the Markdown it is.
    if (!inline && !fromMarkdown && clip?.types.includes("text/html") && looksLikeMarkdown(md)) {
        at.kept.current = false
        const lines = md.replace(/\r\n?/g, "\n").trimEnd().split("\n")
        const parts = lines.flatMap((line, i) => [
            ...(i ? [{ type: "hardBreak" }] : []),
            ...(line ? [{ type: "text", text: line }] : []),
        ])
        return editor.commands.insertContent({ type: "paragraph", content: parts })
    }
    return editor.commands.insertContent(content)
}
