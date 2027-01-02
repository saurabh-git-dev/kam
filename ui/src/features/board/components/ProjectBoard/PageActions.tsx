import { Button, WorkflowIcon } from "@kam/ui"
import { createElement } from "react"
import { Plus } from "@kam/ui/icons"
import { createPortal } from "react-dom"
import { CommandMenu, type ProjectCommand } from "../../../../shared/components/CommandMenu"
import type { ShortcutId } from "../../../../shared/keyboard/shortcuts"
import { featureOfLayout } from "../../../../shared/lib/features"
import { layouts } from "../../../items/boardDisplay"
import { ProjectSummary } from "../../../pilot/Summaries"
import { useBoard } from "../../hooks/useBoard"
import { count } from "./FilterSummary"
import { layoutIcons } from "./ViewSwitch"

const ItemState = ({ state }: { state?: { icon: string; color: string } }) =>
    state && <WorkflowIcon icon={state.icon} color={state.color} />

function useProjectCommands(navigation: ProjectCommand[]) {
    const { area, data, view, projectKey, openCreate, setLayout, views, openItem, on } = useBoard()
    // Layouts and saved views change the work items' page only.
    const board = area === "items"
    return (): ProjectCommand[] => [
        ...(data.canEdit
            ? [
                  {
                      id: "create",
                      label: "Create work item",
                      group: "Actions",
                      icon: <Plus size={16} />,
                      shortcut: "board-create" as const,
                      run: () => openCreate(),
                  },
              ]
            : []),
        ...layouts
            .filter((mode) => board && on(featureOfLayout(mode)))
            .map((mode) => ({
                id: mode,
                label: mode[0].toUpperCase() + mode.slice(1),
                group: "Layout",
                icon: createElement(layoutIcons[mode], { size: 16 }),
                shortcut: ("board-layout-" + mode) as ShortcutId,
                run: () => setLayout(mode),
            })),
        ...(board ? data.views : []).map((saved) => ({
            id: "view-" + saved.id,
            label: saved.name,
            group: "Views",
            icon: <WorkflowIcon icon={saved.icon} />,
            run: () => views.open(saved.slug),
        })),
        ...navigation,
        ...view.items.map((item) => ({
            id: item.id,
            label: projectKey + "-" + item.number + " " + item.title,
            group: "Items",
            icon: <ItemState state={data.states.find((state) => state.id === item.stateId)} />,
            run: () => openItem(item.id),
        })),
    ]
}

export function PageActions({ navigation }: { navigation: ProjectCommand[] }) {
    const { area, layout, loading, view, data, workspace, projectKey, openItem, openCreate } =
        useBoard()
    // The calendar and the timeline load only the days they show, so the count is smaller than the board's.
    const dated = layout === "calendar" || layout === "timeline"
    const commands = useProjectCommands(navigation)
    const actions = document.getElementById("page-actions")
    if (!actions) return null
    return createPortal(
        <>
            {area === "items" && !loading && (
                <span className="hidden text-xs text-ink-faint xl:inline">
                    {count(view.visibleItems.length + view.olderTotal)}
                    {dated && " in these dates"}
                    {view.hiddenCancelled > 0 &&
                        " · " +
                            view.hiddenCancelled +
                            (view.ownColumns ? " hidden" : " cancelled hidden")}
                </span>
            )}
            {/* Only the buttons go on a phone: Ctrl+K still opens the commands in a narrow window. */}
            <span className="contents max-md:[&>button]:hidden">
                {!loading && (
                    <ProjectSummary
                        key={projectKey}
                        workspace={workspace}
                        work={{
                            projectKey,
                            items: data.items,
                            states: data.states,
                            labels: data.labels,
                            people: data.people,
                            openItem,
                        }}
                        blocked={view.isBlocked}
                    />
                )}
                <CommandMenu title="Project commands" commands={commands} />
            </span>
            {/* Kept in place while the board loads, usable once it is known the person may add. */}
            {(loading || data.canEdit) && (
                <Button
                    size="sm"
                    aria-label="New item"
                    disabled={loading}
                    onClick={() => openCreate()}
                >
                    <Plus />
                    <span className="max-md:hidden">New item</span>
                </Button>
            )}
        </>,
        actions,
    )
}
