import { Node, type Editor } from "@tiptap/core"
import { TextSelection } from "@tiptap/pm/state"
import { firstMatch } from "./find"

const escapes: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;" }
const signs: Record<string, string> = { amp: "&", lt: "<", gt: ">", quot: '"', "#39": "'" }
const head =
    /^ {0,3}<details( open)?>[ \t]*\n?(?:[ \t]*<summary>([^\n]*?)<\/summary>)?[ \t]*(?=\n|$)/i

/** Reads one section up to its own end, past sections and code inside it. */
function read(src: string) {
    const found = head.exec(src)
    if (!found || !src.includes("</details>")) return
    let depth = 1
    let fence = ""
    let at = found[0].length + 1
    while (at < src.length) {
        const next = src.indexOf("\n", at)
        const stop = next < 0 ? src.length : next
        const line = src.slice(at, stop)
        const mark = /^ {0,3}(`{3,}|~{3,})/.exec(line)?.[1]
        if (fence) {
            if (mark?.startsWith(fence) && line.trim() === mark) fence = ""
        } else if (mark) fence = mark
        else if (/^ {0,3}<details( open)?>/i.test(line)) {
            // Many sections that never end would otherwise be read to the end of the page, each of them.
            if (++depth > 20) return
        } else if (/^ {0,3}<\/details>[ \t]*$/.test(line) && !--depth)
            return {
                raw: src.slice(0, next < 0 ? stop : stop + 1),
                open: !!found[1],
                title: (found[2] ?? "")
                    .replace(/&(amp|lt|gt|quot|#39);/g, (_, name) => signs[name])
                    .trim(),
                // Empty lines at both ends would become empty paragraphs.
                body: src.slice(found[0].length + 1, at).replace(/^(?:[ \t]*\n)+|\s+$/g, ""),
            }
        at = stop + 1
    }
}

/** A part of the text that opens with a click on its title. */
export const Fold = Node.create({
    name: "fold",
    group: "block",
    content: "foldTitle block+",
    defining: true,
    addAttributes: () => ({
        open: { default: false, parseHTML: (el) => el.hasAttribute("data-open"), rendered: false },
    }),
    parseHTML: () => [{ tag: "details" }],
    renderHTML: ({ node }) => [
        "details",
        { open: "", ...(node.attrs.open && { "data-open": "" }) },
        0,
    ],
    // While writing, a section stays open: nobody can check text they do not see.
    addNodeView: () => () => {
        const dom = document.createElement("div")
        dom.className = "fold"
        return { dom, contentDOM: dom }
    },
    addKeyboardShortcuts() {
        const inTitle = () => {
            const { empty, $from } = this.editor.state.selection
            return empty && $from.parent.type.name === "foldTitle" ? $from : null
        }
        return {
            Enter: () => {
                const $from = inTitle()
                if (!$from) return false
                const { tr } = this.editor.state
                tr.setSelection(
                    TextSelection.near(tr.doc.resolve($from.after()), 1),
                ).scrollIntoView()
                this.editor.view.dispatch(tr)
                return true
            },
            Backspace: () => {
                const $from = inTitle()
                if (!$from || $from.parentOffset) return false
                const fold = $from.node(-1)
                const at = $from.before(-1)
                const { tr, schema } = this.editor.state
                const parts = [schema.nodes.paragraph.create(null, $from.parent.content)]
                fold.forEach((child, _, index) => void (index && parts.push(child)))
                tr.replaceWith(at, at + fold.nodeSize, parts)
                this.editor.view.dispatch(tr.setSelection(TextSelection.create(tr.doc, at + 1)))
                return true
            },
        }
    },
    markdownTokenizer: {
        name: "fold",
        level: "block",
        start: (src) => firstMatch(src, /(?<=^|\n) {0,3}<details/gi, read, true),
        tokenize: (src, _, lexer) => {
            const found = read(src)
            if (!found) return
            const { raw, open, title, body } = found
            return { type: "fold", raw, open, title, tokens: lexer.blockTokens(body) }
        },
    },
    parseMarkdown: (token, helpers) => {
        const content = (helpers.parseBlockChildren ?? helpers.parseChildren)(token.tokens ?? [])
        return {
            type: "fold",
            attrs: { open: token.open },
            content: [
                {
                    type: "foldTitle",
                    content: token.title ? [{ type: "text", text: token.title }] : [],
                },
                ...(content.length ? content : [{ type: "paragraph" }]),
            ],
        }
    },
    renderMarkdown: (node, helpers) => {
        const [title, ...rest] = node.content ?? []
        const text = (title?.content ?? []).map((part) => part.text ?? "").join("")
        return [
            node.attrs?.open ? "<details open>" : "<details>",
            "<summary>" + text.replace(/[&<>]/g, (sign) => escapes[sign]) + "</summary>",
            "",
            rest.map((child) => helpers.renderChildren([child])).join("\n\n"),
            "",
            "</details>",
        ].join("\n")
    },
})

export const FoldTitle = Node.create({
    name: "foldTitle",
    content: "text*",
    marks: "",
    defining: true,
    parseHTML: () => [{ tag: "summary" }],
    renderHTML: () => ["summary", 0],
    // In a real summary the space key would close the section.
    addNodeView: () => () => {
        const dom = document.createElement("div")
        dom.className = "fold-title"
        return { dom, contentDOM: dom }
    },
})

/** Puts the line with the cursor into a new section, and goes to its title. */
export function insertFold(editor: Editor) {
    const { tr, schema, selection } = editor.state
    const { $from } = selection
    const { fold, foldTitle, paragraph } = schema.nodes
    if (!$from.depth) return
    const index = $from.index(-1)
    if (!$from.node(-1).canReplaceWith(index, index + 1, fold)) return
    const line = $from.parent.type === foldTitle ? paragraph.create() : $from.parent
    tr.replaceWith($from.before(), $from.after(), fold.create(null, [foldTitle.create(), line]))
    editor.view.dispatch(tr.setSelection(TextSelection.create(tr.doc, $from.before() + 2)))
}
