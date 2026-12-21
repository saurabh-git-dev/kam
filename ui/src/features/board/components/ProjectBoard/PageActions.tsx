import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { createPortal } from "react-dom"
import { CommandMenu, type ProjectCommand } from "../../../../shared/components/CommandMenu"
import { layouts } from "../../../items/boardDisplay"
import { ProjectSummary } from "../../../pilot/Summaries"
import { useBoard } from "../../hooks/useBoardContext"
import { count } from "./FilterSummary"

/** What the commands menu offers on this project: create, layouts, views, the project's pages and its items. */
function useProjectCommands(navigation: ProjectCommand[]) {
    const { data, view, projectKey, openCreate, setLayout, views, openItem } = useBoard()
    return (): ProjectCommand[] => [
        ...(data.canEdit
            ? [
                  {
                      id: "create",
                      label: "Create work item",
                      group: "Actions",
                      run: () => openCreate(),
                  },
              ]
            : []),
        ...layouts.map((mode) => ({
            id: mode,
            label: mode[0].toUpperCase() + mode.slice(1),
            group: "Layout",
            run: () => setLayout(mode),
        })),
        ...data.views.map((saved) => ({
            id: "view-" + saved.id,
            label: saved.name,
            group: "Views",
            run: () => views.open(saved.slug),
        })),
        ...navigation,
        ...view.items.map((item) => ({
            id: item.id,
            label: projectKey + "-" + item.number + " " + item.title,
            group: "Items",
            run: () => openItem(item.id),
        })),
    ]
}

/** The count, the summary, the commands and New item, in the page's header. */
export function PageActions({ navigation }: { navigation: ProjectCommand[] }) {
    const { area, loading, view, data, workspace, projectKey, openItem, openCreate } = useBoard()
    const commands = useProjectCommands(navigation)
    const actions = document.getElementById("page-actions")
    if (!actions) return null
    return createPortal(
        <>
            {area === "items" && !loading && (
                <span className="hidden text-xs text-muted xl:inline">
                    {count(view.visibleItems.length + view.olderTotal)}
                    {view.hiddenCancelled > 0 &&
                        " · " +
                            view.hiddenCancelled +
                            (view.ownColumns ? " hidden" : " cancelled hidden")}
                </span>
            )}
            {/* A phone has no room for them, and the side bar leads to Search and Pilot. Only the buttons go: Ctrl+K still
                opens the commands in a narrow window. */}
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
            {data.canEdit && (
                <Button size="sm" aria-label="New item" onClick={() => openCreate()}>
                    <Plus />
                    <span className="max-md:hidden">New item</span>
                </Button>
            )}
        </>,
        actions,
    )
}
