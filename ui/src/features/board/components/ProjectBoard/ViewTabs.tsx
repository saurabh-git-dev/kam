import type { View } from "@kam/api"
import { Button } from "@kam/ui"
import { MoreHorizontal, Plus } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useState } from "react"
import { ViewChip } from "../../../../shared/components/LoadingBoard"
import { confirm } from "../../../../shared/lib/confirm"
import { useBoard } from "../../hooks/useBoard"
import { ActionMenu, type MenuEntry } from "./ActionMenu"
import { ViewDialogs, type ViewDialog } from "./ViewDialogs"

function useViewEntries(open: (dialog: ViewDialog) => void) {
    const { views } = useBoard()
    const someoneChose = views.views.some((v) => v.chosen)
    return (view: View): MenuEntry[] => [
        { label: "Edit view", run: () => views.edit(view) },
        ...(view.canEdit
            ? [
                  { label: "Rename", run: () => open({ kind: "rename", view }) },
                  { label: "Change icon", run: () => open({ kind: "icon", view }) },
              ]
            : []),
        { label: "Duplicate", run: () => views.duplicate(view) },
        ...(view.canEdit && !view.projectDefault
            ? [{ label: "Share…", run: () => open({ kind: "share", view }) }]
            : []),
        { label: "Copy link", run: () => void views.copyLink(view) },
        {
            label: "Make my default",
            checked: view.chosen || (view.projectDefault && !someoneChose),
            run: () => views.makeMyDefault(view),
        },
        ...(view.canEdit && !view.projectDefault
            ? [
                  "-" as const,
                  {
                      label: "Delete view",
                      danger: true,
                      run: () =>
                          confirm(
                              {
                                  title: "Delete “" + view.name + "”?",
                                  about:
                                      view.visibility === "project"
                                          ? "It goes away for everyone in the project. Items stay as they are."
                                          : "Items stay as they are.",
                                  action: "Delete",
                                  danger: true,
                              },
                              () => views.remove(view),
                          ),
                  },
              ]
            : []),
    ]
}

function ViewTab({ view, entries, drag }: { view: View; entries: MenuEntry[]; drag: object }) {
    const { views } = useBoard()
    const [menu, setMenu] = useState(false)
    const selected = views.active?.id === view.id
    return (
        <div
            {...drag}
            className="group flex shrink-0 items-center rounded-md hover:bg-hover aria-selected:bg-hover"
            aria-selected={selected}
            onContextMenu={(event) => {
                event.preventDefault()
                setMenu(true)
            }}
        >
            <button
                type="button"
                role="tab"
                aria-selected={selected}
                className="flex h-ctl-sm items-center gap-1.5 pr-1 pl-2.5 text-sm font-medium whitespace-nowrap text-ink-faint aria-selected:text-ink max-md:h-ctl"
                onClick={() => views.open(view.slug)}
            >
                <WorkflowIcon icon={view.icon} />
                {view.name}
                {!view.projectDefault && view.visibility === "project" && (
                    <span className="text-xs font-normal text-ink-faint">Shared</span>
                )}
            </button>
            <ActionMenu
                title={view.name}
                entries={entries}
                open={menu}
                onOpenChange={setMenu}
                trigger={
                    <Button
                        variant="ghost"
                        size="icon-xs"
                        aria-label={"Menu of " + view.name}
                        className="opacity-60 group-hover:opacity-100 group-aria-selected:opacity-100 pointer-coarse:opacity-100"
                    >
                        <MoreHorizontal size={14} />
                    </Button>
                }
            />
        </div>
    )
}

export function ViewTabs() {
    const { views, write, loading } = useBoard()
    const [dialog, setDialog] = useState<ViewDialog | null>(null)
    const [dragged, setDragged] = useState("")
    const entries = useViewEntries(setDialog)
    const own = views.views.filter((v) => v.owned && v.visibility === "private")
    const drag = (view: View) =>
        own.includes(view) && !write.isPending
            ? {
                  draggable: true,
                  onDragStart: () => setDragged(view.id),
                  onDragEnd: () => setDragged(""),
                  onDragOver: (event: React.DragEvent) => dragged && event.preventDefault(),
                  onDrop: () => {
                      const moving = own.find((v) => v.id === dragged)
                      if (!moving || moving === view) return
                      const order = own.filter((v) => v !== moving)
                      order.splice(order.indexOf(view), 0, moving)
                      views.reorder(order)
                  },
              }
            : {}
    if (!views.views.length && !loading) return null
    return (
        <div className="flex min-w-0 items-center gap-1 overflow-x-auto">
            <div role="tablist" aria-label="Views" className="flex items-center gap-0.5">
                {loading && <ViewChip />}
                {views.views.map((view) => (
                    <ViewTab key={view.id} view={view} entries={entries(view)} drag={drag(view)} />
                ))}
            </div>
            <Button
                variant="ghost"
                size="sm"
                className="shrink-0"
                title="New view"
                disabled={write.isPending || loading}
                onClick={views.create}
            >
                <Plus size={14} />
                <span className="max-md:sr-only">New view</span>
            </Button>
            <ViewDialogs dialog={dialog} close={() => setDialog(null)} />
        </div>
    )
}
