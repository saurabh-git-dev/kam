import { useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import type { ItemAnswer } from "@kam/api"
import { itemKeys } from "../../../../shared/api/hooks/items"
import { Faces, Name } from "../../../../shared/components/People"
import { DateText } from "../../../../shared/components/DateText"
import { Description } from "../../Description"
import type { ItemPanelHistory } from "../../hooks/useItemPanelHistory"
import { AddAttachment } from "./AddAttachment"
import { usePanel } from "./context"

/** The newest change to the description in the feed that is read. */
export const lastEdit = (history: ItemPanelHistory) =>
    history.feed
        .flatMap((row) => (row.kind === "change" ? row.entries : []))
        .findLast((one) => one.field === "description")

/** The description, as the first card of the feed: who wrote it, when it was last edited, and its versions. */
export function DescriptionPost({
    overlay = false,
    writing = false,
}: {
    overlay?: boolean
    writing?: boolean
}) {
    const { detail, url, id, canEdit, people, refresh, history } = usePanel()
    const client = useQueryClient()
    const [adding, setAdding] = useState(false)
    const [versions, setVersions] = useState(false)
    if (!detail) return null
    const edited = lastEdit(history)
    const byline = !detail.description.trim() ? (
        <h3 className="text-sm font-semibold">Description</h3>
    ) : (
        <p className="flex min-w-0 flex-wrap items-center gap-x-1.5 text-sm text-ink-faint [--face:--spacing(5.5)]">
            <Faces people={[{ id: detail.createdById, name: detail.createdBy }]} />
            <strong className="font-semibold text-ink">
                <Name id={detail.createdById} name={detail.createdBy} />
            </strong>
            <span>described this</span>
            <span>
                · <DateText at={detail.createdAt} />
            </span>
            {edited && (
                <span>
                    · edited <DateText at={edited.at} />
                </span>
            )}
            {detail.versions > 1 && (
                <span>
                    ·{" "}
                    <button
                        type="button"
                        className="rounded-sm hover:text-ink hover:underline"
                        onClick={() => setVersions(true)}
                    >
                        {detail.versions} versions
                    </button>
                </span>
            )}
        </p>
    )
    return (
        <article
            aria-label="Description"
            className={overlay ? undefined : "mb-3 rounded-lg border border-line bg-panel"}
        >
            <Description
                key={id}
                itemURL={url}
                text={detail.description}
                canEdit={canEdit}
                canAttach={detail.attachmentsEnabled}
                revised={detail.revised}
                people={people}
                files={detail.attachments}
                byline={byline}
                writing={writing}
                versionsOpen={versions}
                setVersionsOpen={setVersions}
                saved={(description) =>
                    client.setQueryData<ItemAnswer>(
                        itemKeys.detail(url),
                        (old) =>
                            old && {
                                ...old,
                                description: { ...old.description, text: description },
                            },
                    )
                }
                refresh={refresh}
                attach={canEdit ? () => setAdding(true) : undefined}
            />
            {adding && <AddAttachment close={() => setAdding(false)} />}
        </article>
    )
}
