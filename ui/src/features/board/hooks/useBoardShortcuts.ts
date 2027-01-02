import { useShortcuts } from "../../../shared/keyboard/useShortcuts"
import type { Layout } from "../../items/boardDisplay"

/** The board's keys, while it is shown: searching, the layouts and, for people who may, creating. */
export function useBoardShortcuts(
    active: boolean,
    {
        focusSearch,
        setLayout,
        create,
        itemMenu,
    }: {
        focusSearch: () => void
        setLayout: (layout: Layout) => void
        /** Only for people who may create items. */
        create?: () => void
        itemMenu: () => void
    },
) {
    useShortcuts(
        {
            "board-search": focusSearch,
            "board-create": create,
            "board-item-menu": itemMenu,
            "board-layout-board": () => setLayout("board"),
            "board-layout-list": () => setLayout("list"),
            "board-layout-table": () => setLayout("table"),
            "board-layout-calendar": () => setLayout("calendar"),
            "board-layout-timeline": () => setLayout("timeline"),
        },
        { enabled: active },
    )
}
