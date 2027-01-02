// For the component tests of the board: a board in a context, without a server. Not used by the app.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { render } from "@testing-library/react"
import type { ReactNode } from "react"
import { readDisplay, type Item } from "../../../items/boardDisplay"
import { BoardContext } from "../../hooks/useBoard"
import type { Board } from "../../hooks/useBoardData"
import { emptyBoard, type BoardPage } from "../../hooks/useBoardPage"
import { boardView } from "../../boardView"

export const fakeItem = (number: number, part: Partial<Item> = {}) =>
    ({
        id: "i" + number,
        number,
        title: "Item " + number,
        parentId: null,
        snoozedUntil: null,
        priority: "none",
        assignedToMe: false,
        moduleId: null,
        cycleId: null,
        stateId: "todo",
        startDate: "",
        dueDate: "",
        createdAt: "",
        updatedAt: "",
        archivedAt: null,
        assigneeIds: [],
        labelIds: [],
        closedAt: null,
        context: null,
        ...part,
    }) as unknown as Board["items"][number]

export const fakeData = (part: Partial<Board> = {}) =>
    ({
        ...emptyBoard,
        canEdit: true,
        states: [
            { id: "todo", name: "Todo", stateGroup: "unstarted" },
            { id: "done", name: "Done", stateGroup: "completed" },
        ],
        labels: [{ id: "bug", name: "Bug", color: "#f00" }],
        ...part,
    }) as Board

const noop = () => {}

export function fakeBoard(part: Partial<BoardPage> = {}, display: object = {}): BoardPage {
    const data = part.data ?? fakeData()
    const shown = readDisplay(JSON.stringify(display))
    const request = {
        search: "",
        label: "",
        assignee: "",
        state: "",
        cycle: "",
        module: "",
        priority: "",
        mine: false,
        older: {},
        planned: false,
    }
    const moves = {
        over: "",
        move: noop,
        setDates: () => true,
        drop: noop,
        dropTarget: () => ({ onDragOver: noop, onDrop: noop }),
        headingTarget: () => ({ onDragOver: noop, onDrop: noop }),
        nudge: noop,
        draggable: () => ({ draggable: false, onDragEnd: noop, onDragStart: noop }),
        manualIn: () => true,
        droppedRecently: () => false,
    }
    return {
        workspace: "main",
        projectKey: "ATL",
        path: "/api/v1/projects/ATL",
        area: "items",
        board: { isFetching: false, refetch: noop, data },
        data,
        loading: false,
        problem: null,
        broken: false,
        request,
        layout: "board",
        display: shown,
        setLayout: noop,
        on: () => true,
        arrange: noop,
        filters: {
            search: "",
            setSearch: noop,
            onlyMine: false,
            setOnlyMine: noop,
            priority: "",
            setPriority: noop,
            older: {},
            setOlder: noop,
            showRange: noop,
            clearSearch: noop,
        },
        view: boardView({
            data,
            display: shown,
            request,
            projectKey: "ATL",
            search: "",
            onlyMine: false,
            priority: "",
            now: Date.parse("2026-12-16"),
        }),
        unloaded: [],
        development: { isError: false, data: {} },
        selection: null,
        setSelection: noop,
        selecting: false,
        pick: noop,
        write: { isPending: false, mutate: noop, reset: noop, error: null },
        moves,
        landing: "flash",
        setLanding: noop,
        itemMenu: {
            target: null,
            close: noop,
            openFocused: noop,
            openAtPointer: () => noop,
        },
        moved: {
            columns: [],
            flashing: new Set(),
            isHeld: () => false,
            heldTo: () => "",
            release: noop,
            show: noop,
        },
        live: {
            shown: true,
            highlights: new Map(),
            dots: new Map(),
            open: [],
            markRead: noop,
            forget: noop,
        },
        reference: null,
        selected: undefined,
        openItem: noop,
        newItem: { current: null },
        openCreate: noop,
        searchInput: { current: null },
        views: {
            views: data.views,
            active: data.views[0],
            changed: false,
            unsaved: false,
            editing: false,
            open: noop,
            edit: noop,
            stopEditing: noop,
            reset: noop,
            save: noop,
            saveAsNew: noop,
            create: noop,
            duplicate: noop,
            rename: noop,
            setIcon: noop,
            share: noop,
            reorder: noop,
            remove: noop,
            makeMyDefault: noop,
            copyLink: async () => {},
        },
        resetFilters: noop,
        ...part,
    } as unknown as BoardPage
}

export function renderBoard(ui: ReactNode, board: BoardPage = fakeBoard()) {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    return render(
        <QueryClientProvider client={client}>
            <BoardContext value={board}>{ui}</BoardContext>
        </QueryClientProvider>,
    )
}
