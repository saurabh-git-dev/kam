import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent } from "react"
import { InputRule, Node, type Editor } from "@tiptap/core"
import { NodeSelection, TextSelection } from "@tiptap/pm/state"
import { NodeViewWrapper, ReactNodeViewRenderer, type NodeViewProps } from "@tiptap/react"
import { firstMatch } from "./find"

type Katex = typeof import("katex").default
let katex: Katex | undefined
let loading: Promise<Katex> | undefined
const load = () =>
    (loading ??= Promise.all([import("katex"), import("katex/dist/katex.min.css")])
        .then(([module]) => (katex = module.default))
        .catch((failure) => {
            loading = undefined
            throw failure
        }))

/** A formula. Until it can be drawn, its source shows. */
export function Formula({ tex, block = false }: { tex: string; block?: boolean }) {
    const root = useRef<HTMLSpanElement>(null)
    const [ready, setReady] = useState(!!katex)
    useEffect(() => {
        let here = true
        if (!ready)
            load().then(
                () => here && setReady(true),
                () => {},
            )
        return () => void (here = false)
    }, [ready])
    useLayoutEffect(() => {
        if (!ready || !root.current) return
        // Without trust, a formula cannot make links, load pictures or add HTML.
        katex!.render(tex, root.current, {
            displayMode: block,
            throwOnError: false,
            trust: false,
            strict: "ignore",
            maxSize: 20,
        })
    }, [ready, tex, block])
    const name = block ? "formula block" : "formula"
    // Two elements, so React never takes out text that the formula has replaced.
    return ready ? (
        <span key="drawn" ref={root} className={name} data-text={tex} />
    ) : (
        <code key="source" className={name} data-text={tex}>
            {tex}
        </code>
    )
}

/** Puts the cursor beside a formula, also when it is the last thing on the page. */
function leave(editor: Editor, pos: number, before = false) {
    const { tr, doc, schema } = editor.state
    const node = doc.nodeAt(pos)
    if (!node) return
    const to = before ? pos : pos + node.nodeSize
    if (node.isBlock && !before && !doc.resolve(to).nodeAfter)
        tr.insert(to, schema.nodes.paragraph.create())
    const $to = tr.doc.resolve(to)
    tr.setSelection(
        node.isInline ? TextSelection.create(tr.doc, to) : TextSelection.near($to, before ? -1 : 1),
    )
    editor.view.dispatch(tr)
    editor.view.focus()
}

function EditorFormula({ node, editor, selected, getPos, deleteNode }: NodeViewProps) {
    const block = node.type.name === "formulaBlock"
    const tex: string = node.attrs.tex
    const [text, setText] = useState(tex)
    // A formula changed elsewhere, such as by undo or another person, is shown in the field.
    const [seen, setSeen] = useState(tex)
    if (seen !== tex) {
        setSeen(tex)
        setText(tex)
    }
    const field = useRef<HTMLTextAreaElement>(null)
    useEffect(() => {
        // Moving a block selects it too, and then the field would end the move.
        if (selected && editor.isEditable && !editor.view.dragging)
            field.current?.focus({ preventScroll: true })
    }, [selected, editor])
    function change(next: string) {
        const pos = getPos()
        setText(next)
        // Unlike a new node, a changed attribute keeps the formula selected.
        if (pos !== undefined)
            editor.view.dispatch(editor.state.tr.setNodeAttribute(pos, "tex", next))
    }
    function key(event: KeyboardEvent<HTMLTextAreaElement>) {
        if (event.nativeEvent.isComposing || event.ctrlKey || event.metaKey || event.altKey) return
        const { selectionStart: at, selectionEnd: end, value } = event.currentTarget
        const pos = getPos()
        if (pos === undefined) return
        const back = event.key === "ArrowLeft" && at === 0 && end === 0
        const on = event.key === "ArrowRight" && at === value.length
        if (event.key === "Backspace" && !value) {
            event.preventDefault()
            deleteNode()
            editor.view.focus()
        } else if (
            back ||
            on ||
            event.key === "Escape" ||
            (event.key === "Enter" && !event.shiftKey)
        ) {
            event.preventDefault()
            event.stopPropagation()
            leave(editor, pos, back)
        }
    }
    return (
        <NodeViewWrapper
            as={block ? "div" : "span"}
            className={"editor-formula" + (block ? " block" : "") + (selected ? " selected" : "")}
            contentEditable={false}
            onClick={() => {
                const pos = getPos()
                // The many small parts of a drawn formula keep the editor from seeing the click as one on the formula.
                if (!selected && pos !== undefined) editor.commands.setNodeSelection(pos)
                // The editor takes the focus for itself while it handles the click.
                setTimeout(() => field.current?.focus({ preventScroll: true }))
            }}
        >
            {tex.trim() ? (
                <Formula tex={tex} block={block} />
            ) : (
                <span className="formula empty">Formula</span>
            )}
            {selected && editor.isEditable && (
                <textarea
                    ref={field}
                    className="formula-field"
                    aria-label="Formula in TeX"
                    placeholder={block ? "\\frac{a}{b} = \\sqrt{x}" : "x^2"}
                    spellCheck={false}
                    rows={block ? Math.min(8, text.split("\n").length) : 1}
                    value={text}
                    onChange={(event) =>
                        change(
                            block
                                ? event.target.value
                                : event.target.value.replace(/\s*\n\s*/g, " "),
                        )
                    }
                    onKeyDown={key}
                />
            )}
        </NodeViewWrapper>
    )
}

