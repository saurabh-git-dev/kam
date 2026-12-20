import { DropdownMenuItem } from "@kam/ui"
import { Paperclip } from "@kam/ui/icons"
import { useQueryClient } from "@tanstack/react-query"
import { useEffect, useRef, useState, type KeyboardEvent } from "react"
import { authKeys } from "../../../../shared/api/hooks/auth"
import { EditableText, TextMenu } from "../../../../shared/editor/EditableText"
import type { Spot } from "../../../../shared/editor/EditorTools"
import { FileForm } from "../../../../shared/editor/FileForm"
import type { Mentionable } from "../../../../shared/editor/Mentions"
import { needsMarkdown } from "../../../../shared/editor/TextEditor"
import type { Attachment } from "../../../../shared/files/Attachments"
import { Tool } from "../../../../shared/files/Attachments/Tool"
import { readDraft } from "../../../../shared/lib/drafts"
import { saveDescription } from "./save"
import type { Draft } from "./useWriting"
import { DescriptionVersions } from "./Versions"
import { Writing } from "./Writing"

type Props = {
    itemURL: string
    text: string
    canEdit: boolean
    canAttach: boolean
    /** It has more than one version, which its menu offers to show. */
    revised?: boolean
    people: Mentionable[]
    files?: Attachment[]
    /** Called with text that kam has accepted. */
    saved: (text: string) => void
    refresh: () => Promise<void>
    /** Opens the dialog that adds files or a link to the item. */
    attach?: () => void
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

/** The description, written in place and saved with Save. */
export function Description(props: Props) {
    const { itemURL, text, canEdit, canAttach, revised, people, files, saved, refresh, attach } =
        props
    const me = useQueryClient().getQueryData<{ email: string }>(authKeys.me())?.email ?? ""
    const draftKey = me + ":" + itemURL
    const [draft, setDraft] = useState(() => {
        const kept = canEdit ? readDraft<Draft>(draftKey) : null
        return kept && kept.text !== text ? kept : undefined
    })
    // Markdown that was typed and not saved comes back for a few minutes, so closing the item does not lose it.
    const markdownDraft = draftKey + ":md"
    const [mode, setMode] = useState<"read" | "write" | "markdown">(() => {
        if (draft) return "write"
        return canEdit && readDraft(markdownDraft) ? "markdown" : "read"
    })
    const [at, setAt] = useState<Spot>()
    const [versions, setVersions] = useState(false)
    const { mark, stuck } = useStuck()
    // Where the editor puts its buttons at the top too, so a long description saves without scrolling.
    const [top, setTop] = useState<HTMLElement | null>(null)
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
                top={top}
                done={() => {
                    setDraft(undefined)
                    setMode("read")
                    void refresh()
                }}
            />
        ),
        read: <Reading text={text} start={start} />,
    }
    return (
        <section className="@container mt-3 border-t border-line pt-3">
            <div ref={mark} aria-hidden />
            {/* The header stays at the top of the pane while the description scrolls under it. */}
            <h3
                className={
                    "sticky -top-3.5 z-10 mb-1.5 flex items-center justify-between border-b bg-background py-1 text-[15px] font-semibold " +
                    (stuck ? "border-line" : "border-transparent")
                }
            >
                Description
                <span className="flex items-center gap-2">
                    {mode === "write" && <span ref={setTop} className="flex items-center gap-1" />}
                    {attach && (
                        <Tool name="Add a file or link" tip="Attach" onClick={attach}>
                            <Paperclip />
                        </Tool>
                    )}
                    {(text || canEdit) && mode !== "markdown" && (
                        <TextMenu
                            label="Description"
                            text={text}
                            edit={start && mode === "read" ? () => start() : undefined}
                            editMarkdown={canEdit ? () => setMode("markdown") : undefined}
                        >
                            {revised && (
                                <DropdownMenuItem onClick={() => setVersions(true)}>
                                    Versions
                                </DropdownMenuItem>
                            )}
                        </TextMenu>
                    )}
                </span>
            </h3>
            {shown[mode]}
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

/** The saved description, or how to add one. */
function Reading({ text, start }: { text: string; start?: (spot?: Spot) => void }) {
    if (text) return <EditableText text={text} edit={start} />
    if (!start) return <p className="text-muted">No description</p>
    return (
        <button type="button" className="w-full text-left text-muted" onClick={() => start()}>
            Add a description…
        </button>
    )
}
