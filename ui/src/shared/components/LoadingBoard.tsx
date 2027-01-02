import { Button, Skeleton } from "@kam/ui"
import { Columns3, Filter, Plus, Search } from "@kam/ui/icons"
import { LoadingItems } from "./Loading"

/** The tab of a saved view, whose name is not known yet. */
export function ViewChip() {
    return <Skeleton className="h-ctl-sm w-28 shrink-0 max-md:h-ctl" />
}

/**
 * The row of the views and the columns of a project's items. The row's controls are always the same, so they show
 * as themselves, in the classes of Toolbar, and only what comes from the data waits.
 */
export function LoadingBoard() {
    return (
        <div className="flex min-h-0 flex-1 flex-col" role="status" aria-label="Loading project">
            <div className="flex min-h-11 shrink-0 items-center gap-2 border-b border-line px-4 max-md:gap-1 max-md:px-2">
                <div className="flex min-w-0 flex-1 items-center gap-1">
                    <ViewChip />
                    <Button variant="ghost" size="sm" className="shrink-0" disabled>
                        <Plus size={14} />
                        <span className="max-md:sr-only">New view</span>
                    </Button>
                </div>
                <div className="flex h-ctl-sm shrink-0 items-center gap-1.5 rounded-md border border-line-strong bg-panel pl-2 text-sm text-ink-faint">
                    <Search size={14} className="shrink-0" />
                    <span className="w-44 pr-2 max-md:w-24">Search items</span>
                </div>
                <Button size="sm" variant="outline" disabled>
                    <Filter />
                    <span className="hidden sm:inline">Filter</span>
                </Button>
                <Button size="sm" variant="outline" disabled>
                    <Columns3 />
                    <span className="hidden sm:inline">Columns</span>
                </Button>
            </div>
            <div className="min-h-0 flex-1 overflow-hidden bg-sub px-4">
                <LoadingItems layout="board" page />
            </div>
        </div>
    )
}
