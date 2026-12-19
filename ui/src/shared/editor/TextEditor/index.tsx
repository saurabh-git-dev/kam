import { useEffect, useRef, useState, type CSSProperties, type ReactNode } from "react"
import { EditorContent, type Editor } from "@tiptap/react"
import type { Mentionable } from "../Mentions"
import { BlockHandle, type Spot } from "../EditorTools"
import { Markdown } from "../Markdown"
import { SizeGrip, useEditorSize } from "../EditorSize"
import { drawingStore } from "../blocks/Drawing"
import { ImageEditor } from "../ImageEditor"
import type { LiveDraft } from "../together/liveDraft"
import { needsMarkdown } from "./blockList"
import { LinkForm, MarkdownAsk, SourceBar, TableTools } from "./EditorBars"
import { EditorLists } from "./EditorLists"
import { FormatBar } from "./FormatBar"
import { FormatButtons } from "./FormatButtons"
import { InlineTools } from "./InlineTools"
import { useTextEditorContent } from "./useTextEditorContent"
import { useTextEditorFiles } from "./useTextEditorFiles"
import { useTextEditorFocus } from "./useTextEditorFocus"
import { useTextEditorForm } from "./useTextEditorForm"
import { useTextEditorMenus } from "./useTextEditorMenus"
import { box, inlineBox } from "./chrome"

export { needsMarkdown }

