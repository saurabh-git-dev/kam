import type { Editor } from "@tiptap/react"
import {
    Bold,
    Code,
    Heading2,
    Image,
    Info,
    Italic,
    Lightbulb,
    List,
    ListCollapse,
    ListOrdered,
    Minus,
    Paperclip,
    PenTool,
    Quote,
    Sigma,
    Sparkles,
    SquareCheck,
    SquareCode,
    Strikethrough,
    Table,
    TriangleAlert,
    Workflow,
} from "@kam/ui/icons"
import { lineBefore } from "../lines"

export const marks = [
    ["Bold", Bold, "bold"],
    ["Italic", Italic, "italic"],
    ["Strike", Strikethrough, "strike"],
    ["Inline code", Code, "code"],
] as const
export const blocks = [
    ["Heading 1", Heading2, "heading", 1],
    ["Heading 2", Heading2, "heading", 2],
    ["Heading 3", Heading2, "heading", 3],
    ["Bullet list", List, "bulletList"],
    ["Numbered list", ListOrdered, "orderedList"],
    ["Checklist", SquareCheck, "taskList"],
    ["Quote", Quote, "blockquote"],
    ["Code block", SquareCode, "codeBlock"],
    ["Divider", Minus, "horizontalRule"],
    ["Table", Table, "table"],
    ["Note", Info, "callout", "note"],
    ["Tip", Lightbulb, "callout", "tip"],
    ["Warning", TriangleAlert, "callout", "warning"],
    ["Folding section", ListCollapse, "fold"],
    ["Formula", Sigma, "formula"],
    ["Diagram", Workflow, "diagram"],
    ["Drawing", PenTool, "drawing"],
    ["Image or file", Image, "upload"],
    ["File already here", Paperclip, "existing"],
    ["Ask Pilot", Sparkles, "pilot"],
] as const
export type Block = (typeof blocks)[number]

/** Other words people look for in the list of blocks. */
const alsoCalled: Partial<Record<Block[2], string>> = {
    callout: "highlight callout",
    fold: "details toggle collapse",
    formula: "math katex tex equation",
    diagram: "mermaid flowchart",
    drawing: "excalidraw sketch",
    pilot: "pilot ai claude write generate improve",
}

/** The blocks that match what follows the slash, and that this editor can make. Pilot comes first. It is not a kind of block. */
export function blockChoices(
    query: string | undefined,
    can: { upload: boolean; draw: boolean; files: boolean; pilot: boolean },
) {
    return [blocks[blocks.length - 1], ...blocks.slice(0, -1)].filter(
        ([title, , type]) =>
            (title + " " + (alsoCalled[type] ?? ""))
                .toLowerCase()
                .includes(query?.toLowerCase() ?? "") &&
            (type !== "upload" || can.upload) &&
            (type !== "drawing" || (can.upload && can.draw)) &&
            (type !== "existing" || can.files) &&
            (type !== "pilot" || can.pilot),
    )
}

/** The editor would change what only raw Markdown can hold: a page header, or a picture from another website. */
export const needsMarkdown = (text: string) => /^---\r?\n|!\[[^\]]*\]\((?!file:)/.test(text)

/** What is typed after a slash at the start of the line, while the blocks to insert are listed. */
export function slash(editor: Editor) {
    if (!editor.state.selection.empty) return
    return /^\/([a-z0-9 ]*)$/i.exec(lineBefore(editor.view) ?? "")?.[1]
}
