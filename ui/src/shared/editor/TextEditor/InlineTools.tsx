import type { ReactNode } from "react"
import type { Editor } from "@tiptap/react"
import { MessageSquare, Sparkles } from "@kam/ui/icons"
import { CopyText } from "../../components/linked"
import { SelectionBar } from "../SelectionBar"
import { markdown } from "../Markdown"
import { TableTools } from "./EditorBars"
import { floatingToolbar, iconButton } from "./chrome"

/** The selected text as Markdown. */
const selectedMarkdown = (editor: Editor) =>
    markdown
        .serialize({
            type: "doc",
            content: editor.state.selection.content().content.toJSON() ?? [],
        })
        .trimEnd()

/** Tools beside the selected text of text edited where it stands: formats, Pilot, copy, comment and tables. */
export function InlineTools({
    editor,
    label,
    formats,
    linkForm,
    improve,
    comment,
}: {
    editor: Editor
    label: string
    formats: ReactNode
    /** The link being written, if one is. */
    linkForm: ReactNode
    /** Asks Pilot to change the selected text. Missing where there is no Pilot. */
    improve?: () => void
    /** Starts a comment on the selected text. Only for text that has comments beside it. */
    comment?: (range: Range) => void
}) {
    const { selection } = editor.state
    const marking = !selection.empty && !("node" in selection) && !editor.isActive("codeBlock")
    const improving = marking && !!improve && !("$anchorCell" in selection)
    const commenting = !!comment && !selection.empty && !("node" in selection)
    const table = editor.isActive("table")
    if (!linkForm && !marking && !commenting && !table) return null
    return (
        <SelectionBar editor={editor}>
            {(marking || commenting || linkForm) && (
                <div
                    className={floatingToolbar}
                    role="toolbar"
                    tabIndex={-1}
                    aria-label={label + " formatting"}
                    onMouseDown={(e) => e.preventDefault()}
                >
                    {improving && (
                        <button
                            type="button"
                            className={iconButton}
                            title="Ask Pilot to change this text"
                            aria-label="Ask Pilot to change this text"
                            onClick={improve}
                        >
                            <Sparkles />
                        </button>
                    )}
                    {(marking || linkForm) && formats}
                    {marking && (
                        <CopyText
                            className={iconButton}
                            label="Copy the selected text as Markdown"
                            title="Copy as Markdown"
                            text={() => selectedMarkdown(editor)}
                            done="Markdown copied"
                            size={16}
                        />
                    )}
                    {commenting && (
                        <button
                            type="button"
                            className={iconButton}
                            title="Comment"
                            aria-label="Comment"
                            onClick={() => {
                                const chosen = getSelection()
                                if (chosen?.rangeCount) comment(chosen.getRangeAt(0).cloneRange())
                            }}
                        >
                            <MessageSquare />
                        </button>
                    )}
                </div>
            )}
            {linkForm}
            {table && !linkForm && <TableTools editor={editor} floating />}
        </SelectionBar>
    )
}
