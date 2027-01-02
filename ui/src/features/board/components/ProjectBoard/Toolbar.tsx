import { SearchInput } from "@kam/ui"
import { useBoard } from "../../hooks/useBoard"
import { FilterChips } from "./FilterChips"
import { FilterMenu } from "./FilterMenu"
import { ViewEditBar } from "./ViewEditBar"
import { ViewSwitch } from "./ViewSwitch"
import { ViewTabs } from "./ViewTabs"

/**
 * The one row under the top bar: the saved views and the filters that are set on the left, search and Filter on the
 * right. While the view is edited or differs from its saved self, the edit bar takes the whole row, at the same
 * height so the board stays where it is, with the view's tools and its Save.
 */
export function Toolbar() {
    const { views, filters, searchInput, unreadOnly } = useBoard()
    const editing = !!views.active && (views.editing || views.changed)
    return (
        <div
            data-editing={editing || undefined}
            className="flex min-h-11 shrink-0 items-center gap-2 border-b border-line px-4 transition-colors duration-120 ease-out data-editing:bg-primary-soft motion-reduce:transition-none max-md:gap-1 max-md:px-2"
        >
            {editing ? (
                <ViewEditBar />
            ) : (
                <div className="flex min-w-0 flex-1 items-center gap-2 self-stretch">
                    <ViewTabs />
                    <FilterChips />
                </div>
            )}
            <ViewSwitch />
            <SearchInput
                hidden={unreadOnly || editing}
                size="sm"
                className="w-52 shrink-0 max-md:w-32"
                ref={searchInput}
                aria-label="Search items"
                placeholder="Search items"
                value={filters.search}
                onChange={(e) => filters.setSearch(e.target.value)}
            />
            {!unreadOnly && !editing && <FilterMenu />}
        </div>
    )
}
