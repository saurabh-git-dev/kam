import { Button } from "@kam/ui"
import { Faces } from "../../../../shared/components/People"
import { fullText } from "../../../../shared/lib/dates"
import type { Column, Item, Property } from "../../../items/boardDisplay"
import { Chip } from "../../../items/WorkUI"
import { olderLeft, showOlder } from "../../boardRequest"
import { useBoard } from "../../hooks/useBoardContext"

/** Whether the display shows this property of the cards. */
export function useShows() {
    const { display } = useBoard()
    return (property: Property) => !display.hidden.includes(property)
}

/** The faces of the people an item is assigned to. */
export function ItemFaces({ item }: { item: Item }) {
    const { people } = useBoard().data
    return (
        <Faces
            people={item.assigneeIds.flatMap(
                (id) => people.find((person) => person.id === id) ?? [],
            )}
        />
    )
}

/** The labels of an item, as chips. */
export function LabelChips({ item }: { item: Item }) {
    const { labels } = useBoard().data
    return labels
        .filter((label) => item.labelIds.includes(label.id))
        .map((label) => <Chip key={label.id} entry={label} />)
}

/**
 * The checkbox that picks an item for a change of several. It shows on hover, and stays once items are selected;
 * on a touch screen a long press starts selecting. Shift picks every item between this and the last one picked.
 */
export function SelectBox({ item }: { item: Item }) {
    const { data, selection, selecting, pick, write, projectKey } = useBoard()
    if (!data.canEdit) return null
    return (
        <input
            type="checkbox"
            className={
                "w-auto" +
                (selecting
                    ? ""
                    : " opacity-0 group-hover/card:opacity-100 focus-visible:opacity-100 pointer-coarse:hidden")
            }
            aria-label={"Select " + projectKey + "-" + item.number}
            checked={!!selection?.has(item.id)}
            disabled={write.isPending}
            onChange={() => {}}
            onClick={(event) => pick(item.id, event.shiftKey)}
        />
    )
}

/** The title opens the item. In manual order, Alt with an arrow key moves it up or down. */
export function ItemTitle({ column, item }: { column: Column; item: Item }) {
    const { openItem, moves, display, data, view } = useBoard()
    return (
        <button
            className="text-left font-semibold hover:underline"
            onClick={() => openItem(item.id)}
            onKeyDown={(event) => moves.nudge(event, column, item)}
            aria-keyshortcuts={
                display.sort === "manual" && data.canEdit ? "Alt+ArrowUp Alt+ArrowDown" : undefined
            }
        >
            {item.title}
            {view.isSnoozed(item) && (
                <small className="block text-muted">
                    Snoozed until {fullText(item.snoozedUntil!)}
                </small>
            )}
        </button>
    )
}

/** How many older closed items a group of statuses still has on the server. */
export function useColumnOlder() {
    const { left } = useBoard().view
    return (column: Column) =>
        column.states
            ? olderLeft(
                  left,
                  column.states.map((s) => s.id),
              )
            : 0
}

/** Older closed work of these statuses, a page at a time. */
export function OlderButton({ stateIds, name = "" }: { stateIds: string[]; name?: string }) {
    const { board, view, filters } = useBoard()
    const n = olderLeft(view.left, stateIds)
    if (!n) return null
    return (
        <Button
            size="sm"
            variant="ghost"
            className="w-full justify-center text-muted"
            disabled={board.isFetching}
            onClick={() => filters.setOlder((current) => showOlder(current, view.left, stateIds))}
        >
            {board.isFetching
                ? "Loading…"
                : "Show older" + (name ? " " + name : "") + " (" + n.toLocaleString() + ")"}
        </Button>
    )
}
