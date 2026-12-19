import { useEffect, useLayoutEffect, useRef, useState, type RefObject } from "react"
import { NodeSelection } from "@tiptap/pm/state"
import type { Editor } from "@tiptap/react"
import {
    ArrowDown,
    ArrowUp,
    CopyPlus,
    GripVertical,
    Heading1,
    Heading2,
    Heading3,
    Info,
    List,
    ListOrdered,
    Plus,
    Quote,
    SquareCheck,
    SquareCode,
    Trash2,
    Type,
} from "@kam/ui/icons"
import { menuItem } from "./TextEditor/chrome"

/** Where a click landed in text that is shown, to continue there in the editor. */
export type Spot = { block: number; left: number; down: number }

export { TextBar } from "./SelectionBar"

const kinds = [
    ["Text", Type, "paragraph"],
    ["Heading 1", Heading1, 1],
    ["Heading 2", Heading2, 2],
    ["Heading 3", Heading3, 3],
    ["Bullet list", List, "bulletList"],
    ["Numbered list", ListOrdered, "orderedList"],
    ["Checklist", SquareCheck, "taskList"],
    ["Quote", Quote, "blockquote"],
    ["Highlighted note", Info, "callout"],
    ["Code block", SquareCode, "codeBlock"],
] as const
const isWrap = (name: string) => name === "blockquote" || name === "callout"
const isItem = (name: string) => name === "listItem" || name === "taskItem"

function blockAt(editor: Editor, element: Element) {
    let found: number | undefined
    editor.state.doc.descendants((_, pos) => {
        if (found === undefined && editor.view.nodeDOM(pos) === element) found = pos
        return found === undefined
    })
    return found
}
/** Moves a block past its neighbour in the same list or page. */
export function moveBlock(editor: Editor, pos: number, step: 1 | -1) {
    const { doc, tr } = editor.state
    const node = doc.nodeAt(pos)
    const $pos = doc.resolve(pos)
    const other = $pos.parent.maybeChild($pos.index() + step)
    if (!node || !other) return
    const to = step < 0 ? pos - other.nodeSize : pos + other.nodeSize
    tr.delete(pos, pos + node.nodeSize).insert(to, node)
    tr.setSelection(NodeSelection.create(tr.doc, to)).scrollIntoView()
    editor.view.dispatch(tr)
}
/** The block or list item that holds the cursor. */
export function currentBlock(editor: Editor) {
    const { $from } = editor.state.selection
    for (let depth = $from.depth; depth > 0; depth--)
        if (isItem($from.node(depth).type.name)) return $from.before(depth)
    return $from.depth ? $from.before(1) : $from.pos
}

