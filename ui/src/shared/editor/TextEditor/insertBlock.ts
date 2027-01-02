import type { Editor } from "@tiptap/react"
import { ownParagraph } from "../lines"
import { insertDiagram } from "../blocks/Diagram"
import { insertFold } from "../blocks/Fold"
import { insertFormula } from "../blocks/Formula"
import { slash, type Block, type BlockType } from "./blockList"

/** What stays within the line: it needs no paragraph of its own. */
const inLine: BlockType[] = [
    "upload",
    "existing",
    "drawing",
    "link",
    "mention",
    "reference",
    "bold",
    "italic",
    "strike",
    "code",
]

/** Writes @ or # at the cursor, with a space before it when it follows a word. */
export function startWith(editor: Editor, sign: string) {
    const { $from } = editor.state.selection
    const before = $from.parent.textBetween(0, $from.parentOffset, undefined, " ")
    editor
        .chain()
        .focus()
        .insertContent(/\S$/.test(before) ? " " + sign : sign)
        .run()
}

/**
 * Puts a block at the cursor in place of what was typed after the slash. Pilot, drawings, files and links only clear
 * the slash: the editor opens their window next. A mark of text is turned on for what is typed next.
 */
export function insertBlock(editor: Editor, block: Block) {
    const query = slash(editor)
    const { $from } = editor.state.selection
    // A formula can stand inside a sentence. Alone on its line it gets its own block.
    const within = $from.parent.content.size > (query === undefined ? 0 : query.length + 1)
    if (!inLine.includes(block[2]) && !(block[2] === "formula" && within)) ownParagraph(editor.view)
    const chain = editor.chain().focus()
    if (query !== undefined)
        chain.deleteRange({
            from: editor.state.selection.from - query.length - 1,
            to: editor.state.selection.from,
        })
    switch (block[2]) {
        case "heading":
            chain.toggleHeading({ level: block[3] }).run()
            break
        case "bulletList":
            chain.toggleBulletList().run()
            break
        case "orderedList":
            chain.toggleOrderedList().run()
            break
        case "taskList":
            chain.toggleTaskList().run()
            break
        case "blockquote":
            chain.toggleBlockquote().run()
            break
        case "codeBlock":
            chain.toggleCodeBlock().run()
            break
        case "horizontalRule":
            chain.setHorizontalRule().run()
            break
        case "table":
            chain.insertTable({ rows: 3, cols: 2, withHeaderRow: true }).run()
            break
        case "callout":
            if (editor.isActive("callout"))
                chain.updateAttributes("callout", { kind: block[3] }).run()
            else chain.wrapIn("callout", { kind: block[3] }).run()
            break
        case "fold":
            chain.run()
            insertFold(editor)
            break
        case "formula":
            chain.run()
            insertFormula(editor, within)
            break
        case "diagram":
            chain.run()
            insertDiagram(editor)
            break
        case "bold":
        case "italic":
        case "strike":
        case "code":
            chain.toggleMark(block[2]).run()
            break
        case "mention":
            chain.run()
            startWith(editor, "@")
            break
        case "reference":
            chain.run()
            startWith(editor, "#")
            break
        default:
            chain.run()
    }
}
