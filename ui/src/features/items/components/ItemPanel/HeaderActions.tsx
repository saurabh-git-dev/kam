import { Button, IconButton } from "@kam/ui"
import {
    Archive,
    ArchiveRestore,
    ArrowRight,
    Bell,
    BellOff,
    Link2,
    MoreHorizontal,
} from "@kam/ui/icons"
import { SnoozeControl } from "@kam/ui/workflow"
import { useState } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { confirm } from "../../../../shared/lib/confirm"
import { ActionMenu, type MenuEntry } from "../../../board/components/ProjectBoard/ActionMenu"
import { ItemSummary } from "../../../pilot/Summaries"
import { usePanel } from "./context"
import { MoveDialog } from "./MoveDialog"

/** Snooze, Pilot's summary, watching and More. On a phone, watching and the link are in More. */
export function HeaderActions({ phone, copyLink }: { phone: boolean; copyLink: () => void }) {
    const { detail, at, id, projectKey, canEdit, write, states, url, ...work } = usePanel()
    const [moving, setMoving] = useState(false)
    const item = detail
    if (!item) return null
    const stateGroup = states.find((state) => state.id === item.stateId)?.stateGroup
    const archive = (archived: boolean) =>
        write.mutate({
            run: () =>
                itemsApi.archiveItems({ key: projectKey, body: { itemIds: [id], archived } }),
        })
    const watch = () =>
        write.mutate({
            run: () => itemsApi.watchItem({ ...at, body: { watching: !item.watching } }),
        })
    const fromHeader: MenuEntry[] = phone
        ? [
              {
                  label: item.watching ? "Stop watching" : "Watch",
                  icon: item.watching ? BellOff : Bell,
                  run: watch,
              },
              { label: "Copy item link", icon: Link2, run: copyLink },
          ]
        : []
    const edits: MenuEntry[] = canEdit
        ? [
              {
                  label: item.archivedAt ? "Restore" : "Archive",
                  icon: item.archivedAt ? ArchiveRestore : Archive,
                  run: () => {
                      if (item.archivedAt) return archive(false)
                      confirm(
                          {
                              title: "Archive this work item?",
                              about: "It leaves the board and lists. You can restore it later.",
                              action: "Archive",
                          },
                          () => archive(true),
                      )
                  },
              },
              { label: "Move to another project", icon: ArrowRight, run: () => setMoving(true) },
          ]
        : []
    const more = [...fromHeader, ...edits]
    return (
        <>
            {canEdit &&
                !item.archivedAt &&
                stateGroup !== "completed" &&
                stateGroup !== "cancelled" && (
                    <SnoozeControl
                        icon
                        until={item.snoozedUntil}
                        pending={write.isPending}
                        change={(until) =>
                            write.mutate({
                                run: () => itemsApi.snoozeItem({ ...at, body: { until } }),
                            })
                        }
                    />
                )}
            <ItemSummary
                workspace={work.workspace}
                projectKey={projectKey}
                id={id}
                version={item.updatedAt + "/" + item.counts.activities}
                work={{
                    projectKey,
                    items: work.items,
                    states,
                    labels: work.labels,
                    people: work.people,
                    openItem: work.openItem,
                }}
            />
            {!phone && (
                <IconButton
                    label={item.watching ? "Stop watching" : "Watch"}
                    aria-pressed={item.watching}
                    className="aria-pressed:bg-transparent aria-pressed:text-primary aria-pressed:hover:bg-hover"
                    disabled={write.isPending}
                    onClick={watch}
                >
                    <Bell aria-hidden fill={item.watching ? "currentColor" : "none"} />
                </IconButton>
            )}
            {more.length > 0 && (
                <ActionMenu
                    title="Work item"
                    entries={more}
                    narrow
                    trigger={
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            title="More"
                            aria-label="More"
                            disabled={write.isPending}
                        >
                            <MoreHorizontal />
                        </Button>
                    }
                />
            )}
            {moving && (
                <MoveDialog
                    url={url}
                    itemKey={projectKey + "-" + item.number}
                    close={() => setMoving(false)}
                />
            )}
        </>
    )
}
