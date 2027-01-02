import { Search } from "@kam/ui/icons"
import { useBoard } from "../../hooks/useBoard"
import { ColumnsButton } from "./ColumnEditor"
import { FilterMenu } from "./FilterMenu"
import { ViewSwitch } from "./ViewSwitch"

export function Toolbar() {
    const { filters, searchInput, unreadOnly } = useBoard()
    return (
        <div className="flex min-h-11.5 shrink-0 flex-wrap items-center gap-2 border-b border-line px-4.5 py-1.75 max-[721px]:gap-1 max-[721px]:px-2">
            <ViewSwitch />
            <ColumnsButton />
            <label
                hidden={unreadOnly}
                className="ml-auto flex h-7 items-center gap-1.5 rounded-md border border-border bg-background pl-2 text-muted-foreground transition-[border-color,box-shadow] focus-within:border-ring focus-within:text-foreground focus-within:ring-3 focus-within:ring-ring/25 max-[721px]:order-1 max-[721px]:basis-full max-md:h-9 dark:border-input dark:bg-input/30"
            >
                <Search size={15} className="shrink-0" />
                <input
                    type="search"
                    className="m-0 w-[clamp(8rem,18vw,14rem)] border-none bg-transparent py-1.5 pr-2 text-xs outline-none focus-visible:outline-none max-[721px]:w-full"
                    ref={searchInput}
                    aria-label="Search items"
                    placeholder="Search items"
                    value={filters.search}
                    onChange={(e) => filters.setSearch(e.target.value)}
                />
            </label>
            {!unreadOnly && <FilterMenu />}
        </div>
    )
}
