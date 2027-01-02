import { useEffect, useRef } from "react"
import { useAction } from "../../../shared/api/useAction"
import type { FeedFilterName } from "../../items/feedFilters"
import type { NewItemHandle } from "../../items/NewItem"
import { projectArea } from "../../projects/projectArea"
import { useBoardArrangement } from "./useBoardArrangement"
import { useBoardData, type Board } from "./useBoardData"
import { useBoardFilters } from "./useBoardFilters"
import { useBoardItemURL } from "./useBoardItemURL"
import { useBoardLive } from "./useBoardLive"
import { useBoardMoves } from "./useBoardMoves"
import { useBoardSelection } from "./useBoardSelection"
import { useBoardShortcuts } from "./useBoardShortcuts"
import { useBoardViews } from "./useBoardViews"
import { useMovedItems } from "./useMovedItems"
import { useItemMenu } from "./useItemMenu"
import { boardView } from "../boardView"
import { useSnoozeClock } from "./useSnoozeClock"
import { useUnloadedUpdates } from "./useUnloadedUpdates"
import { useUnreadInAddress, useUnreadItems } from "./useUnreadInAddress"

export const emptyBoard: Board = {
    restrictedRelations: [],
    references: [],
    blockedRule: "warn",
    fields: [],
    fieldValues: {},
    people: [],
    templates: [],
    views: [],
    labels: [],
    modules: [],
    cycles: [],
    items: [],
    related: [],
    older: {},
    states: [],
    canEdit: false,
    canManage: false,
    canComment: false,
    canManageMembers: false,
    canManageRepositories: false,
}

export function useBoardPage(workspace: string, projectKey: string) {
    const arrangement = useBoardArrangement(workspace, projectKey)
    const { display, setLayout, arrange, setArrangement } = arrangement
    const unreadOnly = useUnreadInAddress()
    // Unread items need no dates, so they show as a list where the view is a calendar or a timeline.
    const scheduled = arrangement.layout === "calendar" || arrangement.layout === "timeline"
    const layout = unreadOnly && scheduled ? "list" : arrangement.layout
    const filters = useBoardFilters()
    const area = projectArea()
    const { board, key, request, problem, broken, development, pinned, setPinned } = useBoardData({
        workspace,
        projectKey,
        layout,
        display,
        filters,
        area,
        unread: unreadOnly,
    })
    const { reference, selected, setSelected } = useBoardItemURL({
        projectKey,
        data: board.data,
        waiting: !board.data || board.isPlaceholderData,
        pinned,
        setPinned,
    })
    const write = useAction({ mutationFn: (run: () => Promise<unknown>) => run() }, [key])
    const newItem = useRef<NewItemHandle>(null)
    const openCreate = (state = "") => {
        write.reset()
        newItem.current?.open(state)
    }
    const searchInput = useRef<HTMLInputElement>(null)
    const connected = !!board.data && !broken
    const itemMenu = useItemMenu()
    useBoardShortcuts(connected, {
        focusSearch: () => searchInput.current?.focus(),
        setLayout,
        create: board.data?.canEdit ? () => openCreate() : undefined,
        itemMenu: itemMenu.openFocused,
    })
    const live = useBoardLive({ workspace, projectKey, connected, selected })
    const unreadItems = useUnreadItems(unreadOnly, live.unread)
    // A notification about an item that is not loaded: the board asks again, and gets it with the others.
    const { refetch } = board
    const missing =
        !!unreadItems &&
        live.unread.some((one) => !board.data?.items.some((i) => i.id === one.itemId))
    useEffect(() => {
        if (missing) void refetch()
    }, [missing, live.unread, refetch])
    const now = useSnoozeClock(board.data?.items)
    const loading = !board.data
    const data = board.data ?? emptyBoard
    const { search, onlyMine, priority } = filters
    const shown = {
        display,
        request,
        projectKey,
        search,
        onlyMine,
        priority,
        now,
        only: unreadItems,
    }
    const view = boardView({ ...shown, data })
    const waiting = useUnloadedUpdates({
        workspace,
        projectKey,
        items: area === "items" && (!scheduled || unreadOnly) ? board.data?.items : undefined,
        highlights: live.highlights,
    })
    // In the columns and under the filters the loaded ones are shown in.
    const unloaded = waiting ? boardView({ ...shown, data: waiting }).columns : []
    // Shown in the order of the board's columns, so Shift picks what lies between on screen.
    const { selection, setSelection, selecting, pick } = useBoardSelection(
        view.columns.flatMap((column) => column.items),
        data.canEdit,
    )
    const moves = useBoardMoves({
        projectKey,
        boardKey: key,
        items: data.items,
        canEdit: data.canEdit,
        display,
        write,
        selecting,
    })
    const moved = useMovedItems({
        columns: view.columns,
        landing: arrangement.landing,
        changedAt: write.submittedAt,
        droppedRecently: moves.droppedRecently,
        itemKey: (id) =>
            projectKey + "-" + (data.items.find((item) => item.id === id)?.number ?? ""),
    })
    const views = useBoardViews({
        views: data.views,
        loaded: !loading,
        projectKey,
        layout: arrangement.layout,
        display,
        filters,
        // A view sets the layout and the display; how moved items land stays the person's own.
        setArrangement: (chosen) => setArrangement((current) => ({ ...current, ...chosen })),
        write,
    })
    return {
        workspace,
        projectKey,
        path: "/api/v1/projects/" + encodeURIComponent(projectKey),
        area,
        board,
        key,
        data,
        loading,
        problem,
        broken,
        request,
        layout,
        display,
        moved,
        itemMenu,
        setLayout,
        arrange,
        landing: arrangement.landing,
        setLanding: arrangement.setLanding,
        filters,
        unreadOnly,
        // Moved items stand where the person's choice puts them.
        view: { ...view, columns: moved.columns },
        /** The columns with only their items with a new update that are not loaded. */
        unloaded,
        development,
        selection,
        setSelection,
        selecting,
        pick,
        write,
        moves,
        live,
        reference,
        selected,
        openItem: (id: string | null, tab?: FeedFilterName) => {
            moved.release()
            // Once read, the server may leave it out of the Unread filter. The open item stays.
            if (unreadOnly && id) setPinned(id)
            setSelected(id, tab)
        },
        newItem,
        openCreate,
        searchInput,
        views,
        resetFilters() {
            filters.clearSearch()
            filters.setOnlyMine(false)
            filters.setPriority("")
            arrange({
                labels: [],
                assignees: [],
                state: "",
                states: [],
                cycle: "",
                module: "",
                snooze: view.allItems.some(view.isSnoozed) ? "all" : "active",
                showCancelled: true,
                fieldFilters: {},
            })
        },
    }
}

export type BoardPage = ReturnType<typeof useBoardPage>
