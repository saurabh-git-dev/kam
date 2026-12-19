import type { BulkEditPropertiesInput, EditItemInput } from "@kam/api"
import { useQueryClient, type QueryKey, type UseMutationResult } from "@tanstack/react-query"
import { useState, type DragEvent, type KeyboardEvent } from "react"
import { itemsApi } from "../../../shared/api/hooks/items"
import { sendMove } from "../../items/BlockedWork"
import {
    dropState,
    type Column,
    type Dates,
    type Display,
    type Item,
} from "../../items/boardDisplay"
import { scrollWhileDragging } from "../dragScroll"
import type { Board } from "./useBoardData"

/** A card dropped on a column of several statuses, waiting for which of them it takes. */
type Asking = { id: string; key: string; from: string; column: Column; beforeId?: string }

/** Every change of the board is one call of the generated client; then the board is read again. */
export type BoardWrite = UseMutationResult<unknown, Error, () => Promise<unknown>>

/**
 * Moving items: dragging a card to another group or place, Alt with an arrow key in manual order, and new dates from
 * the calendar and the timeline.
 */
export function useBoardMoves({
    projectKey,
    boardKey,
    items,
    canEdit,
    display,
    write,
    selecting,
}: {
    projectKey: string
    boardKey: QueryKey
    /** Every loaded item, archived ones too. */
    items: Item[]
    canEdit: boolean
    display: Display
    write: BoardWrite
    /** Items are being selected, so they don't move. */
    selecting: boolean
}) {
    const client = useQueryClient()
    // The group, or the group and card, that a dragged card is over.
    const [over, setOver] = useState("")
    // A card dropped on a column of several statuses, away from their targets, waits for one to be picked.
    const [asking, setAsking] = useState<Asking | null>(null)
    const anItem = (item: string) => ({ key: projectKey, item })
    // A column in manual order takes cards where they are dropped; a sorted one only changes their status.
    const manualIn = (column: Column) => (column.sort ?? display.sort) === "manual"
    const placeItem = (id: string, body: { stateId?: string; beforeId: string | null }) =>
        write.mutate(() =>
            sendMove((anyway) => itemsApi.placeItem({ ...anItem(id), body: { ...body, anyway } })),
        )

    function move(id: string, stateId: string) {
        if (canEdit && items.some((item) => item.id === id && item.stateId !== stateId))
            write.mutate(() =>
                sendMove((anyway) =>
                    itemsApi.moveItem({ ...anItem(id), body: { stateId, anyway } }),
                ),
            )
    }
    // The item stands in its new place at once, and the server's answer follows.
    function setDates(item: Item, { startDate, dueDate }: Dates) {
        if (!canEdit || write.isPending) return false
        void client.cancelQueries({ queryKey: boardKey, exact: true })
        client.setQueryData<Board>(
            boardKey,
            (current) =>
                current && {
                    ...current,
                    items: current.items.map((one) =>
                        one.id === item.id ? { ...one, startDate, dueDate } : one,
                    ),
                },
        )
        write.mutate(
            () =>
                itemsApi.editItem({
                    ...anItem(item.id),
                    body: {
                        title: item.title,
                        priority: item.priority as EditItemInput["priority"],
                        startDate,
                        dueDate,
                    },
                }),
            { onError: () => void client.invalidateQueries({ queryKey: boardKey }) },
        )
        return true
    }
    // Dropping an item changes what its group stands for. In manual order it also lands in that spot.
    function drop(id: string, from: string, column: Column, beforeId?: string, stateId?: string) {
        const item = items.find((one) => one.id === id)
        if (!item || !canEdit || write.isPending || beforeId === id) return
        const manual = manualIn(column)
        const place = () => {
            if (manual) placeItem(id, { beforeId: beforeId ?? null })
        }
        const change = (run: () => Promise<unknown>) => write.mutate(run, { onSuccess: place })
        if (column.states) {
            // A drop target of one status chooses it; elsewhere the card keeps its status if the column has it.
            const known = column.states.some((state) => state.id === item.stateId)
            if (!stateId && !known && column.states.length > 1)
                return setAsking({
                    id,
                    from,
                    column,
                    beforeId,
                    key: projectKey + "-" + item.number,
                })
            const value = stateId ?? dropState(column.states, item.stateId).id
            if (value === item.stateId) return place()
            if (manual) placeItem(id, { stateId: value, beforeId: beforeId ?? null })
            else move(id, value)
            return
        }
        const { value } = column
        if (display.group === "priority" && item.priority !== value)
            change(() =>
                itemsApi.bulkEditProperties({
                    key: projectKey,
                    body: { itemIds: [id], priority: value as BulkEditPropertiesInput["priority"] },
                }),
            )
        else if (display.group === "assignee" && from !== value) {
            if (from && !item.assigneeIds.includes(from)) return
            const assign = (personId: string, selected: boolean) => () =>
                itemsApi.setItemAssignee({ ...anItem(id), body: { personId, selected } })
            const remove = () => (from ? change(assign(from, false)) : place())
            if (value && !item.assigneeIds.includes(value))
                write.mutate(assign(value, true), { onSuccess: remove })
            else remove()
        } else if (display.group === "label" && from !== value) {
            const label = (labelId: string, selected: boolean) => () =>
                itemsApi.setLabel({ ...anItem(id), body: { labelId, selected } })
            const remove = () => (from ? change(label(from, false)) : place())
            if (value && !item.labelIds.includes(value))
                write.mutate(label(value, true), { onSuccess: remove })
            else remove()
        } else place()
    }
    function dropTarget(column: Column, item?: Item, stateId?: string) {
        const target = column.id + (stateId ? "#" + stateId : "") + (item ? "/" + item.id : "")
        return {
            onDragOver: (event: DragEvent) => {
                if (!canEdit) return
                event.preventDefault()
                event.stopPropagation()
                if (over !== target) setOver(target)
            },
            onDrop: (event: DragEvent) => {
                event.preventDefault()
                event.stopPropagation()
                setOver("")
                const [id, from = ""] = event.dataTransfer.getData("text/plain").split("|")
                drop(id, from, column, item?.id, stateId)
            },
        }
    }
    return {
        over,
        asking,
        /** Moves the waiting card to the picked status, or leaves it where it was. */
        answer(stateId: string | null) {
            setAsking(null)
            if (asking && stateId)
                drop(asking.id, asking.from, asking.column, asking.beforeId, stateId)
        },
        move,
        setDates,
        drop,
        dropTarget,
        // A column's heading stands for its top.
        headingTarget: (column: Column) =>
            dropTarget(column, manualIn(column) ? column.items[0] : undefined),
        /** Whether a dragged card is over this column, so it shows a drop target for each of its statuses. */
        dragOver: (column: Column) =>
            over === column.id ||
            over.startsWith(column.id + "#") ||
            over.startsWith(column.id + "/"),
        manualIn,
        nudge(event: KeyboardEvent, column: Column, item: Item) {
            if (
                !event.altKey ||
                !manualIn(column) ||
                !canEdit ||
                write.isPending ||
                (event.key !== "ArrowUp" && event.key !== "ArrowDown")
            )
                return
            event.preventDefault()
            const at = column.items.indexOf(item)
            if (event.key === "ArrowUp" && at > 0)
                placeItem(item.id, { beforeId: column.items[at - 1].id })
            if (event.key === "ArrowDown" && at < column.items.length - 1)
                placeItem(item.id, { beforeId: column.items[at + 2]?.id ?? null })
        },
        draggable: (column: Column, item: Item) => ({
            draggable: canEdit && !selecting && !write.isPending,
            onDragEnd: () => setOver(""),
            onDragStart: (event: DragEvent) => {
                event.dataTransfer.setData("text/plain", item.id + "|" + column.value)
                const area = event.currentTarget.closest<HTMLElement>("[data-board-surface]")
                if (area) scrollWhileDragging(area)
            },
            ...(manualIn(column) ? dropTarget(column, item) : {}),
        }),
    }
}
