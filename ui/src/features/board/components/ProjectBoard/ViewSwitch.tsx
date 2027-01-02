import { IconButton, Menu, Segmented, SegmentedItem } from "@kam/ui"
import { CalendarDays, ChartGantt, Columns3, List, MoreHorizontal, Table2 } from "@kam/ui/icons"
import { createPortal } from "react-dom"
import { featureOfLayout } from "../../../../shared/lib/features"
import type { Layout } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoard"
import { DisplayMenu } from "./DisplayMenu"

const shown = [
    ["board", "Board", Columns3],
    ["list", "List", List],
    ["table", "Table", Table2],
    ["timeline", "Timeline", ChartGantt],
] as const

const more = [["calendar", "Calendar", CalendarDays]] as const

export const layoutIcons = Object.fromEntries(
    [...shown, ...more].map(([mode, , Icon]) => [mode, Icon]),
) as Record<Layout, typeof List>

/** The views of the board in the top bar: the common ones side by side, the rest under More views, then Display. */
export function ViewSwitch() {
    const { layout, setLayout, on } = useBoard()
    const views = shown.filter(([value]) => on(featureOfLayout(value)))
    const others = more.filter(([value]) => on(featureOfLayout(value)))
    // The board loads after the frame, so the top bar's place is there by now, as for PageActions.
    const place = document.getElementById("page-views")
    if (!place) return null
    const extra = more.some(([value]) => value === layout)
    // A layout chosen under More views joins the row while it is on, so the row always says which one is shown.
    const row = [...views, ...others.filter(([value]) => value === layout)]
    return createPortal(
        <>
            <Segmented
                aria-label="View"
                value={[layout]}
                onValueChange={(values) => values[0] && setLayout(values[0] as Layout)}
            >
                {row.map(([value, name, Icon]) => (
                    <SegmentedItem key={value} value={value} aria-label={name} title={name}>
                        <Icon size={16} />
                        <span className="max-xl:sr-only">{name}</span>
                    </SegmentedItem>
                ))}
            </Segmented>
            {others.length > 0 && (
                <Menu
                    label="More views"
                    items={others.map(([value, name, Icon]) => ({
                        value,
                        label: name,
                        icon: <Icon size={16} />,
                        selected: layout === value,
                        onSelect: () => setLayout(value),
                    }))}
                    trigger={
                        <IconButton label="More views" aria-pressed={extra}>
                            <MoreHorizontal />
                        </IconButton>
                    }
                />
            )}
            <DisplayMenu />
        </>,
        place,
    )
}