/** A handle beside the block under the pointer: drag it to move the block, or click it for a menu. */
export function BlockHandle({
    editor,
    root,
}: {
    editor: Editor
    root: RefObject<HTMLDivElement | null>
}) {
    const [block, setBlock] = useState<{ element: HTMLElement; top: number; left: number } | null>(
        null,
    )
    const [open, setOpen] = useState(false)
    const menu = useRef<HTMLDivElement>(null)
    const handle = useRef<HTMLButtonElement>(null)
    const [dragging, setDragging] = useState(false)
    // While its menu is open or its block is on the move, the handle stays where it is.
    const busy = useRef(false)
    useLayoutEffect(() => void (busy.current = open || dragging))
    useEffect(() => {
        const area = root.current
        if (!area) return
        const text = editor.view.dom
        /** The list item or block at the height of the pointer. */
        function under(event: MouseEvent, items: boolean) {
            const box = text.getBoundingClientRect()
            const x = Math.max(box.left + 40, Math.min(event.clientX, box.right - 4))
            const hit = document.elementFromPoint(x, event.clientY)
            if (!hit || !text.contains(hit) || hit === text) return
            const item = items && hit.closest<HTMLElement>("li")
            if (item && text.contains(item)) return item
            let element = hit as HTMLElement
            while (element.parentElement !== text) element = element.parentElement!
            return element
        }
        // The editor picks a side by how far right the pointer is. People aim at the upper or lower half of a block.
        function aim(event: DragEvent) {
            if (!busy.current || !event.isTrusted) return
            const { selection } = editor.state
            const item = selection instanceof NodeSelection && isItem(selection.node.type.name)
            const element = under(event, item)
            if (!element) return
            event.preventDefault()
            event.stopPropagation()
            const rect = element.getBoundingClientRect()
            const before = event.clientY < rect.top + rect.height / 2
            element.dispatchEvent(
                new DragEvent(event.type, {
                    bubbles: true,
                    cancelable: true,
                    dataTransfer: event.dataTransfer,
                    clientX: before ? rect.left + 1 : rect.right - 1,
                    clientY: before ? rect.top + 3 : rect.bottom - 3,
                }),
            )
        }
        function move(event: PointerEvent) {
            if (busy.current || event.buttons || event.pointerType === "touch") return
            const element = under(event, true)
            if (!element) return
            const rect = element.getBoundingClientRect()
            const left =
                element.tagName === "LI"
                    ? element.parentElement!.getBoundingClientRect().left
                    : rect.left
            const origin = area!.getBoundingClientRect()
            const line = parseFloat(getComputedStyle(element).lineHeight) || 24
            const inset = element.matches("p, li, h1, h2, h3, h4, h5, h6") ? (line - 22) / 2 : 4
            setBlock({ element, top: rect.top - origin.top + inset, left: left - origin.left - 22 })
        }
        const hide = () => {
            if (!busy.current) setBlock(null)
        }
        area.addEventListener("pointermove", move)
        area.addEventListener("dragover", aim, true)
        area.addEventListener("drop", aim, true)
        area.addEventListener("pointerleave", hide)
        editor.on("update", hide)
        return () => {
            area.removeEventListener("pointermove", move)
            area.removeEventListener("dragover", aim, true)
            area.removeEventListener("drop", aim, true)
            area.removeEventListener("pointerleave", hide)
            editor.off("update", hide)
        }
    }, [editor, root])
    useLayoutEffect(() => {
        const node = menu.current
        if (!open || !node || !handle.current) return
        const at = handle.current.getBoundingClientRect()
        node.showPopover()
        node.style.left =
            Math.min(at.left, document.documentElement.clientWidth - node.offsetWidth - 8) + "px"
        node.style.top =
            Math.max(8, Math.min(at.bottom + 4, innerHeight - node.offsetHeight - 8)) + "px"
        node.querySelector("button")?.focus()
        const away = (event: PointerEvent) => {
            const target = event.target as globalThis.Node
            if (!node.contains(target) && !handle.current?.contains(target)) setOpen(false)
        }
        addEventListener("pointerdown", away, true)
        return () => removeEventListener("pointerdown", away, true)
    }, [open])
    if (!block?.element.isConnected) return null
    const pos = blockAt(editor, block.element)
    const node = pos === undefined ? null : editor.state.doc.nodeAt(pos)
    if (pos === undefined || !node) return null
    const writable = node.isTextblock || isItem(node.type.name) || isWrap(node.type.name)
    const $pos = editor.state.doc.resolve(pos)
    function run(change: () => void) {
        setOpen(false)
        setBlock(null)
        change()
        editor.commands.focus()
    }
    function turn(kind: (typeof kinds)[number][2]) {
        // A list item holds its own line first, and then the items below it, which stay as they are.
        const inner = node!.isTextblock ? pos! + 1 : pos! + 2
        const size = node!.isTextblock
            ? node!.content.size
            : isWrap(node!.type.name)
              ? node!.content.size - 2
              : node!.firstChild!.content.size
        const chain = editor
            .chain()
            .setTextSelection({ from: inner, to: inner + size })
            .clearNodes()
        if (typeof kind === "number") chain.setHeading({ level: kind })
        else if (kind === "bulletList") chain.toggleBulletList()
        else if (kind === "orderedList") chain.toggleOrderedList()
        else if (kind === "taskList") chain.toggleTaskList()
        else if (kind === "blockquote") chain.setBlockquote()
        else if (kind === "callout") chain.wrapIn("callout")
        else if (kind === "codeBlock") chain.setCodeBlock()
        chain.run()
        editor.commands.setTextSelection(editor.state.selection.to)
    }
    function addBelow() {
        const item = isItem(node!.type.name)
        const paragraph = editor.schema.nodes.paragraph.create()
        const after = pos! + node!.nodeSize
        editor.view.dispatch(
            editor.state.tr.insert(after, item ? node!.type.create(null, paragraph) : paragraph),
        )
        editor.commands.setTextSelection(after + (item ? 2 : 1))
    }
    function duplicate() {
        editor.view.dispatch(
            editor.state.tr.insert(pos! + node!.nodeSize, node!.copy(node!.content)),
        )
    }
    function remove() {
        // A list without items is not allowed, so its last item takes the list along.
        let from = pos!
        let to = pos! + node!.nodeSize
        for (let depth = $pos.depth; depth > 0 && $pos.node(depth).childCount === 1; depth--) {
            from = $pos.before(depth)
            to = $pos.after(depth)
        }
        editor.view.dispatch(editor.state.tr.delete(from, to))
    }
    const actions = [
        ["Add below", Plus, true, addBelow],
        ["Duplicate", CopyPlus, true, duplicate],
        ["Move up", ArrowUp, $pos.index() > 0, () => moveBlock(editor, pos, -1)],
        [
            "Move down",
            ArrowDown,
            $pos.index() < $pos.parent.childCount - 1,
            () => moveBlock(editor, pos, 1),
        ],
        ["Delete", Trash2, true, remove],
    ] as const
    return (
        <>
            <button
                ref={handle}
                type="button"
                draggable
                className="absolute z-2 grid h-5.5 w-4.5 cursor-grab place-content-center rounded-sm text-muted-foreground hover:bg-soft hover:text-foreground aria-expanded:bg-soft aria-expanded:text-foreground"
                style={{ top: block.top, left: block.left }}
                aria-label="Block options"
                aria-expanded={open}
                title="Drag to move, click for options"
                onClick={() => setOpen(!open)}
                onDragStart={(event) => {
                    setOpen(false)
                    const { view } = editor
                    view.dispatch(
                        view.state.tr.setSelection(NodeSelection.create(view.state.doc, pos)),
                    )
                    const slice = view.state.selection.content()
                    const copy = view.serializeForClipboard(slice)
                    event.dataTransfer.clearData()
                    event.dataTransfer.setData("text/html", copy.dom.innerHTML)
                    event.dataTransfer.setData("text/plain", copy.text)
                    event.dataTransfer.effectAllowed = "copyMove"
                    event.dataTransfer.setDragImage(block.element, 0, 0)
                    view.dragging = { slice, move: true } // oxlint-disable-line react/immutability -- ProseMirror's own drag state
                    busy.current = true
                    setDragging(true)
                    view.focus()
                }}
                onDragEnd={() => {
                    editor.view.dragging = null // oxlint-disable-line react/immutability -- ProseMirror's own drag state
                    setDragging(false)
                    setBlock(null)
                }}
            >
                <GripVertical size={14} />
            </button>
            {open && (
                <div
                    ref={menu}
                    popover="manual"
                    className="fixed inset-auto m-0 max-h-[80dvh] w-45 max-w-[calc(100vw-12px)] overflow-y-auto rounded-[8px] border border-line bg-popover p-1 text-foreground shadow-[0_8px_24px_#0003]"
                    role="menu"
                    tabIndex={-1}
                    aria-label="Block options"
                    onKeyDown={(event) => {
                        const step =
                            event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0
                        if (event.key !== "Escape" && !step) return
                        event.preventDefault()
                        event.stopPropagation()
                        if (!step) return run(() => {})
                        const all = [
                            ...event.currentTarget.querySelectorAll<HTMLButtonElement>(
                                "button:not(:disabled)",
                            ),
                        ]
                        const at = all.indexOf(document.activeElement as HTMLButtonElement)
                        all[(at + step + all.length) % all.length]?.focus()
                    }}
                >
                    {actions.map(([title, Icon, can, act]) => (
                        <button
                            type="button"
                            role="menuitem"
                            className={menuItem}
                            key={title}
                            disabled={!can}
                            onClick={() => run(act)}
                        >
                            <Icon size={14} /> {title}
                        </button>
                    ))}
                    {writable && (
                        <small className="mx-2 mt-1 mb-0.5 block truncate text-[11px] text-muted-foreground">
                            Turn into
                        </small>
                    )}
                    {writable &&
                        kinds.map(([title, Icon, kind]) => (
                            <button
                                type="button"
                                role="menuitem"
                                className={menuItem}
                                key={title}
                                onClick={() => run(() => turn(kind))}
                            >
                                <Icon size={14} /> {title}
                            </button>
                        ))}
                </div>
            )}
        </>
    )
}
