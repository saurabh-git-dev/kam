import type { View } from "@kam/api"
import { Button } from "@kam/ui"
import { MoreHorizontal, Plus } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useState } from "react"
import { confirm } from "../../../../shared/lib/confirm"
import { useBoard } from "../../hooks/useBoardContext"
import { ActionMenu, type MenuEntry } from "./ActionMenu"
import { ViewDialogs, type ViewDialog } from "./ViewDialogs"
import { ViewEditBar } from "./ViewEditBar"

/** What a view's menu offers to the reader: what they may change of it, and what anyone may do. */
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

/** One tab: its icon and name, a badge for shared views, and its menu, also by right-click. */
function ViewTab({ view, entries, drag }: { view: View; entries: MenuEntry[]; drag: object }) {
    const { views } = useBoard()
    const [menu, setMenu] = useState(false)
    const selected = views.active?.id === view.id
    return (
        <div
            {...drag}
            className="group flex shrink-0 items-center rounded-md aria-selected:bg-background aria-selected:shadow-[0_1px_4px_#0002]"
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
                className="flex h-7.5 items-center gap-1.5 pr-1 pl-2.5 text-sm whitespace-nowrap text-muted-foreground aria-selected:font-medium aria-selected:text-foreground max-[721px]:h-9"
                onClick={() => views.open(view.slug)}
            >
                <WorkflowIcon icon={view.icon} />
                {view.name}
                {selected && views.changed && !views.editing && (
                    <span
                        className="size-1.5 rounded-full bg-primary"
                        title="Changed since it was saved: Edit view to save it"
                    />
                )}
                {!view.projectDefault && view.visibility === "project" && (
                    <span className="text-[10px] text-muted">Shared</span>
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

/**
 * The project's views as tabs: its default first, then those shared with it, then the reader's own, then +. In edit
 * mode the bar is tinted and ends with the buttons that save or reset the view.
 */
export function ViewTabs() {
    const { views, write } = useBoard()
    const [dialog, setDialog] = useState<ViewDialog | null>(null)
    const [dragged, setDragged] = useState("")
    const entries = useViewEntries(setDialog)
    const own = views.views.filter((v) => v.owned && v.visibility === "private")
    // The reader's own tabs move by dragging; their order is kept for them.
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
    if (!views.views.length) return null
    return (
        <div
            data-editing={views.editing || undefined}
            className="flex shrink-0 items-center gap-1 border-b border-line bg-muted/40 px-4.5 py-1 data-editing:bg-primary/8 data-editing:shadow-[inset_0_-2px_0_var(--primary)] max-[721px]:px-2"
        >
            <div className="flex min-w-0 items-center gap-1 overflow-x-auto">
                <div role="tablist" aria-label="Views" className="flex items-center gap-0.5">
                    {views.views.map((view) => (
                        <ViewTab
                            key={view.id}
                            view={view}
                            entries={entries(view)}
                            drag={drag(view)}
                        />
                    ))}
                </div>
                <Button
                    variant="ghost"
                    size="sm"
                    className="shrink-0 text-muted-foreground"
                    title="New view"
                    disabled={write.isPending}
                    onClick={views.create}
                >
                    <Plus size={14} />
                    <span className="max-[721px]:sr-only">New view</span>
                </Button>
            </div>
            <ViewEditBar />
            <ViewDialogs dialog={dialog} close={() => setDialog(null)} />
        </div>
    )
}
