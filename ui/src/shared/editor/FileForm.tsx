import { Button, Spinner } from "@kam/ui"
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react"
import { useMutation } from "@tanstack/react-query"
import { Paperclip, X } from "@kam/ui/icons"
import type { Attachment } from "../files/Attachments"
import type { Written } from "../lib/outbox"
import type { Mentionable } from "./Mentions"
import { TextEditor } from "./LazyTextEditor"
import { PickedFile, PickedFiles } from "./PickedFile"
import { uploadFile } from "./uploadFile"
import { mayHandOver, saveWithFiles } from "./unavailableFiles"
import { useFormText } from "./useFormText"
import { usePastedImages } from "./usePastedImages"

const maxFiles = 20
const overText = (target: EventTarget) => target instanceof Element && !!target.closest(".tiptap")
type Saving =
    | {
          /** Files are uploaded first, and the form waits for this to end. */
          save: (body: string, added: string[], removed: string[]) => Promise<void>
          handOver?: undefined
      }
    | {
          /** Takes the text and its files as they are, to send them after the form is empty again. */
          handOver: (written: Written) => Promise<void>
          save?: undefined
      }

/** Text with files: new comments, comment edits and descriptions. */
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
    more,
    submit,
    save,
    handOver,
    cancel,
}: Saving & {
    itemURL: string
    canAttach: boolean
    label: string
    defaultValue?: string
    rows: number
    required?: boolean
    autoFocus?: boolean
    hidden?: boolean
    className?: string
    /** Who can be mentioned. Leave it out where nobody would be told. */
    people?: Mentionable[]
    existing?: Attachment[]
    available?: Attachment[]
    markdown?: boolean
    note?: ReactNode
    /** Where text that was not sent is kept in this browser for a few minutes, so that looking at another page does not lose it. */
    draft?: string
    /** Text and files to add to what the form holds, once for each object given. */
    more?: Written
    submit: ReactNode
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
    // The button stays off while there is nothing to send, instead of answering that there is nothing.
    const { text, setText, opened, restored, keep, append } = useFormText(draft, defaultValue)
    const images = usePastedImages()
    const kept = existing.filter((file) => !removed.includes(file.id))
    const [added, setAdded] = useState<Written>()
    if (more && more !== added) {
        setAdded(more)
        append(more.body)
        add(more.files)
    }
    useEffect(() => {
        if (!added) return
        images.add(added.images)
        keep(text)
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [added])
    const post = useMutation({
        networkMode: "always",
        mutationFn: async (body: string) => {
            if (handOver) return hand(body)
            if (!(await saveWithFiles(body, { item: itemURL.split("/").at(-1) }))) return
            setSent(0)
            for (const [index, file] of files.entries()) {
                if (!uploaded.current.has(file))
                    uploaded.current.set(file, await uploadFile(itemURL, file, { draft: "true" }))
                setSent(index + 1)
            }
            // Saving closes this form once what it changed is read again; the text stays still until then. The copy
            // goes first and comes back when saving fails.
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
    async function hand(body: string) {
        const own = images.shownIn(body)
        if (!(await mayHandOver(body, { item: itemURL.split("/").at(-1) }, own.length))) return
        keep()
        await handOver!({ body, files, images: own })
    }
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
            <div inert={post.isPending} className="inert:opacity-60">
                <TextEditor
                    key={opened.turn}
                    label={label}
                    name="body"
                    defaultValue={opened.text}
                    onChange={(next) => {
                        setText(next)
                        if (draft && !post.isPending)
                            keep(next.trim() && next !== defaultValue ? next : undefined)
                    }}
                    rows={rows}
                    required={required && !files.length && !kept.length}
                    autoFocus={autoFocus || opened.turn > 0}
                    people={people}
                    upload={canAttach ? images.upload : undefined}
                    files={available}
                    markdown={markdown}
                />
            </div>
            {kept.length + files.length > 0 && (
                <PickedFiles>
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
                </PickedFiles>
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
                    <small className="text-ink-faint" role="status">
                        {save && post.isPending && sent < files.length ? (
                            "Uploading " + (sent + 1) + " of " + files.length + "…"
                        ) : restored ? (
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
                        aria-busy={post.isPending}
                    >
                        {post.isPending && <Spinner className="size-3.5" />}
                        {submit}
                    </Button>
                </span>
            </div>
        </form>
    )
}
