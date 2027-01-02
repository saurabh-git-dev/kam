import { cn } from "@kam/ui"
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from "react"
import { useMutation } from "@tanstack/react-query"
import type { Attachment } from "../files/Attachments"
import type { Written } from "../lib/outbox"
import type { Mentionable } from "./Mentions"
import { TextEditor } from "./LazyTextEditor"
import { CancelButton, FilePicker, FormRow, SendButton } from "./FormButtons"
import { FormFiles } from "./PickedFile"
import { uploadFile } from "./uploadFile"
import { mayHandOver, saveWithFiles } from "./unavailableFiles"
import { useFormText } from "./useFormText"
import { usePastedImages } from "./usePastedImages"
import { useDroppedFiles } from "./useDroppedFiles"
import {
    ExpandedBody,
    ExpandedDialog,
    ExpandedFooter,
    ExpandedHeader,
    useExpanded,
    type Expandable,
} from "./ExpandedForm"

const maxFiles = 20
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
    draftFields,
    more,
    submit,
    sendIcon,
    top,
    escape,
    expandable,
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
    /** What the draft remembers besides the text, such as the comment a reply answers. */
    draftFields?: Record<string, unknown>
    /** Text and files to add to what the form holds, once for each object given. */
    more?: Written
    submit: ReactNode
    /** The icon of a comment box's button that sends, instead of kam's paper plane. */
    sendIcon?: ReactNode
    /** What shows at the top of a comment box, over its text, such as whom it answers. */
    top?: ReactNode
    /** What Esc does in the form, when no menu in it takes the key first. */
    escape?: () => void
    /** The comment box can be made large, in a window that says this at its top. */
    expandable?: Expandable
    cancel?: () => void
}) {
    const [files, setFiles] = useState<File[]>([])
    const [removed, setRemoved] = useState<string[]>([])
    const [notice, setNotice] = useState("")
    const input = useRef<HTMLInputElement>(null)
    // Files that reached kam before something failed are not sent again.
    const uploaded = useRef(new Map<File, string>())
    const [sent, setSent] = useState(0)
    // The button stays off while there is nothing to send, instead of answering that there is nothing.
    const form = useRef<HTMLFormElement>(null)
    const { text, setText, opened, restored, keep, append, reopen } = useFormText(
        draft,
        defaultValue,
        draftFields,
    )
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
    const dropped = useDroppedFiles(accepts, add)
    const wide = useExpanded(form, opened.turn, reopen, !!expandable && !markdown, escape)
    const empty = post.isPending || (required && !files.length && !kept.length && !text.trim())
    const stop = () => (keep(), cancel!())
    const status =
        save && post.isPending && sent < files.length
            ? "Uploading " + (sent + 1) + " of " + files.length + "…"
            : restored && "Your text from before, not sent yet"
    const picker = (button: boolean) => (
        <FilePicker input={input} label={label} busy={post.isPending} button={button} add={add} />
    )
    const send = (
        <SendButton
            label={typeof submit === "string" ? submit : label}
            icon={sendIcon}
            busy={post.isPending}
            disabled={empty}
        />
    )
    const editor = (
        <div
            inert={post.isPending}
            className={cn("inert:opacity-60", wide.expanded && "flex min-h-0 flex-1 flex-col")}
        >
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
                autoFocus={wide.caret ?? (autoFocus || opened.turn > 0)}
                people={people}
                upload={canAttach ? images.upload : undefined}
                files={available}
                markdown={markdown}
                top={wide.expanded ? undefined : top}
                tools={
                    markdown
                        ? undefined
                        : {
                              attach: canAttach ? () => input.current?.click() : undefined,
                              expand: expandable && !wide.expanded ? wide.toggle : undefined,
                          }
                }
                corner={
                    markdown || wide.expanded ? undefined : (
                        <>
                            {cancel && <CancelButton busy={post.isPending} cancel={stop} />}
                            {send}
                        </>
                    )
                }
            />
        </div>
    )
    const notes = (
        <>
            <FormFiles
                kept={kept}
                files={files}
                busy={post.isPending}
                removeKept={(id) => setRemoved([...removed, id])}
                remove={(file) => setFiles(files.filter((one) => one !== file))}
            />
            {removed.length > 0 && (
                <small role="status">Removed files are deleted when you save.</small>
            )}
            {notice && <small role="status">{notice}</small>}
            {note}
            {post.error && <p role="alert">{post.error.message}</p>}
            {status && !markdown && (
                <small className="mt-1 block text-ink-faint" role="status">
                    {status}
                </small>
            )}
        </>
    )
    const shown = wide.expanded ? (
        <>
            <ExpandedHeader {...expandable!} />
            <ExpandedBody>{editor}</ExpandedBody>
            <ExpandedFooter files={notes} collapse={wide.toggle} send={send} />
        </>
    ) : (
        <>
            {editor}
            {notes}
            {markdown && (
                <FormRow
                    picker={canAttach && picker(true)}
                    status={status}
                    busy={post.isPending}
                    disabled={empty}
                    cancel={cancel && stop}
                    submit={submit}
                />
            )}
        </>
    )
    const whole = (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- files pasted or dropped anywhere on the form
        <form
            ref={form}
            hidden={hidden}
            className={wide.expanded ? "flex min-h-0 flex-1 flex-col" : className}
            data-slot={wide.expanded ? "expanded-form" : undefined}
            {...dropped}
            onKeyDown={wide.onKeyDown}
            onSubmit={(event: FormEvent<HTMLFormElement>) => {
                event.preventDefault()
                if (!post.isPending)
                    post.mutate(String(new FormData(event.currentTarget).get("body")))
            }}
        >
            {shown}
            {canAttach && !markdown && picker(false)}
        </form>
    )
    return wide.expanded ? <ExpandedDialog collapse={wide.toggle}>{whole}</ExpandedDialog> : whole
}
