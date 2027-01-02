import type { Editor } from "@tiptap/react"
import { Heading2, Link2 } from "@kam/ui/icons"
import { blockByType, blocks, marks, type Block } from "./blockList"
import { iconButton } from "./chrome"

const lists = [blockByType("bulletList"), blockByType("orderedList"), blockByType("taskList")]

export function FormatButtons({
    editor,
    insert,
    editLink,
}: {
    editor: Editor
    insert: (block: Block) => void
    editLink: () => void
}) {
    return (
        <>
            {marks.map(([title, Icon, mark]) => (
                <button
                    type="button"
                    className={iconButton}
                    key={mark}
                    title={title}
                    aria-label={title}
                    aria-pressed={editor.isActive(mark)}
                    onClick={() => editor.chain().focus().toggleMark(mark).run()}
                >
                    <Icon />
                </button>
            ))}
            <button
                type="button"
                className={iconButton}
                title="Link (Ctrl K)"
                aria-label="Link"
                aria-pressed={editor.isActive("link")}
                onClick={editLink}
            >
                <Link2 />
            </button>
            <button
                type="button"
                className={iconButton}
                title="Heading 2"
                aria-label="Heading 2"
                aria-pressed={editor.isActive("heading", { level: 2 })}
                onClick={() => insert(blocks[1])}
            >
                <Heading2 />
            </button>
            {lists.map((block) => {
                const [title, Icon, type] = block
                return (
                    <button
                        type="button"
                        className={iconButton}
                        key={type}
                        aria-label={title}
                        title={title}
                        aria-pressed={editor.isActive(type)}
                        onClick={() => insert(block)}
                    >
                        <Icon />
                    </button>
                )
            })}
        </>
    )
}
