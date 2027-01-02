import { type JSONContent } from "@tiptap/core"
import { StarterKit } from "@tiptap/starter-kit"
import { TaskList, TaskItem } from "@tiptap/extension-list"
import { TableKit } from "@tiptap/extension-table"
import { MarkdownManager } from "@tiptap/markdown"
import { marked } from "marked"

import { ItemMention } from "./ItemMention"
import { safeLink } from "../lib/safeLink"
import { Mention } from "./Mentions"
import { Callout } from "./blocks/Callout"
import { CodeOrDiagram } from "./blocks/Diagram"
import { FileOrDrawing } from "./blocks/Drawing"
import { Fold, FoldTitle } from "./blocks/Fold"
import { BlockFormula, InlineFormula } from "./blocks/Formula"
import { looksLikeFormula, needsTicks } from "./syntax/inline"

// The editor's schema and its Markdown. Showing a text needs neither: see reading.

export const extensions = [
    StarterKit.configure({
        underline: false,
        codeBlock: false,
        link: { openOnClick: false, defaultProtocol: "https", isAllowedUri: safeLink },
    }),
    TaskList,
    TaskItem.configure({ nested: true }),
    TableKit,
    Mention,
    ItemMention,
    FileOrDrawing,
    CodeOrDiagram,
    InlineFormula,
    BlockFormula,
    Callout,
    Fold,
    FoldTitle,
]
// Keep authored HTML literal. Only render nodes and attributes from our schema.
marked.use({ tokenizer: { html: () => undefined, tag: () => undefined } })
export const markdown = new MarkdownManager({
    extensions,
    marked,
    markedOptions: { gfm: true, breaks: true },
})
const guard = "\uE001"
const isCode = (node?: JSONContent) => !!node?.marks?.some((mark) => mark.type === "code")
const partText = (part?: JSONContent) =>
    part?.type === "text" ? (part.text ?? "") : part?.type === "hardBreak" ? "\n" : ""
const beside = (part?: JSONContent) => (part?.type === "formula" ? "$" : partText(part))
/** Marks what only looks like a formula, and the formulas that need the longer form. */
function careful(node: JSONContent): JSONContent {
    const parts = node.content
    if (!parts || node.type === "codeBlock" || node.type === "foldTitle") return node
    const literal =
        parts.some((part) => part.text?.includes("$")) &&
        looksLikeFormula(parts.map((part) => (isCode(part) ? "" : partText(part))).join(""))
    return {
        ...node,
        content: parts.map((part, i) => {
            if (part.type === "formula") {
                const tex = (part.attrs?.tex ?? "").trim()
                const ticks = needsTicks(tex, beside(parts[i - 1]), beside(parts[i + 1]))
                return { ...part, attrs: { tex, ticks } }
            }
            if (part.type === "text" && literal && !isCode(part))
                return { ...part, text: part.text?.replaceAll("$", guard + "$") }
            return careful(part)
        }),
    }
}
const serialize = markdown.serialize.bind(markdown)
markdown.serialize = (doc) => serialize(careful(doc)).replaceAll(guard, "\\")
