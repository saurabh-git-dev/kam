import type { Editor, JSONContent } from "@tiptap/core"
import { Fragment, Slice } from "@tiptap/pm/model"
import { itemsWithKeys } from "../../../../shared/editor/ItemReferences"
import { markdown, parseMarkdown } from "../../../../shared/editor/Markdown"
import type { Piece } from "../../pilotAnswer"

// Ready-made wishes: for selected text, and for a place in the page.
export const forSelection = [
    ["Improve wording", "Improve the wording. Keep the meaning and about the same length."],
    ["Fix spelling", "Fix the spelling, grammar and punctuation. Change nothing else."],
    ["Make shorter", "Make it shorter. Keep every fact that matters."],
    ["Make longer", "Explain it in more detail, without adding facts that are not in the text."],
    ["Simplify", "Say it in simple words and short sentences, so that everyone understands it."],
    ["Turn into a list", "Turn it into a clear list."],
] as const
export const forPage = [
    ["Continue writing", "Continue the text. Write the next paragraph."],
    ["Summarize the text above", "Summarize the text above in a few sentences."],
    [
        "Suggest an outline",
        "Suggest an outline for this page: headings, with one line on what each part should say.",
    ],
] as const

export const longest = 12_000

type Place = { before: string; selected: string; after: string }

export const write = (editor: Editor, from: number, to: number) =>
    markdown.serialize(editor.state.doc.cut(from, to).toJSON()).trim()

export function placeIn(editor: Editor): Place {
    const { from, to } = editor.state.selection
    const end = editor.state.doc.content.size
    return {
        before: write(editor, Math.max(0, from - 8000), from).slice(-6000),
        selected: from === to ? "" : write(editor, from, to),
        after: write(editor, to, Math.min(end, to + 4000)).slice(0, 3000),
    }
}

// Links to pages and keys of work items are written the way the editor writes them.
export async function ready(text: string): Promise<JSONContent[]> {
    const doc = parseMarkdown(text)
    const keys = [...new Set(text.match(/\b[A-Z][A-Z0-9]*-\d+\b/g))].slice(0, 50)
    const items = keys.length ? await itemsWithKeys(keys).catch(() => []) : []
    const ids = new Map(items.map((item) => [item.projectKey + "-" + item.number, item.id]))
    const walk = (node: JSONContent): JSONContent[] => {
        if (node.type === "codeBlock") return [node]
        if (node.type !== "text") return [{ ...node, content: node.content?.flatMap(walk) }]
        const marks = node.marks?.map((mark) => {
            const page =
                mark.type === "link" && /^wiki:([0-9a-f-]{36})$/.exec(mark.attrs?.href)?.[1]
            if (!page) return mark
            const href = location.origin + "/wiki?page=" + page
            return { ...mark, attrs: { ...mark.attrs, href } }
        })
        if (marks?.some((mark) => mark.type === "link" || mark.type === "code"))
            return [{ ...node, marks }]
        return (node.text ?? "")
            .split(/\b([A-Z][A-Z0-9]*-\d+)\b/)
            .filter(Boolean)
            .map((part) =>
                ids.has(part)
                    ? { type: "itemReference", attrs: { item: ids.get(part), label: part } }
                    : { ...node, text: part },
            )
    }
    return (doc.content ?? []).flatMap(walk)
}

export function put(editor: Editor, content: JSONContent[], below: boolean) {
    const { state, view } = editor
    const { $from, $to, from, to } = state.selection
    const nodes = content.map((node) => state.schema.nodeFromJSON(node))
    const fragment = Fragment.from(nodes)
    // One paragraph takes the place of words inside a line, so a heading or a list item stays one.
    const words = from !== to && $from.sameParent($to) && nodes.length === 1 && nodes[0].isTextblock
    const tr = below
        ? state.tr.insert($to.depth ? $to.after(1) : to, fragment)
        : words
          ? state.tr.replaceWith(from, to, nodes[0].content)
          : state.tr.replaceRange(from, to, new Slice(fragment, 0, 0))
    view.dispatch(tr.scrollIntoView())
}

/** Only what was written after the last lookup belongs in the page, without a code block around all of it. */
export const textOf = (parts: Piece[]) => {
    const text = parts
        .slice(parts.reduce((from, part, i) => (part.step ? i + 1 : from), 0))
        .map((part) => part.text ?? "")
        .join("")
        .trim()
    return /^```(?:markdown|md)?\n([\s\S]*)\n```$/.exec(text)?.[1].trim() ?? text
}
