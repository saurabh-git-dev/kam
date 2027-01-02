import { useLayoutEffect, useRef, useState } from "react"
import { useEditor, type Editor } from "@tiptap/react"
import { enterOnEmptyLine, signOnLine } from "../lines"
import { extensions, markdown } from "../editorMarkdown"
import { parseMarkdown } from "../reading"
import { exactly, formatted } from "../looseMarkdown"
import { uploading } from "../../files/TextFiles"
import { sharedExtensions } from "../together/sharedText"
import type { LiveDraft } from "../together/liveDraft"
import { paste } from "./pasting"

/** The Tiptap editor of a text, what it saves as Markdown, and the question whether to format what looks like it. */
export function useTextEditorContent({
    label,
    people,
    inline,
    live,
    defaultValue,
    autoFocus,
    source,
    onChange,
    place,
    onSelect,
    onEdit,
}: {
    label: string
    people: boolean
    inline: boolean
    live?: LiveDraft
    defaultValue: string
    /** A number is where the cursor starts; true puts it at the end. */
    autoFocus: boolean | number
    source: boolean
    onChange?: (text: string, busy: boolean) => void
    /** Stores files dropped or pasted into the text. Missing where text has no place to keep files. */
    place?: (editor: Editor | null, files: Iterable<File>, at?: number) => void
    onSelect: (editor: Editor) => void
    onEdit: (editor: Editor) => void
}) {
    const [together] = useState(() => live && sharedExtensions(live, extensions))
    const [initial] = useState(() => together?.content ?? parseMarkdown(defaultValue))
    const [value, setValue] = useState(defaultValue)
    // Outside pages, text that only looks like Markdown is kept as it is or formatted: the person decides.
    const [asking, setAsking] = useState(false)
    const [keptAtStart] = useState(() => !!formatted(initial))
    const kept = useRef<boolean | undefined>(keptAtStart)
    const plainPaste = useRef(false)
    const changed = useRef(onChange)
    useLayoutEffect(() => {
        changed.current = onChange
    })
    // Opening text can tidy it. Only what someone then changes counts as a change.
    const opened = useRef<string>(undefined)

    function write(e: Editor) {
        if (e.isEmpty) return ""
        if (inline) return markdown.serialize(e.getJSON()).trimEnd()
        const json = e.getJSON()
        const better = kept.current ? undefined : formatted(json)
        setAsking(!!better)
        return exactly(better ?? json)
    }
    function store(e: Editor) {
        const text = write(e)
        opened.current ??=
            live || !defaultValue ? "" : inline ? markdown.serialize(initial) : exactly(initial)
        const next = !live && text.trim() === opened.current.trim() ? defaultValue : text
        setValue(next)
        changed.current?.(next, uploading(e))
    }
    const editor: Editor | null = useEditor({
        extensions: together?.extensions ?? extensions,
        content: initial,
        autofocus:
            autoFocus !== false && !source && !inline
                ? typeof autoFocus === "number"
                    ? autoFocus
                    : "end"
                : false,
        editorProps: {
            attributes: {
                class: "kam-prose",
                role: "textbox",
                "aria-label": label,
                "aria-multiline": "true",
                "data-placeholder": people
                    ? "Type @ to mention someone, # for a work item, / for blocks…"
                    : "Type # for a work item, / for blocks…",
            },
            handleTextInput: (view, _from, _to, text) => signOnLine(view, text),
            handleKeyDown(view, event) {
                plainPaste.current =
                    event.shiftKey &&
                    (event.ctrlKey || event.metaKey) &&
                    event.key.toLowerCase() === "v"
                return enterOnEmptyLine(view, event)
            },
            handleDrop(view, event, _, moved): boolean {
                if (moved || !place || !event.dataTransfer?.files.length) return false
                event.preventDefault()
                place(
                    editor,
                    event.dataTransfer.files,
                    view.posAtCoords({ left: event.clientX, top: event.clientY })?.pos,
                )
                return true
            },
            handlePaste: (view, event) =>
                paste(view, event, {
                    editor,
                    inline,
                    place: place && ((files) => place(editor, files)),
                    plain: plainPaste,
                    kept,
                }),
        },
        onSelectionUpdate: ({ editor: e }) => onSelect(e),
        onUpdate: ({ editor: e }) => {
            store(e)
            onEdit(e)
        },
    })
    return {
        editor,
        value,
        setValue,
        asking,
        format() {
            const next = editor && formatted(editor.getJSON())
            if (next) editor.chain().setContent(next).focus("end").run()
        },
        /** Keeps the text as typed: saving no longer offers to format it. */
        keepText() {
            if (!editor) return
            kept.current = true
            setAsking(false)
            store(editor)
            editor.commands.focus()
        },
        reset() {
            setValue(defaultValue)
            kept.current = keptAtStart
            setAsking(false)
            editor?.commands.setContent(parseMarkdown(defaultValue), { emitUpdate: false })
        },
    }
}
