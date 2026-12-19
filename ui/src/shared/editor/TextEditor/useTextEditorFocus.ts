import { useEffect, useLayoutEffect, useState } from "react"
import type { Editor } from "@tiptap/react"
import type { Spot } from "../EditorTools"

/** Selects the word at a point, as a double click would. */
function selectWord(editor: Editor, at: { clientX: number; clientY: number }) {
    const hit = editor.isDestroyed
        ? null
        : editor.view.posAtCoords({ left: at.clientX, top: at.clientY })
    if (!hit) return
    const $hit = editor.state.doc.resolve(hit.pos)
    const text = $hit.parent.textBetween(0, $hit.parent.content.size, undefined, " ")
    const before = /[\p{L}\p{N}_]*$/u.exec(text.slice(0, $hit.parentOffset))![0].length
    const after = /^[\p{L}\p{N}_]*/u.exec(text.slice($hit.parentOffset))![0].length
    if (before + after)
        editor.commands.setTextSelection({ from: hit.pos - before, to: hit.pos + after })
}

/**
 * Text edited where it stands starts where it was clicked. Returns whether the pointer is still selecting text, and
 * the handler that starts it.
 */
export function useTextEditorFocus(
    editor: Editor | null,
    opening: { inline: boolean; at?: Spot; autoFocus: boolean; live: boolean },
) {
    const [selecting, setSelecting] = useState(false)
    const [shown] = useState(() => performance.now())
    // Only where the editor opens: the cursor is the person's from then on.
    const [start] = useState(opening)
    const clicked = opening.at
    useLayoutEffect(() => {
        const { inline, at, autoFocus, live } = start
        if (!editor || !inline || !(at || autoFocus)) return
        const go = () => {
            if (editor.isDestroyed) return
            const { view } = editor
            const block = at?.block ?? -1
            const rect = view.dom.children[block]?.getBoundingClientRect()
            const hit =
                at &&
                rect &&
                view.posAtCoords({
                    left: at.left,
                    top: rect.top + Math.min(at.down, rect.height - 2),
                })
            let end = 0
            editor.state.doc.forEach((node, offset, index) => {
                if (index <= block || block < 0) end = offset + node.nodeSize - 1
            })
            const same = hit && editor.state.doc.resolve(hit.pos).index(0) === block
            editor.commands.setTextSelection(same ? hit.pos : end)
            // The editor's own command waits a moment, and what is typed meanwhile would be lost.
            view.focus()
        }
        go()
        // The shared text is put in place once more a moment later, which would move the cursor to the start.
        if (!live) return
        const timer = setTimeout(go, 20)
        return () => clearTimeout(timer)
    }, [editor, start])
    useEffect(() => {
        if (!selecting) return
        const stop = (event: PointerEvent) => {
            setSelecting(false)
            // A double click opens the editor with its first click, so the browser sees the second as a single one.
            if (
                editor &&
                clicked &&
                performance.now() - shown < 500 &&
                Math.abs(event.clientX - clicked.left) < 5
            ) {
                const { doc } = editor.state
                setTimeout(() => editor.state.doc === doc && selectWord(editor, event))
            }
        }
        addEventListener("pointerup", stop)
        addEventListener("pointercancel", stop)
        return () => {
            removeEventListener("pointerup", stop)
            removeEventListener("pointercancel", stop)
        }
    }, [selecting, editor, clicked, shown])
    return { selecting, startSelecting: () => setSelecting(true) }
}
