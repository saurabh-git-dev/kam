import { Button, cn } from "@kam/ui"
import type { SaveItemLinkInput } from "@kam/api"
import { ExternalLink, Link2, Plus, X } from "@kam/ui/icons"
import { useState, type FormEvent } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Attachments } from "../../../../shared/files/Attachments"
import { useItemPanelUpload } from "../../hooks/useItemPanelWrite"
import { usePanel } from "./context"

// The heading of the files and of the links, with its number in a soft box.
const headings = cn(
    "[&>:is(.ra-files,.item-links)_h3]:mb-2 [&>:is(.ra-files,.item-links)_h3]:flex [&>:is(.ra-files,.item-links)_h3]:items-center [&>:is(.ra-files,.item-links)_h3]:gap-1.5 [&>:is(.ra-files,.item-links)_h3]:text-sm [&>:is(.ra-files,.item-links)_h3]:font-semibold [&>:is(.ra-files,.item-links)_h3_small]:rounded-sm! [&>:is(.ra-files,.item-links)_h3_small]:bg-soft! [&>:is(.ra-files,.item-links)_h3_small]:px-1.25! [&>:is(.ra-files,.item-links)_h3_small]:text-muted-foreground!",
)

/** The Attachments tab: the item's files and its links. */
export function Resources() {
    const { detail, url, at, canEdit, busy, write, onSave } = usePanel()
    const upload = useItemPanelUpload(url, onSave)
    if (!detail) return null
    return (
        <div className={headings}>
            {detail.attachmentsEnabled && (canEdit || detail.attachments.length > 0) && (
                <Attachments
                    files={detail.attachments}
                    base={url + "/attachments/"}
                    canEdit={canEdit}
                    busy={busy || upload.isPending}
                    upload={(batch) => upload.mutate(batch)}
                    remove={(file) =>
                        write.mutate({
                            run: () => itemsApi.removeAttachment({ ...at, attachment: file }),
                        })
                    }
                />
            )}
            {!detail.attachmentsEnabled && detail.attachments.length > 0 && (
                <p role="status">Attachments are unavailable until storage is configured.</p>
            )}
            {upload.isPending && <small role="status">Uploading…</small>}
            <ErrorText error={upload.error} />
            {(canEdit || detail.links.length > 0) && <Links />}
        </div>
    )
}

/** Links to pages outside kam, each with a title. */
export function Links() {
    const { detail, at, canEdit, busy, write } = usePanel()
    const [adding, setAdding] = useState(false)
    const links = detail?.links ?? []
    function save(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const form = event.currentTarget
        const body = Object.fromEntries(new FormData(form)) as unknown as SaveItemLinkInput
        write.mutate(
            { run: () => itemsApi.saveItemLink({ ...at, body }) },
            {
                onSuccess: () => {
                    setAdding(false)
                    form.reset()
                },
            },
        )
    }
    return (
        <section aria-label="Links" className="item-links mt-5 border-t border-line pt-3">
            <h3>
                <Link2 size={15} />
                Links <small>{links.length}</small>
                {canEdit && (
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="ml-auto"
                        title="Add link"
                        aria-label="Add link"
                        onClick={() => setAdding(!adding)}
                    >
                        {adding ? <X size={15} /> : <Plus size={15} />}
                    </Button>
                )}
            </h3>
            {canEdit && adding && (
                <form className="mt-2 grid gap-2" onSubmit={save}>
                    <label>
                        Link title
                        <input name="title" maxLength={200} required />
                    </label>
                    <label>
                        URL
                        <input
                            name="url"
                            type="url"
                            maxLength={2048}
                            required
                            placeholder="https://"
                        />
                    </label>
                    <Button type="submit" variant="outline" size="sm" disabled={write.isPending}>
                        Save link
                    </Button>
                </form>
            )}
            {links.map((link) => (
                <div className="flex items-center gap-2" key={link.id}>
                    <a
                        href={link.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="flex min-w-0 items-center gap-2 text-accent"
                    >
                        <span className="truncate">{link.title}</span>
                        <small className="truncate text-muted">{link.url.split("/")[2]}</small>
                        <ExternalLink size={13} />
                    </a>
                    {canEdit && (
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            className="ml-auto"
                            disabled={busy}
                            aria-label={"Remove " + link.title}
                            onClick={() =>
                                write.mutate({
                                    run: () => itemsApi.removeItemLink({ ...at, link: link.id }),
                                })
                            }
                        >
                            <X size={14} />
                        </Button>
                    )}
                </div>
            ))}
        </section>
    )
}
