import { createElement, type ReactNode } from "react"
import { common, createLowlight } from "lowlight"

/** Colours code in about 35 common languages. The editor and the read view use the same one. */
export const lowlight = createLowlight(common)

export const codeLanguages = () => [...lowlight.listLanguages(), "mermaid"].toSorted()

type Tree = ReturnType<typeof lowlight.highlight>

// Guessing is only for code without a language, of a size that stays quick, and only when the guess is clear enough
// that plain text is not coloured as code.
const guessable = 20_000
const sure = 5

function plain(value: string): Tree {
    return {
        type: "root",
        children: [{ type: "text", value }],
        data: { language: undefined, relevance: 0 },
    }
}

export function guessed(value: string): Tree {
    if (value.length > guessable) return plain(value)
    const tree = lowlight.highlightAuto(value)
    return (tree.data?.relevance ?? 0) >= sure ? tree : plain(value)
}

/** For the editor: code without a known language is guessed in the same way as when it is read. */
export const editorLowlight = { ...lowlight, highlightAuto: guessed }

type Hast = {
    type: string
    value?: string
    tagName?: string
    properties?: { className?: string[] }
    children?: Hast[]
}

function render(node: Hast, key: number): ReactNode {
    if (node.type === "text") return node.value
    const children = (node.children ?? []).map(render)
    if (node.type !== "element") return children
    return createElement(
        node.tagName ?? "span",
        { key, className: node.properties?.className?.join(" ") },
        ...children,
    )
}

export function highlighted(code: string, language?: string): ReactNode {
    const name = language?.trim().toLowerCase()
    if (code.length > 100_000 || (name && !lowlight.registered(name))) return code
    try {
        return render((name ? lowlight.highlight(name, code) : guessed(code)) as Hast, 0)
    } catch {
        return code
    }
}
