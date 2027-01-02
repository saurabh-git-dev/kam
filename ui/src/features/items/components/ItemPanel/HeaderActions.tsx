import { Button } from "@kam/ui"
import { Archive, ArchiveRestore, ArrowRight, Eye, EyeOff, MoreHorizontal } from "@kam/ui/icons"
import { SnoozeControl } from "@kam/ui/workflow"
import { useState } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { confirm } from "../../../../shared/lib/confirm"
import { ActionMenu, type MenuEntry } from "../../../board/components/ProjectBoard/ActionMenu"
import { ItemSummary } from "../../../pilot/Summaries"
import { usePanel } from "./context"
import { MoveDialog } from "./MoveDialog"

export function HeaderActions() {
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
    const more: MenuEntry[] = canEdit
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
            <Button
                variant="ghost"
                size="sm"
                aria-pressed={item.watching}
                title={item.watching ? "Stop watching" : "Watch"}
                disabled={write.isPending}
                onClick={() =>
                    write.mutate({
                        run: () =>
                            itemsApi.watchItem({ ...at, body: { watching: !item.watching } }),
                    })
                }
            >
                {item.watching ? <Eye aria-hidden /> : <EyeOff aria-hidden />}
                {item.watching ? "Watching" : "Watch"}
            </Button>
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
