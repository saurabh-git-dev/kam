import type { JSONContent } from "@tiptap/core"
import { markdown } from "./editorMarkdown"
import { parseMarkdown } from "./reading"

const signs =
    /(^|\n)(#{1,6} |[-*+] |\d+\. |>|~~~|\x60{3}|\|?[ :]*-{3,}[ :]*\|)|\*\*[^*\n]+\*\*|\[[^\]\n]+\]\((https?:|mailto:)/
export const looksLikeMarkdown = (text: string) => signs.test(text)

// Signs that pasted text was written as Markdown: blocks, bold, links, and the links kam saves for mentions,
// work item references and files.
const pastedSigns =
    /(^|\n)(#{1,6} |[-*+] |\d+\. |>>>?|~~~|\x60{3}|\|.+\||\$\$|<details)|\*\*[^*]+\*\*|!?\[[^\]\n]+\]\((https?:|mailto:|person:|item:|file:)/

/**
 * What pasted text becomes in the editor: its Markdown, parsed the way stored text is loaded, so that a copied comment
 * comes back with its mentions, references, files and formatting. Nothing when the text has no Markdown in it and
 * should be pasted line for line. `fromMarkdown` says the clipboard called it Markdown itself.
 */
export function pastedMarkdown(text: string, fromMarkdown = false): JSONContent[] | undefined {
    if (!fromMarkdown && !pastedSigns.test(text)) return undefined
    return parseMarkdown(text.replace(/\r\n?/g, "\n")).content ?? []
}

/** What someone typed, letter for letter. Marks, mentions and references become the Markdown they stand for. */
function typed(node: JSONContent): string {
    return (node.content ?? [])
        .map((part) => {
            if (part.type === "hardBreak") return "\n"
            if (part.type === "text" && !part.marks?.length) return part.text ?? ""
            return markdown
                .serialize({ type: "doc", content: [{ type: "paragraph", content: [part] }] })
                .trim()
        })
        .join("")
}

/** The same text with its typed Markdown turned into formatting, or nothing when there is none. */
export function formatted(doc: JSONContent): JSONContent | undefined {
    const content: JSONContent[] = []
    let run: JSONContent[] = []
    let found = false
    const close = () => {
        // Rows of a table belong together. Other lines that were typed apart stay apart.
        const text = run.map(typed).reduce((all, line) => {
            const row = /^\|.*\|\s*$/
            return all + (row.test(line) && row.test(all.split("\n").pop()!) ? "\n" : "\n\n") + line
        }, "")
        if (run.length && looksLikeMarkdown(text)) {
            found = true
            content.push(...(parseMarkdown(text.trim()).content ?? []))
        } else content.push(...run)
        run = []
    }
    for (const node of doc.content ?? []) {
        if (node.type === "paragraph") run.push(node)
        else {
            close()
            content.push(node)
        }
    }
    close()
    return found ? { ...doc, content } : undefined
}

const mark = "\uE000"
/** Markdown that shows the text exactly as it is in the editor, also where a line only looks like a heading or a list. */
export function exactly(doc: JSONContent): string {
    const guard = (text: string) =>
        text
            .replace(/^(\s*)(?=#{1,6}(\s|$)|[-+](\s|$)|[-=]{2,}\s*$|>|\||~~~)/, "$1" + mark)
            .replace(/^(\s*\d+)(?=[.)](\s|$))/, "$1" + mark)
    const walk = (node: JSONContent): JSONContent => {
        if (node.type === "codeBlock" || !node.content) return node
        const content = node.content.map((part, i, all) =>
            part.type === "text" &&
            node.type === "paragraph" &&
            (!i || all[i - 1].type === "hardBreak")
                ? { ...part, text: guard(part.text ?? "") }
                : walk(part),
        )
        return { ...node, content }
    }
    return markdown.serialize(walk(doc)).replaceAll(mark, "\\").trimEnd()
}