// Prices and shell variables use the same sign: "$5 and $10" and "$HOME/$USER" must stay text.
const plain = /^\$(?![\s$])((?:\\[^\n]|[^$\\\n])*?(?:\\[^\n]|[^\s\\$\-–—/+=(,:;&|]))\$(?![\w$])/
// The form GitHub also reads, for a formula that touches a word.
const ticked = /^\$`([^`\n]+)`\$/
const block =
    /^ {0,3}\$\$[ \t]*\n?((?:(?!\$\$|\n[ \t]*\n)[\s\S])*?\S)[ \t]*\n?[ \t]*\$\$[ \t]*(?:\n|$)/
const sign = /(?<![\w$\\])\$(?=[^\s$])/g

/** Text that would turn into a formula when it is read again. */
export const looksLikeFormula = (text: string) =>
    firstMatch(text, sign, plain) >= 0 || firstMatch(text, /(?<=^|\n) {0,3}\$\$/g, block) >= 0
/** Between letters, or with an unusual end, the plain form would not be read as a formula. */
export const needsTicks = (tex: string, before: string, after: string) =>
    !tex.includes("`") &&
    (/[\w$\\]$/.test(before) || /^[\w$]/.test(after) || !plain.test("$" + tex + "$"))

const tex = {
    default: "",
    parseHTML: (el: HTMLElement) => el.getAttribute("data-formula"),
}
export const InlineFormula = Node.create({
    name: "formula",
    group: "inline",
    inline: true,
    atom: true,
    addAttributes: () => ({ tex }),
    parseHTML: () => [{ tag: "span[data-formula]" }],
    renderHTML: ({ node }) => [
        "span",
        { "data-formula": node.attrs.tex },
        "$" + node.attrs.tex + "$",
    ],
    renderText: ({ node }) => "$" + node.attrs.tex + "$",
    addNodeView: () => ReactNodeViewRenderer(EditorFormula, { as: "span" }),
    addInputRules() {
        return [
            new InputRule({
                find: (text) => {
                    const at = text.endsWith("$") ? text.lastIndexOf("$", text.length - 2) : -1
                    if (at < 0 || /[\w$\\]$/.test(text.slice(0, at))) return null
                    const found = plain.exec(text.slice(at))
                    return found && { index: at, text: found[0], data: { tex: found[1] } }
                },
                handler: ({ state, range, match }) => {
                    state.tr.replaceWith(
                        range.from,
                        range.to,
                        this.type.create({ tex: match.data?.tex }),
                    )
                },
            }),
        ]
    },
    markdownTokenizer: {
        name: "formula",
        level: "inline",
        start: (src) => {
            const found = [firstMatch(src, sign, plain), firstMatch(src, /\$`/g, ticked)].filter(
                (at) => at >= 0,
            )
            return found.length ? Math.min(...found) : -1
        },
        tokenize: (src) => {
            const match = ticked.exec(src) ?? plain.exec(src)
            return match ? { type: "formula", raw: match[0], tex: match[1] } : undefined
        },
    },
    parseMarkdown: (token) => ({ type: "formula", attrs: { tex: token.tex } }),
    renderMarkdown: (node) => {
        const source = (node.attrs?.tex ?? "").trim()
        return !source ? "" : node.attrs?.ticks ? "$`" + source + "`$" : "$" + source + "$"
    },
})

export const BlockFormula = Node.create({
    name: "formulaBlock",
    group: "block",
    atom: true,
    addAttributes: () => ({ tex }),
    parseHTML: () => [{ tag: "div[data-formula]" }],
    renderHTML: ({ node }) => [
        "div",
        { "data-formula": node.attrs.tex },
        "$$" + node.attrs.tex + "$$",
    ],
    renderText: ({ node }) => "$$\n" + node.attrs.tex + "\n$$",
    addNodeView: () => ReactNodeViewRenderer(EditorFormula),
    addInputRules() {
        return [
            new InputRule({
                find: /^\$\$\s$/,
                handler: ({ state, range }) => {
                    const $from = state.doc.resolve(range.from)
                    // Text after the signs stays text.
                    if ($from.parent.content.size > range.to - range.from) return null
                    const at = $from.before()
                    state.tr.replaceWith(at, $from.after(), this.type.create())
                    state.tr.setSelection(NodeSelection.create(state.tr.doc, at))
                },
            }),
        ]
    },
    markdownTokenizer: {
        name: "formulaBlock",
        level: "block",
        start: (src) => firstMatch(src, /(?<=^|\n) {0,3}\$\$/g, block, true),
        tokenize: (src) => {
            const match = block.exec(src)
            return match ? { type: "formulaBlock", raw: match[0], tex: match[1] } : undefined
        },
    },
    parseMarkdown: (token) => ({ type: "formulaBlock", attrs: { tex: token.tex } }),
    renderMarkdown: (node) => {
        // An empty line or another $$ would end the formula early.
        const source = (node.attrs?.tex ?? "")
            .replace(/\n\s*\n/g, "\n")
            .replaceAll("$$", "$ $")
            .trim()
        return source && "$$\n" + source + "\n$$"
    },
})

/** Puts an empty formula at the cursor, ready to be written. */
export function insertFormula(editor: Editor, inline: boolean) {
    const { tr, schema, selection } = editor.state
    const { $from } = selection
    const { formula, formulaBlock } = schema.nodes
    const index = $from.depth ? $from.index(-1) : 0
    // The first line of a list entry can only be text.
    if (inline || !$from.depth || !$from.node(-1).canReplaceWith(index, index + 1, formulaBlock)) {
        tr.replaceSelectionWith(formula.create())
        tr.setSelection(NodeSelection.create(tr.doc, $from.pos))
    } else {
        tr.replaceWith($from.before(), $from.after(), formulaBlock.create())
        tr.setSelection(NodeSelection.create(tr.doc, $from.before()))
    }
    editor.view.dispatch(tr)
}
