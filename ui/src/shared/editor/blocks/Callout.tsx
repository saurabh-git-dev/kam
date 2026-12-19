import { Node } from "@tiptap/core"
import {
    NodeViewContent,
    NodeViewWrapper,
    ReactNodeViewRenderer,
    type NodeViewProps,
} from "@tiptap/react"
import { firstMatch } from "./find"

export const calloutNames: Record<string, string> = {
    note: "Note",
    tip: "Tip",
    important: "Important",
    warning: "Warning",
    caution: "Caution",
}
const kinds = Object.keys(calloutNames)

function EditorCallout({ node, updateAttributes }: NodeViewProps) {
    const { kind } = node.attrs
    return (
        <NodeViewWrapper className="callout" data-kind={kind}>
            <button
                type="button"
                contentEditable={false}
                className="callout-kind"
                title="Click for another kind"
                aria-label={calloutNames[kind] + ". Change the kind of note"}
                onMouseDown={(event) => event.preventDefault()}
                onClick={() =>
                    updateAttributes({ kind: kinds[(kinds.indexOf(kind) + 1) % kinds.length] })
                }
            >
                {calloutNames[kind]}
            </button>
            <NodeViewContent />
        </NodeViewWrapper>
    )
}

const first = /^ {0,3}> ?\[!(note|tip|important|warning|caution)\][ \t]*(?=\n|$)/i
/** A highlighted note, written the way GitHub does: > [!NOTE] */
export const Callout = Node.create({
    name: "callout",
    group: "block",
    content: "block+",
    defining: true,
    addAttributes: () => ({
        kind: {
            default: "note",
            parseHTML: (el) => {
                const kind = el.getAttribute("data-callout") ?? ""
                return kinds.includes(kind) ? kind : "note"
            },
        },
    }),
    parseHTML: () => [{ tag: "aside[data-callout]" }],
    renderHTML: ({ node }) => ["aside", { "data-callout": node.attrs.kind }, 0],
    addNodeView: () => ReactNodeViewRenderer(EditorCallout),
    addKeyboardShortcuts() {
        return {
            Backspace: () => {
                const { empty, $from } = this.editor.state.selection
                const inside =
                    $from.depth > 1 && $from.node(-1).type === this.type && $from.index(-1) === 0
                return (
                    empty && !$from.parentOffset && inside && this.editor.commands.lift(this.name)
                )
            },
        }
    },
    markdownTokenizer: {
        name: "callout",
        level: "block",
        start: (src) => firstMatch(src, /(?<=^|\n) {0,3}> ?\[!/g, first, true),
        tokenize: (src, _, lexer) => {
            const head = first.exec(src)
            if (!head) return
            const rest = /^(?:\n {0,3}>[^\n]*)*/.exec(src.slice(head[0].length))![0]
            const end = src[head[0].length + rest.length] === "\n" ? "\n" : ""
            return {
                type: "callout",
                raw: head[0] + rest + end,
                kind: head[1].toLowerCase(),
                tokens: lexer.blockTokens(rest.slice(1).replace(/^ {0,3}> ?/gm, "")),
            }
        },
    },
    parseMarkdown: (token, helpers) => {
        const content = (helpers.parseBlockChildren ?? helpers.parseChildren)(token.tokens ?? [])
        return {
            type: "callout",
            attrs: { kind: token.kind },
            content: content.length ? content : [{ type: "paragraph" }],
        }
    },
    renderMarkdown: (node, helpers) => {
        const body = (node.content ?? [])
            .map((child) => helpers.renderChildren([child]))
            .join("\n\n")
        return ["[!" + (node.attrs?.kind ?? "note").toUpperCase() + "]", ...body.split("\n")]
            .map((line) => (line.trim() ? "> " + line : ">"))
            .join("\n")
    },
})
