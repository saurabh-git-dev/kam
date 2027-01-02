import type { Editor } from "@tiptap/react"
import { EditorBar, Kbd, type EditorTool } from "@kam/ui"
import { Paperclip, Plus } from "@kam/ui/icons"
import { ExpandButton } from "./ExpandButton"
import { CopyText } from "../../components/CopyLink"
import { keysOf } from "../../keyboard/keyMap"
import { keysText } from "../../keyboard/keys"
import { blockByType, blocks, type Block, type BlockType } from "./blockList"
import { useEditorBarChoice } from "./editorBarChoice"
import { iconButton } from "./chrome"

const markShortcuts: Partial<Record<BlockType, string>> = {
    bold: "editor-bold",
    italic: "editor-italic",
    code: "editor-code",
}
const heading = blocks[1]
const barTools: [string, string, Block][] = [
    ["Text", "bold", blockByType("bold")],
    ["Text", "italic", blockByType("italic")],
    ["Text", "strike", blockByType("strike")],
    ["Text", "code", blockByType("code")],
    ["Blocks", "heading", heading],
    ["Blocks", "blockquote", blockByType("blockquote")],
    ["Blocks", "codeBlock", blockByType("codeBlock")],
    ["Blocks", "horizontalRule", blockByType("horizontalRule")],
    ["Lists", "bulletList", blockByType("bulletList")],
    ["Lists", "orderedList", blockByType("orderedList")],
    ["Lists", "taskList", blockByType("taskList")],
    ["Insert", "link", blockByType("link")],
    ["Insert", "mention", blockByType("mention")],
    ["Insert", "reference", blockByType("reference")],
    ["Insert", "upload", blockByType("upload")],
    ["Insert", "table", blockByType("table")],
]

export type BoxTools = {
    /** Attaches files below the text: a tool beside the image, always shown. */
    attach?: () => void
    /** Makes the box large, in a window of its own: a button at the end of the tools. */
    expand?: () => void
}

function pressed(editor: Editor, block: Block) {
    if (block === heading) return editor.isActive("heading", { level: 2 })
    return editor.isActive(block[2])
}

/** The comment editor's toolbar, as the person chose it: a button each, a menu per group, or none (only /). */
export function FormatBar({
    editor,
    label,
    value,
    mentions,
    upload,
    attach,
    expand,
    insert,
    toggleBlocks,
}: {
    editor: Editor
    label: string
    value: string
    mentions: boolean
    upload: boolean
    insert: (block: Block) => void
    toggleBlocks: () => void
} & BoxTools) {
    const { layout, shown } = useEditorBarChoice()
    if (layout === "off") return null
    const usable = barTools.filter(
        ([, id]) => (id !== "mention" || mentions) && (id !== "upload" || upload),
    )
    const tools: EditorTool[] = [
        ...usable.map(([group, id, block]) => {
            const [title, Icon, type] = block
            const shortcut = markShortcuts[type]
            return {
                id,
                group,
                label: block === heading ? "Heading" : title,
                icon: <Icon />,
                shortcut: shortcut && keysText(keysOf(shortcut)),
            }
        }),
        { id: "blocks", group: "Insert", label: "Every block", icon: <Plus />, shortcut: "/" },
    ]
    if (attach) {
        const paperclip = {
            id: "attach",
            group: "Insert",
            label: "Attach files",
            icon: <Paperclip />,
        }
        tools.splice(tools.findIndex((tool) => tool.id === "upload") + 1 || -1, 0, paperclip)
    }
    return (
        <EditorBar
            label={label + " formatting"}
            tools={tools}
            shown={attach ? [...shown, "attach"] : shown}
            layout={layout}
            pressed={usable.filter(([, , block]) => pressed(editor, block)).map(([, id]) => id)}
            onRun={(id) => {
                if (id === "attach") return attach?.()
                const tool = usable.find((one) => one[1] === id)
                if (tool) insert(tool[2])
                else {
                    editor.commands.focus()
                    toggleBlocks()
                }
            }}
            last={expand && <ExpandButton expand={expand} />}
            end={
                <>
                    <span className="not-can-hover:hidden">
                        <Kbd>/</Kbd> for everything
                    </span>
                    <CopyText
                        className={iconButton}
                        label={"Copy the " + label.toLowerCase() + " as Markdown"}
                        title="Copy as Markdown"
                        text={() => value}
                        done="Markdown copied"
                        size={16}
                        disabled={!value.trim()}
                    />
                </>
            }
        />
    )
}
