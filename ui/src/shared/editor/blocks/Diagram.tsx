import { useDark } from "../../lib/theme"
import { useEffect, useState, type ReactNode } from "react"
import type { Editor } from "@tiptap/core"
import { CodeBlockLowlight } from "@tiptap/extension-code-block-lowlight"
import { codeLanguages, editorLowlight } from "../highlight"
import { TextSelection } from "@tiptap/pm/state"
import {
    NodeViewContent,
    NodeViewWrapper,
    ReactNodeViewRenderer,
    type NodeViewProps,
} from "@tiptap/react"

export const isDiagram = (language?: string | null) => /^mermaid\b/i.test(language?.trim() ?? "")
const firstDiagram =
    "flowchart LR\n  A[Write] --> B{Is it clear?}\n  B -->|Yes| C[Publish]\n  B -->|No| A"

/** The picture of a diagram, or what is wrong with it. While it changes, the last good picture stays. */
function usePicture(source: string) {
    const dark = useDark()
    const [shown, setShown] = useState<{ picture?: string; problem?: string }>({})
    useEffect(() => {
        let here = true
        async function show() {
            if (!source.trim()) return setShown({})
            try {
                const { draw } = await import("./mermaid")
                const picture = await draw(source, dark)
                if (here) setShown({ picture })
            } catch (failure) {
                const problem = String((failure as Error)?.message ?? failure).slice(0, 400)
                if (here) setShown((old) => ({ picture: old.picture, problem }))
            }
        }
        // Only someone who is typing has to wait.
        const timer = setTimeout(show, shown.picture || shown.problem ? 300 : 0)
        return () => {
            here = false
            clearTimeout(timer)
        }
        // oxlint-disable-next-line react-hooks/exhaustive-deps -- what is shown only sets the delay; drawing again for it would loop
    }, [source, dark])
    return shown
}

/** A Mermaid diagram, with `below` under its picture. Its source shows until it is drawn, and stays when it has a mistake. */
export function Diagram({
    source,
    below,
    children,
}: {
    source: string
    below?: ReactNode
    children: ReactNode
}) {
    const { picture, problem } = usePicture(source)
    const drawn = picture && !problem
    return (
        <div data-text={source}>
            <div className="diagram">
                {drawn ? <img src={picture} alt={"Diagram: " + source} /> : children}
                {problem && (
                    <small role="status">
                        This diagram could not be drawn, so its text is shown.
                    </small>
                )}
            </div>
            {/* Outside the part that scrolls: a pressed button moves down a pixel, which would show a scrollbar there. */}
            {drawn && below}
        </div>
    )
}

function EditorDiagram({ node }: NodeViewProps) {
    const { picture, problem } = usePicture(node.textContent)
    return (
        <NodeViewWrapper className="code-block">
            <div contentEditable={false}>
                <span>Diagram (Mermaid)</span>
            </div>
            <pre>
                <NodeViewContent<"code"> as="code" />
            </pre>
            <div contentEditable={false} className="diagram">
                {picture && (
                    <img
                        src={picture}
                        alt="Preview of the diagram"
                        data-old={problem ? "" : undefined}
                    />
                )}
                {problem && <small role="status">{problem}</small>}
            </div>
        </NodeViewWrapper>
    )
}

/** The usual code block, coloured for its language. One in the language mermaid also shows its diagram while it is
 * written. */
export const CodeOrDiagram = CodeBlockLowlight.extend({
    addNodeView() {
        const diagram = ReactNodeViewRenderer(EditorDiagram, {
            update: ({ newNode, updateProps }) => {
                if (newNode.type.name !== "codeBlock" || !isDiagram(newNode.attrs.language))
                    return false
                updateProps()
                return true
            },
        })
        return (props) => {
            const { language } = props.node.attrs
            if (isDiagram(language)) return diagram(props)
            const dom = document.createElement("div")
            dom.className = "group/code relative"
            // The language of the block. Auto guesses it, as when it is read.
            const choice = dom.appendChild(document.createElement("select"))
            choice.className =
                "absolute top-1.5 right-1.5 z-1 h-auto w-auto max-w-36 bg-transparent px-1 py-px text-[11px] opacity-60 group-hover/code:opacity-100 focus:opacity-100"
            choice.contentEditable = "false"
            choice.setAttribute("aria-label", "Language of the code")
            const known = codeLanguages()
            const named = language && !known.includes(language) ? [language] : []
            for (const [value, label] of [
                ["", "Auto"],
                ...[...named, ...known].map((one) => [one, one]),
            ]) {
                choice.append(new Option(label, value, false, value === (language ?? "")))
            }
            choice.disabled = !props.editor.isEditable
            choice.addEventListener("change", () => {
                const at = props.getPos()
                if (typeof at !== "number") return
                props.editor.view.dispatch(
                    props.editor.view.state.tr.setNodeAttribute(
                        at,
                        "language",
                        choice.value || null,
                    ),
                )
            })
            const pre = dom.appendChild(document.createElement("pre"))
            const contentDOM = pre.appendChild(document.createElement("code"))
            if (language) contentDOM.className = "language-" + language
            return {
                dom,
                contentDOM,
                update: (next) => next.type === props.node.type && next.attrs.language === language,
                stopEvent: (event) => choice.contains(event.target as Node),
                ignoreMutation: (mutation) => !contentDOM.contains(mutation.target),
            }
        }
    },
}).configure({ lowlight: editorLowlight })

export function insertDiagram(editor: Editor) {
    const { tr, schema, selection } = editor.state
    const { $from } = selection
    const { codeBlock } = schema.nodes
    if (!$from.depth) return
    // Text on the line stays above the diagram.
    const above = $from.parent.content.size > 0
    const index = $from.index(-1) + (above ? 1 : 0)
    if (!$from.node(-1).canReplaceWith(index, above ? index : index + 1, codeBlock)) return
    const at = above ? $from.after() : $from.before()
    tr.replaceWith(
        at,
        $from.after(),
        codeBlock.create({ language: "mermaid" }, schema.text(firstDiagram)),
    )
    tr.setSelection(TextSelection.create(tr.doc, at + 1 + firstDiagram.length)).scrollIntoView()
    editor.view.dispatch(tr)
}
