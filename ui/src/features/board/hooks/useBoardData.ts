import type { BoardAnswer } from "@kam/api"
import { keepPreviousData, useQuery, useQueryClient } from "@tanstack/react-query"
import { useEffect, useState } from "react"
import { boardDevelopmentOptions } from "../../../shared/api/hooks/codehosts"
import { boardOptions, projectKeys } from "../../../shared/api/hooks/projects"
import type { Display, Layout } from "../../items/boardDisplay"
import type { Area } from "../../projects/projectArea"
import { boardProblem } from "../boardProblem"
import { boardQuery, type BoardRequest } from "../boardRequest"
import type { BoardFilters } from "./useBoardFilters"

export type Board = BoardAnswer

/** A filter on something that is gone is not sent. "none" stands for items without one. */
const validFilter = (value: string | undefined, list: { id: string }[] | undefined, none = true) =>
    !value || !list || (none && value === "none") || list.some((one) => one.id === value)
        ? (value ?? "")
        : ""

const only = (list: string[] | undefined) => (list?.length === 1 ? list[0] : "")

/** What the board asks the server for, from the filters and the lists of the last answer. */
function boardRequest({
    display,
    filters,
    lists,
    area,
    layout,
    pinned,
    unread,
}: {
    display: Display
    filters: Pick<BoardFilters, "searched" | "priority" | "onlyMine" | "older" | "range">
    lists: Board | undefined
    area: Area
    layout: Layout
    pinned: string
    unread: boolean
}): BoardRequest {
    return {
        search: filters.searched,
        // The server filters by one label or person; several are filtered here.
        label: validFilter(only(display.labels), lists?.labels, false),
        assignee: validFilter(
            only(display.assignees),
            lists?.people.filter((one) => !one.bot),
        ),
        state: validFilter(display.state, lists?.states, false),
        cycle: validFilter(display.cycle, lists?.cycles),
        module: validFilter(display.module, lists?.modules),
        priority: filters.priority,
        mine: filters.onlyMine,
        older: filters.older,
        range:
            area === "items" && (layout === "calendar" || layout === "timeline")
                ? filters.range
                : undefined,
        planned: area === "cycles" || area === "modules",
        unread,
        item: pinned || undefined,
    }
}

/** The board of the project as the filters ask for it, and the development links of its cards. */
export function useBoardData({
    workspace,
    projectKey,
    layout,
    display,
    filters,
    area,
    unread,
}: {
    workspace: string
    projectKey: string
    layout: Layout
    display: Display
    filters: BoardFilters
    area: Area
    /** The Unread filter is on. */
    unread: boolean
}) {
    const client = useQueryClient()
    // An item opened by its key that is not loaded, such as older closed work, is asked for with the board.
    const [pinned, setPinned] = useState("")
    // The lists come with every answer. The last ones say which filters still mean something.
    const [lists, setLists] = useState<Board>()
    const request = boardRequest({ display, filters, lists, area, layout, pinned, unread })
    const options = boardOptions(workspace, projectKey, boardQuery(request))
    const board = useQuery({
        ...options,
        placeholderData: keepPreviousData,
        // A project that is not there for this person ("unreachable") is not asked for again.
        retry: (failures, error) => error.message !== "unreachable" && failures < 3,
    })
    if (board.data && board.data !== lists) setLists(board.data)
    const problem = boardProblem(!!board.data, board.error)
    // Only a board that can't be shown stops the page. A failed refresh leaves it, with Retry.
    const broken = problem === "failed" || problem === "unreachable"
    const development = useQuery({
        ...boardDevelopmentOptions(workspace, projectKey),
        enabled:
            !!board.data &&
            !broken &&
            area === "items" &&
            (layout === "board" || layout === "list") &&
            !display.hidden.includes("development"),
        retry: false,
    })
    // Someone may have archived or restored this project meanwhile. The list of projects knows.
    const mayEdit = board.data?.canEdit
    useEffect(() => {
        if (mayEdit !== undefined)
            void client.invalidateQueries({ queryKey: projectKeys.workspace(workspace) })
    }, [mayEdit, client, workspace])
    return {
        board,
        key: options.queryKey,
        request,
        problem,
        broken,
        development,
        pinned,
        setPinned,
    }
}
