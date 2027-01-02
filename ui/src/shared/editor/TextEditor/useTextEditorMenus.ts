import { useEffect, useState, type KeyboardEvent, type RefObject } from "react"
import type { Editor } from "@tiptap/react"
import {
    insertReference,
    referenceQuery,
    useFoundItems,
    type ItemReference,
} from "../ItemReferences"
import { findPeople, insertMention, mentionQuery, type Mentionable } from "../Mentions"
import { currentBlock, moveBlock } from "../EditorTools"
import { safeLink } from "../../lib/safeLink"
import { placeFile } from "../../files/TextFiles"
import { canDraw } from "../blocks/Drawing"
import { blockChoices, slash, type Block } from "./blockList"
import { insertBlock } from "./insertBlock"
import { keysOf } from "../../keyboard/keyMap"
import { chordOf } from "../../keyboard/keys"

type StoredFile = { id: string; fileName: string }

// The marks with a shortcut in the registry, where a person can change its keys.
const marked = [
    ["editor-bold", "bold"],
    ["editor-italic", "italic"],
    ["editor-code", "code"],
] as const

/**
 * The lists that follow the cursor (blocks after /, people after @, work items after #, files already here) and the
 * link being written, with the keys that move through them.
 */
export function useTextEditorMenus({
    root,
    inline,
    source,
    people,
    files,
    upload,
    pilot,
    report,
    open,
}: {
    root: RefObject<HTMLDivElement | null>
    inline: boolean
    source: boolean
    people?: Mentionable[]
    files: StoredFile[]
    upload: boolean
    pilot: boolean
    report: (notice: string) => void
    /** Opens what a block needs before it is in the text. */
    open: { pilot: () => void; drawing: () => void; upload: () => void }
}) {
    const [menu, setMenu] = useState<string>()
    const [mention, setMention] = useState<string>()
    const [reference, setReference] = useState<string>()
    const [choosing, setChoosing] = useState(false)
    const [active, setActive] = useState(0)
    const [link, setLink] = useState<string>()

    const choices = blockChoices(menu, {
        upload,
        draw: canDraw,
        files: files.length > 0,
        pilot,
        mentions: !!people,
    })
    useEffect(() => {
        // The list of blocks is longer than the space it has.
        root.current
            ?.querySelector('[role="option"][aria-selected="true"]')
            ?.scrollIntoView({ block: "nearest" })
    }, [root, active, menu])
    const stored = choosing && !source ? files : []
    const found = people && mention !== undefined ? findPeople(people, mention) : []
    const items = useFoundItems(source ? undefined : reference)

    function insert(editor: Editor, block: Block) {
        insertBlock(editor, block)
        setMenu(undefined)
        if (block[2] === "pilot") open.pilot()
        if (block[2] === "drawing") open.drawing()
        if (block[2] === "upload") open.upload()
        if (block[2] === "link") setLink(editor.getAttributes("link").href ?? "")
        if (block[2] === "existing") {
            setActive(0)
            setChoosing(true)
        }
    }
    function choose(editor: Editor, person: Mentionable) {
        insertMention(editor, person)
        setMention(undefined)
        setReference(undefined)
    }
    function refer(editor: Editor, item: ItemReference) {
        insertReference(editor, item)
        setReference(undefined)
    }
    function placeStored(editor: Editor, file: StoredFile) {
        placeFile(editor, file)
        setChoosing(false)
    }
    function applyLink(editor: Editor) {
        if (link === undefined) return
        const url = link.trim()
        if (url && !safeLink(url)) {
            report("Enter an HTTP, HTTPS or mailto link.")
            return
        }
        const chain = editor.chain().focus().extendMarkRange("link")
        if (!url) chain.unsetLink().run()
        else if (editor.state.selection.empty && !editor.isActive("link"))
            chain
                .insertContent({
                    type: "text",
                    text: url,
                    marks: [{ type: "link", attrs: { href: url } }],
                })
                .run()
        else chain.setLink({ href: url }).run()
        report("")
        setLink(undefined)
    }
    function shortcut(editor: Editor, e: KeyboardEvent) {
        if (e.nativeEvent.isComposing) return
        if (
            e.key === "Escape" &&
            (menu !== undefined ||
                link !== undefined ||
                found.length ||
                items.length ||
                stored.length)
        ) {
            e.preventDefault()
            e.stopPropagation()
            setMenu(undefined)
            setMention(undefined)
            setReference(undefined)
            setChoosing(false)
            setLink(undefined)
            editor.commands.focus()
            return
        }
        const mark = !source && marked.find(([id]) => keysOf(id) === chordOf(e))
        if (mark) {
            e.preventDefault()
            e.stopPropagation()
            editor.chain().focus().toggleMark(mark[1]).run()
            return
        }
        if (e.ctrlKey || e.metaKey) {
            if (e.key === "Enter" && !inline) {
                e.preventDefault()
                e.stopPropagation()
                root.current?.closest("form")?.requestSubmit()
            } else if (!source && e.key.toLowerCase() === "k") {
                e.preventDefault()
                setLink(editor.getAttributes("link").href ?? "")
            }
            return
        }
        if (inline && e.altKey && e.shiftKey && (e.key === "ArrowUp" || e.key === "ArrowDown")) {
            e.preventDefault()
            moveBlock(editor, currentBlock(editor), e.key === "ArrowUp" ? -1 : 1)
            return
        }
        const count =
            found.length ||
            items.length ||
            stored.length ||
            (menu === undefined ? 0 : choices.length)
        if (!count) return
        if (e.key === "Enter" || (e.key === "Tab" && found.length + items.length)) {
            e.preventDefault()
            e.stopPropagation()
            if (found.length) choose(editor, found[active] ?? found[0])
            else if (items.length) refer(editor, items[active] ?? items[0])
            else if (stored.length) placeStored(editor, stored[active] ?? stored[0])
            else insert(editor, choices[active] ?? choices[0])
        }
        if (["ArrowDown", "ArrowUp"].includes(e.key)) {
            e.preventDefault()
            e.stopPropagation()
            setActive((active + (e.key === "ArrowDown" ? 1 : -1) + count) % count)
        }
    }
    return {
        menu,
        active,
        link,
        setLink,
        choices,
        stored,
        found,
        items,
        insert,
        choose,
        refer,
        placeStored,
        applyLink,
        shortcut,
        toggleMenu() {
            setActive(0)
            setMenu(menu === undefined ? "" : undefined)
        },
        onSelect(editor: Editor) {
            setChoosing(false)
            if (slash(editor) === undefined) setMenu(undefined)
            if (mentionQuery(editor) === undefined) setMention(undefined)
            if (referenceQuery(editor) === undefined) setReference(undefined)
        },
        onEdit(editor: Editor) {
            setMenu(slash(editor))
            setMention(mentionQuery(editor))
            setReference(referenceQuery(editor))
            setActive(0)
        },
        reset() {
            setMenu(undefined)
            setMention(undefined)
            setReference(undefined)
        },
    }
}
