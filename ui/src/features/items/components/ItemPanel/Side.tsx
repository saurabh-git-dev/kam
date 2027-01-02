import { Button } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useState, type ReactNode } from "react"
import { listItemDiscussionsOptions } from "../../../../shared/api/hooks/discussions"
import { Name } from "../../../../shared/components/People"
import { DateText } from "../../../../shared/components/DateText"
import { DevelopmentLinks } from "../../DevelopmentLinks"
import { DueDate } from "../../DueDate"
import { usePanel } from "./context"
import { Discussions } from "./Discussions"
import { MoveDialog } from "./MoveDialog"
import { Properties } from "./Properties"
import { useFeature } from "../../../../shared/lib/features"
import { Relations } from "./Relations"

function Part({ id, title, children }: { id: string; title: string; children: ReactNode }) {
    return (
        <section
            id={id}
            tabIndex={-1}
            aria-label={title}
            className="border-t border-line px-4 py-3 outline-none"
        >
            <h3 className="mb-2 text-sm font-semibold">{title}</h3>
            {children}
        </section>
    )
}

/** The side column, with its own scroll: properties, then sub-items and relations, code, chat threads and more. */
export function Side() {
    const { detail, url, canEdit, onSave, projectKey, states } = usePanel()
    const chat = useQuery({ ...listItemDiscussionsOptions(url), retry: false }).data
    const [moving, setMoving] = useState(false)
    const codeLinks = useFeature("codeLinks", projectKey)
    if (!detail) return null
    const stateGroup = states.find((state) => state.id === detail.stateId)?.stateGroup
    return (
        <div className="[--face-ring:0_0_0_2px_var(--background)] [--face:23px]">
            <div className="px-4 py-3">
                <Properties />
            </div>
            <Part id="panel-Relations" title="Sub-items and relations">
                <Relations />
            </Part>
            {codeLinks && (
                <Part id="panel-Code" title="Code">
                    <DevelopmentLinks
                        onChange={onSave}
                        itemURL={url}
                        itemKey={projectKey + "-" + detail.number}
                        canEdit={canEdit}
                    />
                </Part>
            )}
            {!!chat?.connected.length && (
                <Part id="panel-Discussions" title="Chat threads">
                    <Discussions />
                </Part>
            )}
            <footer className="border-t border-line px-4 py-3 text-xs text-ink-faint">
                <p>
                    Created by <Name id={detail.createdById} name={detail.createdBy} /> on{" "}
                    <DateText at={detail.createdAt} form="day" />
                </p>
                <p>
                    {detail.watchers.length
                        ? "Watched by " + detail.watchers.join(", ")
                        : "Nobody is watching this."}
                </p>
                {detail.dueDate && (
                    <p className="text-sm">
                        <DueDate dueDate={detail.dueDate} stateGroup={stateGroup} />
                    </p>
                )}
                {canEdit && (
                    <Button variant="link" size="sm" onClick={() => setMoving(true)}>
                        Move to another project
                    </Button>
                )}
                {moving && (
                    <MoveDialog
                        url={url}
                        itemKey={projectKey + "-" + detail.number}
                        close={() => setMoving(false)}
                    />
                )}
            </footer>
        </div>
    )
}