export function TextEditor({
    label,
    name,
    defaultValue = "",
    required = false,
    rows = 6,
    autoFocus = false,
    people,
    upload,
    files = [],
    inline = false,
    live,
    comment,
    assist,
    markdown: startSource = false,
    at,
    onChange,
    limit = 10_000,
}: {
    label: string
    name: string
    defaultValue?: string
    required?: boolean
    rows?: number
    autoFocus?: boolean
    /** Who can be mentioned with @. Leave it out where nobody would be told. */
    people?: Mentionable[]
    /** Stores a file and returns its ID. `replaces` is the file it is a new version of. Leave it out where text has no place to keep files. */
    upload?: (file: File, replaces?: string) => Promise<string>
    /** Files that are already stored here and can be shown in the text too. */
    files?: { id: string; fileName: string }[]
    /** Looks like the page it is on. Tools show next to selected text and beside each block. */
    inline?: boolean
    /** The text belongs to several people who write in it at the same time. `defaultValue` is not used then. */
    live?: LiveDraft
    /** Starts a comment on selected text. Only for text that has comments beside it. */
    comment?: (range: Range) => void
    /** A window where Pilot writes at the cursor or changes the selected text. Leave it out where there is no Pilot. */
    assist?: (editor: Editor, close: () => void) => ReactNode
    /** Starts with the Markdown itself. */
    markdown?: boolean
    /** Where to start typing. */
    at?: Spot
    /** `busy` is true while a file in the text is still being uploaded. */
    onChange?: (text: string, busy: boolean) => void
    /** The most characters of Markdown the text may have. */
    limit?: number
}) {
    const root = useRef<HTMLDivElement>(null)
    const picker = useRef<HTMLInputElement>(null)
    const [source] = useState(!inline && (startSource || needsMarkdown(defaultValue)))
    const [preview, setPreview] = useState(false)
    const [notice, setNotice] = useState("")
    const [assisting, setAssisting] = useState(false)
    const [, refresh] = useState(0)
    const size = useEditorSize(root)
    const files$ = useTextEditorFiles(upload, setNotice)
    const menus = useTextEditorMenus({
        root,
        inline,
        source,
        people,
        files,
        upload: !!upload,
        pilot: !!assist,
        report: setNotice,
        open: {
            // The editor takes the focus in the next frame, and would take it from the window.
            pilot: () => requestAnimationFrame(() => setAssisting(true)),
            drawing: () => files$.draw(),
            upload: () => picker.current?.click(),
        },
    })
    const content = useTextEditorContent({
        label,
        people: !!people,
        inline,
        live,
        defaultValue,
        autoFocus,
        source,
        onChange,
        place: upload ? files$.place : undefined,
        onSelect(e) {
            menus.onSelect(e)
            refresh((n) => n + 1)
        },
        onEdit(e) {
            setNotice("")
            menus.onEdit(e)
        },
    })
    const { editor, value } = content
    const { selecting, startSelecting } = useTextEditorFocus(editor, {
        inline,
        at,
        autoFocus,
        live: !!live,
    })
    useTextEditorForm(root, editor, {
        value,
        required,
        limit,
        reset() {
            content.reset()
            menus.reset()
            setNotice("")
        },
        report: setNotice,
    })
    const { draw, editPicture } = files$
    useEffect(() => {
        if (editor) Object.assign(drawingStore(editor), { draw, editImage: editPicture })
    }, [editor, draw, editPicture])
    if (!editor) return null

    const editLink = () => menus.setLink(editor.getAttributes("link").href ?? "")
    const formats = (
        <FormatButtons
            editor={editor}
            insert={(block) => menus.insert(editor, block)}
            editLink={editLink}
        />
    )
    const linkForm = menus.link !== undefined && (
        <LinkForm link={menus.link} setLink={menus.setLink} apply={() => menus.applyLink(editor)} />
    )
    const { board, image } = files$
    // Beside the editor, so its shortcuts do not reach the drawing.
    return (
        <>
            <div
                className={inline ? inlineBox : box}
                ref={root}
                onKeyDownCapture={(e) => menus.shortcut(editor, e)}
                data-sized={size.height ? "" : undefined}
                style={
                    {
                        "--editor-height": rows * 1.65 + "em",
                        "--editor-size": size.height ? size.height + "px" : undefined,
                    } as CSSProperties
                }
            >
                <input type="hidden" name={name} value={value} />
                {source && (
                    <SourceBar
                        label={label}
                        value={value}
                        preview={preview}
                        setPreview={setPreview}
                    />
                )}
                {!source && !inline && (
                    <FormatBar
                        editor={editor}
                        label={label}
                        value={value}
                        formats={formats}
                        mentions={!!people}
                        pickFile={upload && (() => picker.current?.click())}
                        blocksOpen={menus.menu !== undefined}
                        toggleBlocks={menus.toggleMenu}
                        bigger={!!size.height}
                        resize={size.toggle}
                    />
                )}
                {!inline && linkForm}
                {!source && !inline && editor.isActive("table") && <TableTools editor={editor} />}
                {inline && !selecting && !assisting && (
                    <InlineTools
                        editor={editor}
                        label={label}
                        formats={formats}
                        linkForm={linkForm || null}
                        improve={assist && (() => setAssisting(true))}
                        comment={comment}
                    />
                )}
                {inline && <BlockHandle editor={editor} root={root} />}
                <EditorLists editor={editor} menus={menus} inline={inline} source={source} />
                {upload && (
                    <input
                        ref={picker}
                        type="file"
                        hidden
                        multiple
                        aria-label={"Files in " + label.toLowerCase()}
                        onChange={(event) => {
                            files$.place(editor, Array.from(event.target.files ?? []))
                            event.target.value = ""
                        }}
                    />
                )}
                <div hidden={source} onPointerDown={inline ? startSelecting : undefined}>
                    <EditorContent editor={editor} />
                </div>
                {source &&
                    (preview ? (
                        <div className="p-3">
                            <Markdown text={value} />
                        </div>
                    ) : (
                        <textarea
                            aria-label={label}
                            autoFocus
                            value={value}
                            rows={rows}
                            maxLength={limit}
                            onChange={(e) => {
                                content.setValue(e.target.value)
                                onChange?.(e.target.value, false)
                                setNotice("")
                            }}
                        />
                    ))}
                {content.asking && <MarkdownAsk format={content.format} keep={content.keepText} />}
                {!inline && <SizeGrip size={size} label={label} />}
                {(notice || value.length > limit * 0.95) && (
                    <small role="status" className="block px-2">
                        {notice || value.length + " / " + limit}
                    </small>
                )}
            </div>
            {assisting &&
                assist?.(editor, () => {
                    setAssisting(false)
                    if (!editor.isDestroyed) editor.view.focus()
                })}
            {board && (
                <board.Board
                    file={board.file}
                    save={(picture) => files$.keepDrawing(editor, picture)}
                    close={() => {
                        files$.closeDrawing()
                        editor.view.focus()
                    }}
                />
            )}
            {image && (
                <ImageEditor
                    {...image}
                    save={(edited) => files$.keepPicture(editor, edited)}
                    close={() => {
                        files$.closePicture()
                        editor.view.focus()
                    }}
                />
            )}
        </>
    )
}
