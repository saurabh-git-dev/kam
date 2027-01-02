import { useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import type { ItemAnswer } from "@kam/api"
import { itemKeys } from "../../../../shared/api/hooks/items"
import { Faces, Name } from "../../../../shared/components/People"
import { agoText, fullText } from "../../../../shared/lib/dates"
import { Description } from "../../Description"
import { AddAttachment } from "./AddAttachment"
import { usePanel } from "./context"
import { ItemFiles } from "./ItemFiles"

/** The description, as the first post of the feed. */
export function DescriptionPost() {
    const { detail, url, id, canEdit, people, refresh } = usePanel()
    const client = useQueryClient()
    const [adding, setAdding] = useState(false)
    if (!detail) return null
    return (
        <article
            aria-label="Description"
            className="mb-4 rounded-lg border border-line bg-panel px-4 py-3"
        >
            <p className="mb-2 flex items-center gap-2 text-xs text-ink-faint">
                <Faces people={[{ id: detail.createdById, name: detail.createdBy }]} />
                <span>
                    <Name id={detail.createdById} name={detail.createdBy} /> opened this ·{" "}
                    <time dateTime={detail.createdAt} title={fullText(detail.createdAt)}>
                        {agoText(detail.createdAt)}
                    </time>
                </span>
            </p>
            <Description
                key={id}
                itemURL={url}
                text={detail.description}
                canEdit={canEdit}
                canAttach={detail.attachmentsEnabled}
                revised={detail.revised}
                people={people}
                files={detail.attachments}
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
            <ItemFiles
                description={detail.description}
                add={canEdit ? () => setAdding(true) : undefined}
            />
            {adding && <AddAttachment close={() => setAdding(false)} />}
        </article>
    )
}
