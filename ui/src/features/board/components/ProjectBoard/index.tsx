import { Toaster } from "@kam/ui"
import type { ProjectCommand } from "../../../../shared/components/CommandMenu"
import { LoadingSettings } from "../../../../shared/components/LoadingPages"
import { BoardContext } from "../../hooks/useBoard"
import { useBoardPage } from "../../hooks/useBoardPage"
import { BoardSurface } from "./BoardSurface"
import { BrokenBoard, StaleNotice, UnavailableItem } from "./BoardProblem"
import { SelectionBar } from "./SelectionBar"
import { FilterSummary } from "./FilterSummary"
import { ItemMenu } from "./ItemMenu"
import { ItemPanelHost, usePreloadPanel } from "./ItemPanelHost"
import { PageActions } from "./PageActions"
import { PlansArea, SettingsArea } from "./ProjectAreas"
import { QuickCreate } from "./QuickCreate"
import { Toolbar } from "./Toolbar"
import { StatusChoice } from "./StatusChoice"
import { ViewTabs } from "./ViewTabs"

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
                {/* Until the shell has one region for every page's toasts. */}
                <Toaster />
                <StaleNotice />
                <UnavailableItem />
                <ItemPanelHost />
                <PageActions navigation={navigation} />
                <QuickCreate />
                {area === "settings" ? (
                    loading ? (
                        <LoadingSettings />
                    ) : (
                        <SettingsArea />
                    )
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
                        <ItemMenu />
                    </>
                )}
            </section>
        </BoardContext>
    )
}
