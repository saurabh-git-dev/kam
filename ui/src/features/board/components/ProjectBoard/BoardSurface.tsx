import {
    Button,
    Empty,
    EmptyContent,
    EmptyDescription,
    EmptyHeader,
    EmptyMedia,
    EmptyTitle,
    cn,
} from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { lazy, Suspense } from "react"
import { AppLink } from "../../../../shared/components/AppLink"
import { LoadingItems } from "../../../../shared/components/Loading"
import { LivelyMark } from "../../../../shared/lively/LivelyMark"
import { Priority } from "../../../items/Priority"
import type { Schedule } from "../../ScheduleItem"
import { useBoard } from "../../hooks/useBoard"
import { ItemFaces, OlderButton, SelectBox, useShows } from "./CardParts"
import { ColumnUpdates } from "./ColumnUpdates"
import { Lanes } from "./Lanes"
import { ListView } from "./ListView"
import { TableView } from "./TableView"

const CalendarView = lazy(() =>
    import("../../CalendarView").then((m) => ({ default: m.CalendarView })),
)
const TimelineView = lazy(() =>
    import("../../TimelineView").then((m) => ({ default: m.TimelineView })),
)

const scheduleSurface = cn(
    "flex flex-col overflow-hidden [--late:#b3293a] [--weekend:color-mix(in_srgb,var(--k-hover)_55%,transparent)] dark:[--late:#fca5a5] [&>p]:px-4",
)

function useSchedule(): Schedule {
    const { view, display, data, projectKey, selection, write, openItem, moves, filters } =
        useBoard()
    const shows = useShows()
    return {
        items: view.visibleItems,
        columns: view.columns,
        grouped: display.group !== "none",
        states: data.states,
        projectKey,
        canMove: data.canEdit && !selection && !write.isPending,
        selectItem: (item) => <SelectBox item={item} />,
        details: (item) => (
            <>
                {shows("priority") && item.priority !== "none" && (
                    <Priority value={item.priority} compact />
                )}
                {shows("assignee") && <ItemFaces item={item} />}
            </>
        ),
        openItem,
        setDates: moves.setDates,
        onRange: filters.showRange,
    }
}

export function BoardSurface() {
    const { layout, loading, view, data, projectKey, openCreate, unreadOnly } = useBoard()
    const schedule = useSchedule()
    const { visibleItems, allItems, filtered, olderTotal } = view
    return (
        <div
            data-board-surface
            className={
                "slim-scrollbar min-h-0 flex-1 overflow-auto" +
                (layout === "board" ? " bg-sub px-4" : layout === "table" ? " block" : "") +
                (layout === "calendar" || layout === "timeline" ? " " + scheduleSurface : "")
            }
        >
            {!loading &&
                !unreadOnly &&
                visibleItems.length === 0 &&
                (allItems.length > 0 || filtered) && (
                    <p role="status" className="my-3 px-4 text-sm text-ink-faint">
                        No work items match this view. Choose Show all items to clear filters.
                    </p>
                )}
            {loading ? (
                <LoadingItems layout={layout === "board" ? "board" : "list"} />
            ) : !allItems.length && !filtered && !olderTotal ? (
                <Empty className="my-12">
                    <EmptyHeader>
                        <EmptyMedia className="size-8">
                            <LivelyMark
                                size={24}
                                idle
                                onShow={{
                                    kind: "project-empty",
                                    mood: "lookAt",
                                    scene: () => ({ toward: { x: 0.2, y: 1 } }),
                                }}
                            />
                        </EmptyMedia>
                        <EmptyTitle>No work items yet</EmptyTitle>
                        <EmptyDescription>
                            {data.canEdit
                                ? "Add the first item to start tracking work in this project."
                                : "Items appear here when someone adds them."}
                        </EmptyDescription>
                    </EmptyHeader>
                    {data.canEdit && (
                        <EmptyContent>
                            <Button size="sm" onClick={() => openCreate()}>
                                <Plus />
                                Add item
                            </Button>
                            {data.canManage && (
                                <AppLink
                                    className="text-sm text-primary-text hover:underline"
                                    href={
                                        "/projects/" +
                                        encodeURIComponent(projectKey) +
                                        "?section=settings&part=import"
                                    }
                                >
                                    Import from another tracker
                                </AppLink>
                            )}
                        </EmptyContent>
                    )}
                </Empty>
            ) : layout === "calendar" || layout === "timeline" ? (
                <Suspense fallback={<LoadingItems layout="list" />}>
                    {layout === "calendar" ? (
                        <CalendarView schedule={schedule} />
                    ) : (
                        <TimelineView schedule={schedule} />
                    )}
                </Suspense>
            ) : layout === "table" ? (
                <ColumnUpdates>
                    <TableView />
                </ColumnUpdates>
            ) : layout === "list" ? (
                <ColumnUpdates>
                    <ListView />
                </ColumnUpdates>
            ) : (
                <ColumnUpdates>
                    <Lanes />
                </ColumnUpdates>
            )}
            {!loading &&
                !view.byState &&
                (layout === "board" || layout === "list" || layout === "table") && (
                    <div className="flex flex-wrap gap-2 py-2">
                        {view.shownStates.map((state) => (
                            <span key={state.id}>
                                <OlderButton stateIds={[state.id]} name={state.name} />
                            </span>
                        ))}
                    </div>
                )}
        </div>
    )
}
