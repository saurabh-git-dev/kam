import { Node } from "@tiptap/core"
import {
    NodeViewContent,
    NodeViewWrapper,
    ReactNodeViewRenderer,
    type NodeViewProps,
} from "@tiptap/react"
import { calloutNames, calloutSyntax } from "../syntax/blocks"

export { calloutNames }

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
    markdownTokenizer: calloutSyntax.tokenizer,
    parseMarkdown: calloutSyntax.parse,
    renderMarkdown: (node, helpers) => {
        const body = (node.content ?? [])
            .map((child) => helpers.renderChildren([child]))
            .join("\n\n")
        return ["[!" + (node.attrs?.kind ?? "note").toUpperCase() + "]", ...body.split("\n")]
            .map((line) => (line.trim() ? "> " + line : ">"))
            .join("\n")
    },
})
