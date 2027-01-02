import { Search } from "@kam/ui/icons"
import { useBoard } from "../../hooks/useBoard"
import { ColumnsButton } from "./ColumnEditor"
import { FilterChips } from "./FilterChips"
import { FilterMenu } from "./FilterMenu"
import { ViewEditBar } from "./ViewEditBar"
import { ViewSwitch } from "./ViewSwitch"
import { ViewTabs } from "./ViewTabs"

/**
 * The one row under the top bar: the saved views and the filters that are set on the left, search, Filter and
 * Columns on the right. While the view differs from its saved self, the edit bar lies over the left part, so the
 * board stays where it is and the filters stay at hand.
 */
export function Toolbar() {
    const { views, filters, searchInput, unreadOnly } = useBoard()
    const editing = !!views.active && (views.editing || views.changed)
    return (
        <div
            data-editing={editing || undefined}
            className="flex min-h-11 shrink-0 items-center gap-2 border-b border-line px-4 transition-colors duration-120 ease-out data-editing:bg-primary-soft motion-reduce:transition-none max-md:gap-1 max-md:px-2"
        >
            <div className="relative flex min-w-0 flex-1 items-center gap-2 self-stretch">
                <ViewTabs />
                <FilterChips />
                {editing && <ViewEditBar />}
            </div>
            <ViewSwitch />
            <label
                hidden={unreadOnly}
                className="flex h-ctl-sm shrink-0 items-center gap-1.5 rounded-md border border-line-strong bg-panel pl-2 text-ink-faint focus-within:border-primary focus-within:text-ink"
            >
                <Search size={14} className="shrink-0" />
                <input
                    type="search"
                    className="m-0 w-44 border-none bg-transparent pr-2 pl-0 text-sm outline-none focus-visible:outline-none max-md:w-24"
                    ref={searchInput}
                    aria-label="Search items"
                    placeholder="Search items"
                    value={filters.search}
                    onChange={(e) => filters.setSearch(e.target.value)}
                />
            </label>
            {!unreadOnly && <FilterMenu />}
            <ColumnsButton />
        </div>
    )
}
