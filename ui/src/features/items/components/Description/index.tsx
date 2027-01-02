import { Paperclip, Pencil } from "@kam/ui/icons"
import { useQueryClient } from "@tanstack/react-query"
import { useEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react"
import { authKeys } from "../../../../shared/api/hooks/auth"
import { EditableText } from "../../../../shared/editor/EditableText"
import type { Spot } from "../../../../shared/editor/EditorTools"
import { FileForm } from "../../../../shared/editor/FileForm"
import type { Mentionable } from "../../../../shared/editor/Mentions"
import { needsMarkdown } from "../../../../shared/editor/needsMarkdown"
import type { Attachment } from "../../../../shared/files/Attachments"
import { Tool } from "../../../../shared/files/Attachments/Tool"
import { readDraft } from "../../../../shared/lib/drafts"
import { saveDescription } from "./save"
import type { Draft } from "./useWriting"
import { DescriptionMenu } from "./Menu"
import { DescriptionVersions } from "./Versions"
import { Writing } from "./Writing"

type Props = {
    itemURL: string
    text: string
    canEdit: boolean
    canAttach: boolean
    revised?: boolean
    people: Mentionable[]
    files?: Attachment[]
    saved: (text: string) => void
    refresh: () => Promise<void>
    attach?: () => void
    /** Who wrote it and when, in the header in place of the word Description. */
    byline?: ReactNode
    /** Opens the versions from outside, such as the byline's count. */
    versionsOpen?: boolean
    setVersionsOpen?: (open: boolean) => void
    /** Opens in the editor, as the Add description button does. */
    writing?: boolean
}

/** Escape leaves the text, not the item around it. */
function stopEscape(event: KeyboardEvent) {
    if (event.key !== "Escape" || event.defaultPrevented) return
    event.preventDefault()
    event.stopPropagation()
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
}

/** Whether the element after `mark` sticks to the top of the pane: `mark` has scrolled out of it. */
function useStuck() {
    const mark = useRef<HTMLDivElement>(null)
    const [stuck, setStuck] = useState(false)
    useEffect(() => {
        if (!mark.current || typeof IntersectionObserver === "undefined") return
        let pane = mark.current.parentElement
        while (pane && !/auto|scroll/.test(getComputedStyle(pane).overflowY))
            pane = pane.parentElement
        // Out of sight above the pane's top: the header is stuck. Below it, the pane has not scrolled.
        const watch = new IntersectionObserver(
            ([one]) =>
                setStuck(
                    !one.isIntersecting && one.boundingClientRect.top < (one.rootBounds?.top ?? 0),
                ),
            { root: pane },
        )
        watch.observe(mark.current)
        return () => watch.disconnect()
    }, [])
    return { mark, stuck }
}

export function Description(props: Props) {
    const { itemURL, text, canEdit, canAttach, revised, people, files, saved, refresh, attach } =
        props
    const { byline } = props
    const me = useQueryClient().getQueryData<{ email: string }>(authKeys.me())?.email ?? ""
    const draftKey = me + ":" + itemURL
    const [draft, setDraft] = useState(() => {
        const kept = canEdit ? readDraft<Draft>(draftKey) : null
        return kept && kept.text !== text ? kept : undefined
    })
    // Markdown that was typed and not saved comes back for a few minutes, so closing the item does not lose it.
    const markdownDraft = draftKey + ":md"
    const [mode, setMode] = useState<"read" | "write" | "markdown">(() => {
        if (draft || (props.writing && canEdit)) return "write"
        return canEdit && readDraft(markdownDraft) ? "markdown" : "read"
    })
    const [at, setAt] = useState<Spot>()
    const [ownVersions, setOwnVersions] = useState(false)
    const versions = props.versionsOpen ?? ownVersions
    const setVersions = props.setVersionsOpen ?? setOwnVersions
    const { mark, stuck } = useStuck()
    const start = canEdit
        ? (spot?: Spot) => {
              setAt(spot)
              setMode(needsMarkdown(text) ? "markdown" : "write")
          }
        : undefined
    const shown = {
        markdown: (
            // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- keeps Escape in the editor inside from closing the panel
            <div onKeyDown={stopEscape}>
                <FileForm
                    itemURL={itemURL}
                    canAttach={canAttach}
                    available={files}
                    label="Description"
                    defaultValue={text}
                    rows={8}
                    autoFocus
                    markdown
                    people={people}
                    draft={markdownDraft}
                    submit="Save changes"
                    save={async (description, added) => {
                        // New files show up even if saving the text fails.
                        if (added.length) void refresh()
                        await saveDescription(itemURL, description, text)
                        saved(description)
                        void refresh()
                        setMode("read")
                    }}
                    cancel={() => setMode("read")}
                />
            </div>
        ),
        write: (
            <Writing
                {...props}
                at={at}
                draft={draft}
                draftKey={draftKey}
                done={() => {
                    setDraft(undefined)
                    setMode("read")
                    void refresh()
                }}
            />
        ),
        read: <Reading text={text} start={start} />,
    }
    // An empty card is only its prompt, without a byline over nothing.
    if (byline && !text.trim() && mode === "read")
        return (
            <section className="@container px-3 py-2.5">
                <Reading text={text} start={start} />
            </section>
        )
    return (
        <section className={byline ? "@container" : "@container mt-3 border-t border-line pt-3"}>
            <div ref={mark} aria-hidden />
            <div
                className={
                    byline
                        ? "flex min-h-9 items-center justify-between gap-2 rounded-t-lg border-b border-line bg-sub px-3 py-1"
                        : "sticky -top-3.5 z-10 mb-1.5 flex items-center justify-between border-b bg-bg py-1 " +
                          (stuck ? "border-line" : "border-transparent")
                }
            >
                {byline ?? <h3 className="text-md font-semibold">Description</h3>}
                <span className="flex items-center gap-1">
                    {attach && (
                        <Tool name="Add a file or link" tip="Attach" onClick={attach}>
                            <Paperclip />
                        </Tool>
                    )}
                    {byline && start && mode === "read" && (
                        <Tool name="Edit the description" tip="Edit" onClick={() => start()}>
                            <Pencil />
                        </Tool>
                    )}
                    {(text || canEdit) && mode !== "markdown" && (
                        <DescriptionMenu
                            text={text}
                            edit={start && mode === "read" ? () => start() : undefined}
                            editMarkdown={canEdit ? () => setMode("markdown") : undefined}
                            versions={revised ? () => setVersions(true) : undefined}
                        />
                    )}
                </span>
            </div>
            <div className={byline ? "px-3 py-2.5" : undefined}>{shown[mode]}</div>
            {versions && (
                <DescriptionVersions
                    itemURL={itemURL}
                    text={text}
                    canEdit={canEdit}
                    close={() => setVersions(false)}
                />
            )}
        </section>
    )
}

function Reading({ text, start }: { text: string; start?: (spot?: Spot) => void }) {
    if (text) return <EditableText text={text} edit={start} />
    if (!start) return <p className="text-ink-faint">No description</p>
    return (
        <button type="button" className="w-full text-left text-ink-faint" onClick={() => start()}>
            Add a description…
        </button>
    )
}
