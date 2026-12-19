import type { ProjectCommand } from "../../../../shared/components/CommandMenu"
import { BoardContext } from "../../hooks/useBoardContext"
import { useBoardPage } from "../../hooks/useBoardPage"
import { BoardSurface } from "./BoardSurface"
import { BrokenBoard, StaleNotice, UnavailableItem } from "./BoardProblem"
import { SelectionBar } from "./SelectionBar"
import { FilterSummary } from "./FilterSummary"
import { ItemPanelHost, usePreloadPanel } from "./ItemPanelHost"
import { PageActions } from "./PageActions"
import { PlansArea, SettingsArea } from "./ProjectAreas"
import { QuickCreate } from "./QuickCreate"
import { Toolbar } from "./Toolbar"
import { StatusChoice } from "./StatusChoice"
import { ViewTabs } from "./ViewTabs"

/** A project's page: its work items as board, list, table, calendar or timeline, its cycles and modules, and its settings. */
export function ProjectBoard({
    projectKey,
    workspace,
    navigation,
}: {
    navigation: ProjectCommand[]
    workspace: string
    projectKey: string
}) {
    const page = useBoardPage(workspace, projectKey)
    usePreloadPanel()
    if (page.broken)
        return <BrokenBoard problem={page.problem} retry={() => page.board.refetch()} />
    const { area, loading } = page
    return (
        <BoardContext value={page}>
            <section className="flex min-h-0 flex-1 flex-col" aria-label="Work items">
                <StaleNotice />
                <UnavailableItem />
                <ItemPanelHost />
                <PageActions navigation={navigation} />
                <QuickCreate />
                {area === "settings" && !loading ? (
                    <SettingsArea />
                ) : area !== "items" ? (
                    <PlansArea />
                ) : (
                    <>
                        <ViewTabs />
                        <Toolbar />
                        <FilterSummary />
                        <BoardSurface />
                        <SelectionBar />
                        <StatusChoice />
                    </>
                )}
            </section>
        </BoardContext>
    )
}
