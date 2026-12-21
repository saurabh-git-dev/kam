import { Button } from "@kam/ui"
import { CalendarDays, ChartGantt, Columns3, List, Search, Table2 } from "@kam/ui/icons"
import { layouts } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoardContext"
import { ColumnsButton } from "./ColumnEditor"
import { DisplayMenu } from "./DisplayMenu"
import { FilterMenu } from "./FilterMenu"

const layoutIcons = {
    board: Columns3,
    list: List,
    table: Table2,
    calendar: CalendarDays,
    timeline: ChartGantt,
}

/** The buttons that switch between board, list, table, calendar and timeline. */
function LayoutSwitch() {
    const { layout, setLayout } = useBoard()
    return (
        <div className="flex rounded-lg border border-line bg-muted p-0.5 max-[721px]:mr-auto">
            {layouts.map((l) => {
                const Icon = layoutIcons[l]
                const name = l[0].toUpperCase() + l.slice(1)
                return (
                    <Button
                        key={l}
                        variant="ghost"
                        size={null}
                        className="h-6.5 rounded-[5px] px-2 text-muted-foreground aria-pressed:bg-background aria-pressed:text-foreground aria-pressed:shadow-[0_1px_4px_#0002] max-[721px]:h-8.5 max-[360px]:min-w-8"
                        title={name}
                        aria-label={name}
                        aria-pressed={layout === l}
                        onClick={() => setLayout(l)}
                    >
                        <Icon size={15} />
                    </Button>
                )
            })}
        </div>
    )
}

/** The bar above the items: layout, columns, search, filters, display and more. */
export function Toolbar() {
    const { filters, searchInput, unreadOnly } = useBoard()
    return (
        <div className="flex min-h-11.5 shrink-0 flex-wrap items-center gap-2 border-b border-line px-4.5 py-1.75 max-[721px]:gap-1 max-[721px]:px-2">
            <LayoutSwitch />
            <ColumnsButton />
            {/* The whole field, icon included, shows the focus; the input itself draws none. */}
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
            <DisplayMenu />
        </div>
    )
}
