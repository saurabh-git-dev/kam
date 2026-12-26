import { Button, Skeleton } from "@kam/ui"
import {
    CalendarDays,
    ChartGantt,
    Columns3,
    Filter,
    List,
    Plus,
    Search,
    SlidersHorizontal,
    Table2,
} from "@kam/ui/icons"
import { LoadingItems } from "./Loading"

const layoutIcons = [Columns3, List, Table2, CalendarDays, ChartGantt]

/** The tab of a saved view, whose name is not known yet. */
export function ViewChip() {
    return <Skeleton className="h-7.5 w-28 shrink-0 max-[721px]:h-9" />
}

/**
 * The view bar, the toolbar and the columns of a project's items. The bars' controls are always the same, so they
 * show as themselves, in the classes of ViewTabs and Toolbar, and only what comes from the data waits.
 */
export function LoadingBoard() {
    return (
        <div className="flex min-h-0 flex-1 flex-col" role="status" aria-label="Loading project">
            <div className="flex shrink-0 items-center gap-1 border-b border-line bg-muted/40 px-4.5 py-1 max-[721px]:px-2">
                <ViewChip />
                <Button
                    variant="ghost"
                    size="sm"
                    className="shrink-0 text-muted-foreground"
                    disabled
                >
                    <Plus size={14} />
                    <span className="max-[721px]:sr-only">New view</span>
                </Button>
            </div>
            <div className="flex min-h-11.5 shrink-0 flex-wrap items-center gap-2 border-b border-line px-4.5 py-1.75 max-[721px]:gap-1 max-[721px]:px-2">
                <div className="flex rounded-lg border border-line bg-muted p-0.5 max-[721px]:mr-auto">
                    {layoutIcons.map((Icon, i) => (
                        <span
                            key={i}
                            className="flex h-6.5 items-center rounded-[5px] px-2 text-muted-foreground max-[721px]:h-8.5"
                        >
                            <Icon size={15} />
                        </span>
                    ))}
                </div>
                <Button size="sm" variant="outline" disabled>
                    <Columns3 />
                    <span className="hidden sm:inline">Columns</span>
                </Button>
                <div className="ml-auto flex h-7 items-center gap-1.5 rounded-md border border-border bg-background pl-2 text-xs text-muted-foreground max-[721px]:order-1 max-[721px]:basis-full max-md:h-9 dark:border-input dark:bg-input/30">
                    <Search size={15} className="shrink-0" />
                    <span className="w-[clamp(8rem,18vw,14rem)] py-1.5 pr-2 max-[721px]:w-full">
                        Search items
                    </span>
                </div>
                <Button size="sm" variant="outline" disabled>
                    <Filter />
                    <span className="hidden sm:inline">Filter</span>
                </Button>
                <Button size="sm" variant="outline" disabled>
                    <SlidersHorizontal />
                    <span className="hidden sm:inline">Display</span>
                </Button>
            </div>
            <div className="min-h-0 flex-1 overflow-hidden bg-(--board) px-4">
                <LoadingItems layout="board" />
            </div>
        </div>
    )
}
