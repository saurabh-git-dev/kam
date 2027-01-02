import { Node, type Editor } from "@tiptap/core"
import { TextSelection } from "@tiptap/pm/state"
import { foldSyntax } from "../syntax/blocks"

const escapes: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;" }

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
    markdownTokenizer: foldSyntax.tokenizer,
    parseMarkdown: foldSyntax.parse,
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
