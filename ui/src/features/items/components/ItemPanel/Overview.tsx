import { useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { itemKeys } from "../../../../shared/api/hooks/items"
import { Name } from "../../../../shared/components/People"
import { agoText, dayOnly, fullText } from "../../../../shared/lib/dates"
import { Description } from "../../Description"
import { DevelopmentSummary } from "../../DevelopmentLinks"
import { DueDate } from "../../DueDate"
import type { ItemAnswer } from "@kam/api"
import { usePanel } from "./context"
import { AddAttachment } from "./AddAttachment"
import { ItemFiles } from "./ItemFiles"
import { MoveDialog } from "./MoveDialog"
import { Properties } from "./Properties"
import { RelationSummary } from "./RelationSummary"

/** The Overview: properties, relations, development, the description, files, and who made and watches it. */
export function Overview() {
    const { detail, url, id, canEdit, people, states, refresh, setTab, projectKey } = usePanel()
    const client = useQueryClient()
    const [moving, setMoving] = useState(false)
    const [adding, setAdding] = useState(false)
    const item = detail
    if (!item) return null
    const stateGroup = states.find((state) => state.id === item.stateId)?.stateGroup
    return (
        <div className="[--face-ring:0_0_0_2px_var(--background)] [--face:23px]">
            <Properties />
            <RelationSummary />
            <DevelopmentSummary itemURL={url} open={() => setTab("Development and Slack")} />
            <Description
                key={id}
                itemURL={url}
                text={item.description}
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
                description={item.description}
                add={canEdit ? () => setAdding(true) : undefined}
            />
            {adding && <AddAttachment close={() => setAdding(false)} />}
            <footer className="mt-3 border-t border-line pt-1">
                {" "}
                <p className="mt-2 text-xs text-muted">
                    Created by <Name id={item.createdById} name={item.createdBy} /> on{" "}
                    <time dateTime={item.createdAt} title={fullText(item.createdAt)}>
                        {dayOnly(item.createdAt)}
                    </time>
                    , updated{" "}
                    <time dateTime={item.updatedAt} title={fullText(item.updatedAt)}>
                        {agoText(item.updatedAt)}
                    </time>
                </p>
                <p className="text-xs text-muted">
                    {item.watchers.length
                        ? "Watched by " + item.watchers.join(", ")
                        : "Nobody is watching this."}
                </p>
                {canEdit && (
                    <button
                        type="button"
                        className="text-xs text-muted underline-offset-2 hover:text-foreground hover:underline"
                        onClick={() => setMoving(true)}
                    >
                        Move to another project
                    </button>
                )}
                {moving && (
                    <MoveDialog
                        url={url}
                        itemKey={projectKey + "-" + item.number}
                        close={() => setMoving(false)}
                    />
                )}
                {item.dueDate && (
                    <p className="text-sm">
                        <DueDate dueDate={item.dueDate} stateGroup={stateGroup} />
                    </p>
                )}
            </footer>
        </div>
    )
}
