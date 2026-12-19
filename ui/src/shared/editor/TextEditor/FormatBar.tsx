import type { ReactNode } from "react"
import type { Editor } from "@tiptap/react"
import { AtSign, Hash, Image, Maximize2, Minimize2, Plus, Redo2, Undo2 } from "@kam/ui/icons"
import { CopyText } from "../../components/linked"
import { iconButton, iconButtonEnd, toolbar } from "./chrome"

/** Writes @ or # at the cursor, with a space before it when it follows a word. */
function startWith(editor: Editor, sign: string) {
    const { $from } = editor.state.selection
    const before = $from.parent.textBetween(0, $from.parentOffset, undefined, " ")
    editor
        .chain()
        .focus()
        .insertContent(/\S$/.test(before) ? " " + sign : sign)
        .run()
}

/** The toolbar above a text box: formats, references, files, blocks, undo, copy and its size. */
export function FormatBar({
    editor,
    label,
    value,
    formats,
    mentions,
    pickFile,
    blocksOpen,
    toggleBlocks,
    bigger,
    resize,
}: {
    editor: Editor
    label: string
    value: string
    formats: ReactNode
    mentions: boolean
    /** Opens the file picker. Missing where text has no place to keep files. */
    pickFile?: () => void
    blocksOpen: boolean
    toggleBlocks: () => void
    bigger: boolean
    resize: () => void
}) {
    return (
        <div
            className={toolbar}
            role="toolbar"
            tabIndex={-1}
            aria-label={label + " formatting"}
            onMouseDown={(e) => e.preventDefault()}
        >
            {formats}
            <button
                type="button"
                className={iconButton}
                title="Refer to a work item (#)"
                aria-label="Refer to a work item"
                onClick={() => startWith(editor, "#")}
            >
                <Hash />
            </button>
            {mentions && (
                <button
                    type="button"
                    className={iconButton}
                    title="Mention someone (@)"
                    aria-label="Mention someone"
                    onClick={() => startWith(editor, "@")}
                >
                    <AtSign />
                </button>
            )}
            {pickFile && (
                <button
                    type="button"
                    className={iconButton}
                    title="Put an image or file in the text. You can also paste or drop it."
                    aria-label="Insert image or file"
                    onClick={pickFile}
                >
                    <Image />
                </button>
            )}
            <button
                type="button"
                className={iconButton}
                title="Insert block (/)"
                aria-label="Insert block"
                aria-expanded={blocksOpen}
                onClick={() => {
                    editor.commands.focus()
                    toggleBlocks()
                }}
            >
                <Plus />
            </button>
            <button
                type="button"
                className={iconButton}
                title="Undo"
                aria-label="Undo"
                onClick={() => editor.chain().focus().undo().run()}
            >
                <Undo2 />
            </button>
            <button
                type="button"
                className={iconButton}
                title="Redo"
                aria-label="Redo"
                onClick={() => editor.chain().focus().redo().run()}
            >
                <Redo2 />
            </button>
            <CopyText
                className={iconButton}
                label={"Copy the " + label.toLowerCase() + " as Markdown"}
                title="Copy as Markdown"
                text={() => value}
                done="Markdown copied"
                size={16}
                disabled={!value.trim()}
            />
            <button
                type="button"
                className={iconButtonEnd}
                title={bigger ? "Make smaller" : "Make bigger"}
                aria-label={bigger ? "Make smaller" : "Make bigger"}
                onClick={resize}
            >
                {bigger ? <Minimize2 /> : <Maximize2 />}
            </button>
        </div>
    )
}
