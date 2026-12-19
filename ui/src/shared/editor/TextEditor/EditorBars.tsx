import { Button } from "@kam/ui"
import type { Editor } from "@tiptap/react"
import { CopyText } from "../../components/linked"
import { floatingTopBar, textButton, topBar } from "./chrome"

/** Where a link is written: Ctrl K, or the link button. */
export function LinkForm({
    link,
    setLink,
    apply,
}: {
    link: string
    setLink: (link: string) => void
    apply: () => void
}) {
    return (
        <div className="flex items-center gap-2 p-2">
            <input
                autoFocus
                aria-label="Link address"
                placeholder="https://"
                value={link}
                onChange={(e) => setLink(e.target.value)}
                onKeyDown={(e) => {
                    if (e.key === "Enter") {
                        e.preventDefault()
                        apply()
                    }
                }}
            />
            <Button type="button" variant="outline" size="sm" onClick={apply}>
                Apply
            </Button>
        </div>
    )
}

/** Rows and columns of the table the cursor is in. */
export function TableTools({ editor, floating = false }: { editor: Editor; floating?: boolean }) {
    return (
        <div className={floating ? floatingTopBar : topBar}>
            <button
                type="button"
                className={textButton}
                onClick={() => editor.chain().focus().addRowAfter().run()}
            >
                + Row
            </button>
            <button
                type="button"
                className={textButton}
                onClick={() => editor.chain().focus().addColumnAfter().run()}
            >
                + Column
            </button>
            <button
                type="button"
                className={textButton}
                onClick={() => editor.chain().focus().deleteTable().run()}
            >
                Remove table
            </button>
        </div>
    )
}

/** The bar above text written as Markdown itself. */
export function SourceBar({
    label,
    value,
    preview,
    setPreview,
}: {
    label: string
    value: string
    preview: boolean
    setPreview: (preview: boolean) => void
}) {
    return (
        <div className={topBar}>
            <span className="px-2 font-medium">Markdown</span>
            <button
                type="button"
                className={textButton}
                aria-pressed={preview}
                onClick={() => setPreview(!preview)}
            >
                Preview
            </button>
            <CopyText
                className={textButton}
                label={"Copy the " + label.toLowerCase() + " as Markdown"}
                title="Copy as Markdown"
                text={() => value}
                done="Markdown copied"
                disabled={!value.trim()}
            />
        </div>
    )
}

/** Text that only looks like Markdown: saving formats it, unless the person keeps it as it is. */
export function MarkdownAsk({ format, keep }: { format: () => void; keep: () => void }) {
    return (
        <div
            className="flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-line px-3 py-1.5 text-xs/normal text-muted-foreground"
            role="status"
        >
            <span>Looks like Markdown. Saving formats it.</span>
            <button type="button" className="font-medium text-(--link)" onClick={format}>
                Format now
            </button>
            <button type="button" className="font-medium text-(--link)" onClick={keep}>
                Keep as text
            </button>
        </div>
    )
}
