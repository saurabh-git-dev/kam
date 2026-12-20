import { Button } from "@kam/ui"
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react"
import { useMutation } from "@tanstack/react-query"
import { Paperclip, X } from "@kam/ui/icons"
import type { Attachment } from "../files/Attachments"
import { keepDraft, readDraft } from "../lib/drafts"
import type { Mentionable } from "./Mentions"
import { TextEditor } from "./TextEditor"
import { PickedFile } from "./PickedFile"

/** A draft is only listed once text that shows it is saved. */
export async function uploadFile(base: string, file: File, options: Record<string, string> = {}) {
    if (file.size > 200_000_000) throw new Error(file.name + " is larger than 200 MB.")
    const query = new URLSearchParams({
        ...options,
        name: file.name,
        modified: String(file.lastModified),
    })
    const response = await fetch(base + "/attachments?" + query, { method: "POST", body: file })
    if (!response.ok)
        throw new Error(
            response.status === 413
                ? file.name + " is larger than 200 MB."
                : "Could not upload " + file.name + ". Check its name and your project access.",
        )
    return ((await response.json()) as { id: string }).id
}

const maxFiles = 20
const draftMinutes = 5
const overText = (target: EventTarget) => target instanceof Element && !!target.closest(".tiptap")
/** Text with files: new comments, comment edits and descriptions. Files are uploaded when the form is saved. */
export function FileForm({
    itemURL,
    canAttach,
    label,
    defaultValue,
    rows,
    required = false,
    autoFocus,
    hidden,
    className = "",
    people,
    existing = [],
    available,
    markdown,
    note,
    draft,
    submit,
    save,
    cancel,
}: {
    itemURL: string
    canAttach: boolean
    label: string
    defaultValue?: string
    rows: number
    /** Text is needed when there are no files either. */
    required?: boolean
    autoFocus?: boolean
    hidden?: boolean
    className?: string
    /** Who can be mentioned. Leave it out where nobody would be told. */
    people?: Mentionable[]
    /** Files that are already attached and can be taken off. */
    existing?: Attachment[]
    /** Files that can be shown in the text. */
    available?: Attachment[]
    /** Starts with the Markdown itself. */
    markdown?: boolean
    note?: ReactNode
    /** Where text that was not sent is kept in this browser for a few minutes, so that looking at another page does not lose it. */
    draft?: string
    submit: ReactNode
    save: (body: string, added: string[], removed: string[]) => Promise<void>
    cancel?: () => void
}) {
    const [files, setFiles] = useState<File[]>([])
    const [removed, setRemoved] = useState<string[]>([])
    const [drag, setDrag] = useState(false)
    const [notice, setNotice] = useState("")
    const input = useRef<HTMLInputElement>(null)
    // Files that reached kam before something failed are not sent again.
    const uploaded = useRef(new Map<File, string>())
    const [sent, setSent] = useState(0)
    const [back] = useState(() => (draft && readDraft<{ text: string }>(draft)?.text) || undefined)
    // The button stays off while there is nothing to send, instead of answering that there is nothing.
    const [text, setText] = useState(back ?? defaultValue ?? "")
    // What is in the editor and not sent yet. The time starts again when the person leaves.
    const unsent = useRef(back)
    const keep = (written?: string) => {
        unsent.current = written
        if (draft) keepDraft(draft, written ? { text: written } : undefined, draftMinutes)
    }
    useEffect(() => {
        if (!draft) return
        const leave = () =>
            unsent.current && keepDraft(draft, { text: unsent.current }, draftMinutes)
        window.addEventListener("pagehide", leave)
        return () => {
            window.removeEventListener("pagehide", leave)
            leave()
        }
    }, [draft])
    const kept = existing.filter((file) => !removed.includes(file.id))
    const post = useMutation({
        mutationFn: async (body: string) => {
            setSent(0)
            for (const [index, file] of files.entries()) {
                if (!uploaded.current.has(file))
                    uploaded.current.set(file, await uploadFile(itemURL, file, { draft: "true" }))
                setSent(index + 1)
            }
            // Saving closes this form, so the copy goes first and comes back when saving fails.
            keep()
            try {
                await save(
                    body,
                    files.map((file) => uploaded.current.get(file)!),
                    removed,
                )
            } catch (problem) {
                keep(body)
                throw problem
            }
        },
    })
    function add(batch: Iterable<File>) {
        const room = maxFiles - kept.length
        const next = [...files, ...batch]
        setNotice(next.length > room ? "You can attach up to " + maxFiles + " files here." : "")
        setFiles(next.slice(0, room))
    }
    // The editor puts files in the text itself. Elsewhere in the form they are attached below it.
    const accepts = (data: DataTransfer) =>
        canAttach && !post.isPending && data.types.includes("Files")
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- files pasted or dropped anywhere on the form
        <form
            hidden={hidden}
            className={className}
            data-dragging={drag || undefined}
            onSubmit={(event: FormEvent<HTMLFormElement>) => {
                event.preventDefault()
                if (!post.isPending)
                    post.mutate(String(new FormData(event.currentTarget).get("body")))
            }}
            onPasteCapture={(event) => {
                // Spreadsheets and documents put a picture next to their text. Only a picture on its own is a file.
                if (
                    overText(event.target) ||
                    !accepts(event.clipboardData) ||
                    event.clipboardData.types.includes("text/plain")
                )
                    return
                event.preventDefault()
                event.stopPropagation()
                add(event.clipboardData.files)
            }}
            onDragOver={(event) => {
                if (!accepts(event.dataTransfer)) return
                event.preventDefault()
                setDrag(true)
            }}
            onDragLeave={(event) => {
                if (!event.currentTarget.contains(event.relatedTarget as Node | null))
                    setDrag(false)
            }}
            onDropCapture={(event) => {
                setDrag(false)
                if (overText(event.target) || !accepts(event.dataTransfer)) return
                event.preventDefault()
                event.stopPropagation()
                add(event.dataTransfer.files)
            }}
        >
            <TextEditor
                label={label}
                name="body"
                defaultValue={back ?? defaultValue}
                onChange={(next) => {
                    setText(next)
                    if (draft && !post.isPending)
                        keep(next.trim() && next !== defaultValue ? next : undefined)
                }}
                rows={rows}
                required={required && !files.length && !kept.length}
                autoFocus={autoFocus}
                people={people}
                upload={
                    canAttach ? (file) => uploadFile(itemURL, file, { draft: "true" }) : undefined
                }
                files={available}
                markdown={markdown}
            />
            {kept.length + files.length > 0 && (
                <ul
                    className="mt-2 flex flex-wrap gap-1.5 [&_img]:size-6 [&_img]:rounded-[3px] [&_img]:object-cover [&_li]:flex [&_li]:max-w-55 [&_li]:items-center [&_li]:gap-1.5 [&_li]:rounded-md [&_li]:border [&_li]:border-line [&_li]:px-1.5 [&_li]:py-0.75 [&_li]:text-xs [&_span]:truncate"
                    aria-label="Attached files"
                >
                    {kept.map((file) => (
                        <li key={file.id} title={file.fileName}>
                            <Paperclip size={14} />
                            <span>{file.fileName}</span>
                            <button
                                type="button"
                                aria-label={"Remove " + file.fileName}
                                disabled={post.isPending}
                                onClick={() => setRemoved([...removed, file.id])}
                            >
                                <X size={13} />
                            </button>
                        </li>
                    ))}
                    {files.map((file, index) => (
                        <PickedFile
                            key={index + file.name}
                            file={file}
                            busy={post.isPending}
                            remove={() => setFiles(files.filter((one) => one !== file))}
                        />
                    ))}
                </ul>
            )}
            {removed.length > 0 && (
                <small role="status">Removed files are deleted when you save.</small>
            )}
            {notice && <small role="status">{notice}</small>}
            {note}
            {post.error && <p role="alert">{post.error.message}</p>}
            <div className="mt-2 flex items-center justify-between gap-2">
                <span className="flex items-center gap-2">
                    {canAttach && (
                        <>
                            <Button
                                type="button"
                                variant="ghost"
                                size="icon-sm"
                                title="Attach files below the text"
                                aria-label={"Attach files to " + label.toLowerCase()}
                                disabled={post.isPending}
                                onClick={() => input.current?.click()}
                            >
                                <Paperclip size={15} />
                            </Button>
                            <input
                                ref={input}
                                type="file"
                                hidden
                                multiple
                                aria-label={"Files for " + label.toLowerCase()}
                                onChange={(event) => {
                                    add(event.target.files ?? [])
                                    event.target.value = ""
                                }}
                            />
                        </>
                    )}
                    <small className="text-muted" role="status">
                        {post.isPending && sent < files.length ? (
                            "Uploading " + (sent + 1) + " of " + files.length + "…"
                        ) : back ? (
                            "Your text from before, not sent yet"
                        ) : (
                            <span className="max-md:hidden">Ctrl + Enter</span>
                        )}
                    </small>
                </span>
                <span className="flex gap-2">
                    {cancel && (
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={post.isPending}
                            onClick={() => (keep(), cancel())}
                        >
                            Cancel
                        </Button>
                    )}
                    <Button
                        type="submit"
                        disabled={
                            post.isPending ||
                            (required && !files.length && !kept.length && !text.trim())
                        }
                        size="sm"
                    >
                        {submit}
                    </Button>
                </span>
            </div>
        </form>
    )
}

/** Text that kam wrote for a comment with only files. It is written again when the files change. */
export const withoutFilesText = (body: string) => (/^Attached \d+ files?\.$/.test(body) ? "" : body)
