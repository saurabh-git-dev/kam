import type { Editor } from "@tiptap/react"
import {
    AtSign,
    Bold,
    Code,
    Hash,
    Heading2,
    Image,
    Info,
    Italic,
    Lightbulb,
    Link2,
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
    ["Strikethrough", Strikethrough, "strike"],
    ["Inline code", Code, "code"],
] as const
export type MarkType = (typeof marks)[number][2]

// In the order the / menu lists them: blocks first, then lists, what can be put in, Pilot and the marks of text.
export const blocks = [
    ["Heading 1", Heading2, "heading", 1],
    ["Heading 2", Heading2, "heading", 2],
    ["Heading 3", Heading2, "heading", 3],
    ["Quote", Quote, "blockquote"],
    ["Code block", SquareCode, "codeBlock"],
    ["Divider", Minus, "horizontalRule"],
    ["Note", Info, "callout", "note"],
    ["Tip", Lightbulb, "callout", "tip"],
    ["Warning", TriangleAlert, "callout", "warning"],
    ["Folding section", ListCollapse, "fold"],
    ["Formula", Sigma, "formula"],
    ["Diagram", Workflow, "diagram"],
    ["Bullet list", List, "bulletList"],
    ["Numbered list", ListOrdered, "orderedList"],
    ["Checklist", SquareCheck, "taskList"],
    ["Table", Table, "table"],
    ["Link", Link2, "link"],
    ["Mention someone", AtSign, "mention"],
    ["Refer to a work item", Hash, "reference"],
    ["Drawing", PenTool, "drawing"],
    ["Image or file", Image, "upload"],
    ["File already here", Paperclip, "existing"],
    ["Ask Pilot", Sparkles, "pilot"],
    ...marks,
] as const
export type Block = (typeof blocks)[number]
export type BlockType = Block[2]

const groups: Partial<Record<BlockType, string>> = {
    bulletList: "Lists",
    orderedList: "Lists",
    taskList: "Lists",
    table: "Insert",
    link: "Insert",
    mention: "Insert",
    reference: "Insert",
    drawing: "Insert",
    upload: "Insert",
    existing: "Insert",
    pilot: "Pilot",
    bold: "Text",
    italic: "Text",
    strike: "Text",
    code: "Text",
}
/** Blocks, Lists, Insert, Pilot or Text: the heading a block is listed under. */
export const groupOf = (block: Block) => groups[block[2]] ?? "Blocks"

export const blockByType = (type: BlockType) => blocks.find((block) => block[2] === type)!

const alsoCalled: Partial<Record<BlockType, string>> = {
    callout: "highlight callout",
    fold: "details toggle collapse",
    formula: "math katex tex equation",
    diagram: "mermaid flowchart",
    drawing: "excalidraw sketch",
    pilot: "pilot ai claude write generate improve",
    reference: "item issue",
    mention: "person people",
    code: "monospace",
}

/** The blocks that match what follows the slash, and that this editor can make. */
export function blockChoices(
    query: string | undefined,
    can: { upload: boolean; draw: boolean; files: boolean; pilot: boolean; mentions: boolean },
) {
    return blocks.filter(
        ([title, , type]) =>
            (title + " " + (alsoCalled[type] ?? ""))
                .toLowerCase()
                .includes(query?.toLowerCase() ?? "") &&
            (type !== "upload" || can.upload) &&
            (type !== "drawing" || (can.upload && can.draw)) &&
            (type !== "existing" || can.files) &&
            (type !== "pilot" || can.pilot) &&
            (type !== "mention" || can.mentions),
    )
}

/** The editor would change what only raw Markdown can hold: a page header, or a picture from another website. */
export const needsMarkdown = (text: string) => /^---\r?\n|!\[[^\]]*\]\((?!file:)/.test(text)

/** What is typed after a slash at the start of the line, while the blocks to insert are listed. */
export function slash(editor: Editor) {
    if (!editor.state.selection.empty) return
    return /^\/([a-z0-9 ]*)$/i.exec(lineBefore(editor.view) ?? "")?.[1]
}
