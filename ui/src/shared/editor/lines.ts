import type { EditorView } from "@tiptap/pm/view"

/** The line around the selection. Shift+Enter puts several lines in one paragraph. */
function line(view: EditorView) {
    const { $from, $to } = view.state.selection
    if ($from.parent.type.name !== "paragraph" || !$from.sameParent($to)) return
    let start = 0
    let end = $from.parent.content.size
    $from.parent.forEach((node, offset) => {
        if (node.type.name !== "hardBreak") return
        if (offset < $from.parentOffset) start = offset + 1
        else if (offset >= $to.parentOffset) end = Math.min(end, offset)
    })
    return { $from, $to, start, end, size: $from.parent.content.size }
}

/** The text from the start of the line to the cursor. */
export function lineBefore(view: EditorView) {
    const at = line(view)
    return at?.$from.parent.textBetween(at.start, at.$from.parentOffset, undefined, "\uFFFC")
}

/** Gives the line its own paragraph, so a list, heading or block changes only that line. */
export function ownParagraph(view: EditorView) {
    const at = line(view)
    if (!at || (!at.start && at.end === at.size)) return false
    const base = at.$from.start()
    const { tr } = view.state
    if (at.end < at.size) tr.delete(base + at.end, base + at.end + 1).split(base + at.end)
    if (at.start) tr.delete(base + at.start - 1, base + at.start).split(base + at.start - 1)
    view.dispatch(tr)
    return true
}

/** "- ", "1. ", "# " and the like also work on a line that Shift+Enter started. */
export function signOnLine(view: EditorView, text: string) {
    if (text !== " " || !view.state.selection.empty) return false
    if (!/^(#{1,6}|[-*+]|\d+\.|>|\[[ x]?\])$/.test(lineBefore(view) ?? "") || !ownParagraph(view))
        return false
    const { from, to } = view.state.selection
    const insert = () => view.state.tr.insertText(text, from, to)
    if (!view.someProp("handleTextInput", (handle) => handle(view, from, to, text, insert)))
        view.dispatch(insert())
    return true
}

/** Enter on an empty line starts a new block instead of leaving a gap in the paragraph. */
export function enterOnEmptyLine(view: EditorView, event: KeyboardEvent) {
    if (event.key !== "Enter" || event.ctrlKey || event.metaKey || event.isComposing) return false
    const at = line(view)
    return !!at && at.start > 0 && at.start === at.end && ownParagraph(view)
}
