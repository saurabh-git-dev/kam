import { Button } from "@kam/ui"
import { Paperclip } from "@kam/ui/icons"
import { useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { itemKeys } from "../../../../shared/api/hooks/items"
import { Name } from "../../../../shared/components/People"
import { agoText, dayOnly, fullText } from "../../../../shared/lib/dates"
import { Description } from "../../Description"
import { DevelopmentSummary } from "../../DevelopmentLinks"
import { DueDate } from "../../DueDate"
import { usePanel, type Detail } from "./context"
import { MoveDialog } from "./MoveDialog"
import { Properties } from "./Properties"
import { RelationSummary } from "./RelationSummary"

/** The Overview: properties, relations, development, the description, files, and who made and watches it. */
export function Overview({ compact }: { compact: boolean }) {
    const { detail, url, id, canEdit, people, states, refresh, setTab, projectKey } = usePanel()
    const client = useQueryClient()
    const [moving, setMoving] = useState(false)
    const item = detail?.item
    if (!item) return null
    const files = detail.attachments.length
    const stateGroup = states.find((state) => state.id === item.stateId)?.stateGroup
    return (
        <div className="[--face-ring:0_0_0_2px_var(--background)] [--face:23px]">
            <Properties compact={compact} />
            <RelationSummary compact={compact} />
            <DevelopmentSummary
                itemURL={url}
                compact={compact}
                open={() => setTab("Development and Slack")}
            />
            <Description
                key={id}
                itemURL={url}
                text={item.description}
                canEdit={canEdit}
                canAttach={detail.attachmentsEnabled}
                people={people}
                files={detail.attachments}
                saved={(description) =>
                    client.setQueryData<Detail>(
                        itemKeys.detail(url),
                        (old) => old && { ...old, item: { ...old.item, description } },
                    )
                }
                refresh={refresh}
            />

            {files > 0 && (
                <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="px-1.5 text-muted"
                    onClick={() => setTab("Attachments")}
                >
                    <Paperclip size={14} /> {files} {files === 1 ? "file" : "files"}
                </Button>
            )}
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
